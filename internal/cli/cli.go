// Package cli translates arguments into use cases and results into output.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/KilloconQ/dibs/internal/app"
	"github.com/KilloconQ/dibs/internal/claim"
)

const usage = `usage: dibs <command>

--json works with claim, status, renew, release, check and allows.

  claim <issue> <path>...  reserve paths (relative to the repository root)
  status                   list active claims
  renew <issue>            extend your claim
  release <issue>          drop your claim
  check                    fail if you changed files outside your claims
  allows <file>...         exit 0 if you may edit the files, for any agent or editor
  hook                     Claude Code hook (reads stdin)
  update                   install the latest release
  version                  print the version`

// Exit codes.
const (
	OK = iota
	Refused
	Failed
)

// CLI is the terminal front end.
type CLI struct {
	// Service and Changed are lazy so that usage errors need no network.
	Service func() (app.Service, error)
	Changed func() ([]string, error)
	// Applies reports whether the hook guards the working directory.
	Applies func() bool
	// Locate tells the hook whether claims govern a file, and its path.
	Locate func(file string) (rel string, guarded bool, err error)
	// Uncommitted lists the worktree changes the hook verifies after Bash.
	Uncommitted func() ([]string, error)
	In          io.Reader
	Out         io.Writer
	Err         io.Writer
}

type result struct {
	OK        bool          `json:"ok"`
	Claims    []claim.Claim `json:"claims,omitempty"`
	Conflicts []claim.Claim `json:"conflicts,omitempty"`
	Outside   []string      `json:"outside,omitempty"`
	Error     string        `json:"error,omitempty"`
}

// Run executes one command and returns the exit code.
func (c CLI) Run(args []string) int {
	if len(args) == 1 && args[0] == "hook" {
		return c.hook()
	}
	asJSON := slices.Contains(args, "--json")
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--json" })

	res, code := c.execute(args)
	if asJSON {
		if err := json.NewEncoder(c.Out).Encode(res); err != nil {
			return Failed
		}
		return code
	}
	c.print(res)
	return code
}

func (c CLI) execute(args []string) (result, int) {
	fail := func(err error) (result, int) {
		var conflict *app.ConflictError
		if errors.As(err, &conflict) {
			return result{Conflicts: conflict.Claims, Error: err.Error()}, Refused
		}
		if errors.Is(err, app.ErrNoClaim) {
			return result{Error: err.Error()}, Refused
		}
		return result{Error: err.Error()}, Failed
	}
	badUsage := errors.New(usage)

	if len(args) == 0 {
		return fail(badUsage)
	}
	cmd, rest := args[0], args[1:]
	var issue int
	switch cmd {
	case "claim", "renew", "release":
		if len(rest) == 0 || (cmd != "claim" && len(rest) != 1) || (cmd == "claim" && len(rest) < 2) {
			return fail(badUsage)
		}
		n, err := strconv.Atoi(strings.TrimPrefix(rest[0], "#"))
		if err != nil || n <= 0 {
			return fail(fmt.Errorf("invalid issue number %q", rest[0]))
		}
		issue = n
	case "allows":
		if len(rest) == 0 {
			return fail(badUsage)
		}
		if !c.Applies() {
			return result{OK: true}, OK
		}
		for _, file := range rest {
			refusal, err := c.verify(file)
			if err != nil {
				return fail(err)
			}
			if refusal != "" {
				return result{Error: refusal}, Refused
			}
		}
		return result{OK: true}, OK
	case "status", "check":
		if len(rest) != 0 {
			return fail(badUsage)
		}
	default:
		return fail(badUsage)
	}

	svc, err := c.Service()
	if err != nil {
		return fail(err)
	}
	switch cmd {
	case "claim", "renew":
		var got claim.Claim
		if cmd == "claim" {
			got, err = svc.Claim(issue, rest[1:])
		} else {
			got, err = svc.Renew(issue)
		}
		if err != nil {
			return fail(err)
		}
		return result{OK: true, Claims: []claim.Claim{got}}, OK
	case "release":
		if err := svc.Release(issue); err != nil {
			return fail(err)
		}
	case "status":
		claims, err := svc.Status()
		if err != nil {
			return fail(err)
		}
		return result{OK: true, Claims: claims}, OK
	case "check":
		changed, err := c.Changed()
		if err != nil {
			return fail(err)
		}
		outside, err := svc.Check(changed)
		if err != nil {
			return fail(err)
		}
		if len(outside) > 0 {
			return result{Outside: outside, Error: "changes outside your claims"}, Refused
		}
	}
	return result{OK: true}, OK
}

func (c CLI) print(r result) {
	if r.Error != "" {
		fmt.Fprintln(c.Out, r.Error)
	}
	for _, cl := range slices.Concat(r.Claims, r.Conflicts) {
		fmt.Fprintf(c.Out, "#%d  %s  until %s  %s\n", cl.Issue, cl.Holder,
			cl.Expires.Local().Format(time.Kitchen), strings.Join(cl.Paths, " "))
	}
	for _, f := range r.Outside {
		fmt.Fprintln(c.Out, "  "+f)
	}
	if r.OK && len(r.Claims) == 0 {
		fmt.Fprintln(c.Out, "ok")
	}
}
