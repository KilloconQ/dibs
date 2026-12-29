// Package github stores claims as issue comments, using the gh CLI.
package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/KilloconQ/dibs/internal/claim"
)

const (
	label  = "dibs"
	marker = "<!-- dibs "
	end    = " -->"
	repo   = "repos/{owner}/{repo}"
)

// Store implements app.Store for the repository of the working directory.
type Store struct {
	// Run calls `gh api` with args and returns its output.
	Run func(args ...string) ([]byte, error)
}

// New returns a Store backed by the installed gh CLI.
func New() Store { return Store{Run: ghAPI} }

func ghAPI(args ...string) ([]byte, error) {
	cmd := exec.Command("gh", append([]string{"api"}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh api: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// Login returns the authenticated GitHub user.
func (s Store) Login() (string, error) {
	out, err := s.Run("user", "--jq", ".login")
	return strings.TrimSpace(string(out)), err
}

type comment struct {
	ID          int64  `json:"id"`
	Body        string `json:"body"`
	IssueURL    string `json:"issue_url"`
	Association string `json:"author_association"`
	User        struct {
		Login string `json:"login"`
	} `json:"user"`
}

func list[T any](s Store, endpoint string) ([]T, error) {
	out, err := s.Run("--paginate", "--slurp", endpoint)
	if err != nil {
		return nil, err
	}
	var pages [][]T
	if err := json.Unmarshal(out, &pages); err != nil {
		return nil, fmt.Errorf("unexpected response from gh: %w", err)
	}
	return slices.Concat(pages...), nil
}

// List reads the claims on open issues. It goes through the repository's recent
// comments because filtering issues by label lags behind new writes.
func (s Store) List() ([]claim.Claim, error) {
	// An active claim was written or renewed within claim.TTL; the extra day
	// keeps recently expired ones visible to their holder.
	since := time.Now().Add(-claim.TTL - 24*time.Hour).UTC().Format(time.RFC3339)
	comments, err := list[comment](s, repo+"/issues/comments?per_page=100&since="+since)
	if err != nil {
		return nil, err
	}
	open := map[int]bool{}
	var out []claim.Claim
	for _, c := range comments {
		n, err := strconv.Atoi(c.IssueURL[strings.LastIndex(c.IssueURL, "/")+1:])
		if err != nil {
			continue
		}
		cl, ok := parse(c, n)
		if !ok {
			continue
		}
		isOpen, seen := open[n]
		if !seen {
			state, err := s.Run(fmt.Sprintf("%s/issues/%d", repo, n), "--jq", ".state")
			if err != nil {
				return nil, err
			}
			isOpen = strings.TrimSpace(string(state)) == "open"
			open[n] = isOpen
		}
		if isOpen {
			out = append(out, cl)
		}
	}
	return out, nil
}

// parse trusts only collaborators, and takes the user from the comment's
// author rather than from its text.
func parse(c comment, issue int) (claim.Claim, bool) {
	var cl claim.Claim
	if !slices.Contains([]string{"OWNER", "MEMBER", "COLLABORATOR"}, c.Association) {
		return cl, false
	}
	_, rest, ok := strings.Cut(c.Body, marker)
	if !ok {
		return cl, false
	}
	data, _, ok := strings.Cut(rest, end)
	if !ok || json.Unmarshal([]byte(data), &cl) != nil {
		return cl, false
	}
	cl.ID, cl.Task, cl.Holder.User = c.ID, strconv.Itoa(issue), c.User.Login
	return cl, true
}

// body renders the comment. json.Marshal escapes ">", so data cannot close the marker.
func body(c claim.Claim) (string, error) {
	data, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%s%s\nClaimed by `%s` until %s: `%s`", marker, data, end,
		c.Holder, c.Expires.Format("15:04 MST, Jan 2"), strings.Join(c.Paths, "`, `")), nil
}

// Add labels the issue, for people browsing, and writes the claim.
func (s Store) Add(c claim.Claim) (claim.Claim, error) {
	number, err := strconv.Atoi(strings.TrimPrefix(c.Task, "#"))
	if err != nil || number <= 0 {
		return c, fmt.Errorf("in GitHub mode the task is an issue number, not %q", c.Task)
	}
	issue := repo + "/issues/" + strconv.Itoa(number)
	state, err := s.Run(issue, "--jq", ".state")
	if err != nil {
		return c, err
	}
	if strings.TrimSpace(string(state)) != "open" {
		return c, fmt.Errorf("issue #%d is not open", number)
	}
	if _, err := s.Run("-X", "POST", issue+"/labels", "-f", "labels[]="+label); err != nil {
		return c, err
	}
	text, err := body(c)
	if err != nil {
		return c, err
	}
	out, err := s.Run("-X", "POST", issue+"/comments", "-f", "body="+text)
	if err != nil {
		return c, err
	}
	var created comment
	if err := json.Unmarshal(out, &created); err != nil {
		return c, fmt.Errorf("unexpected response from gh: %w", err)
	}
	c.ID = created.ID
	return c, nil
}

func (s Store) Update(c claim.Claim) error {
	text, err := body(c)
	if err != nil {
		return err
	}
	_, err = s.Run("-X", "PATCH", fmt.Sprintf("%s/issues/comments/%d", repo, c.ID), "-f", "body="+text)
	return err
}

func (s Store) Remove(c claim.Claim) error {
	_, err := s.Run("-X", "DELETE", fmt.Sprintf("%s/issues/comments/%d", repo, c.ID))
	return err
}
