// Package claim holds the reservation rules. It performs no I/O.
package claim

import (
	"fmt"
	"path"
	"strconv"
	"strings"
	"time"
)

// TTL is how long a claim lasts without being renewed.
const TTL = 2 * time.Hour

// Holder identifies one agent of one user.
type Holder struct {
	User  string `json:"user"`
	Agent string `json:"agent"`
}

func (h Holder) String() string { return h.User + "/" + h.Agent }

// Claim is a reservation of paths for a task. In GitHub mode the task is an
// issue number.
// IDs grow with creation order, so the lowest ID wins a race.
type Claim struct {
	ID      int64     `json:"id"`
	Task    string    `json:"task"`
	Holder  Holder    `json:"holder"`
	Paths   []string  `json:"paths"`
	Expires time.Time `json:"expires"`
}

// Active reports whether the claim has not expired.
func (c Claim) Active(now time.Time) bool { return now.Before(c.Expires) }

// Blocks reports whether c prevents h from claiming paths on issue.
func (c Claim) Blocks(h Holder, task string, paths []string, now time.Time) bool {
	if c.Holder == h || !c.Active(now) {
		return false
	}
	if c.Task == task {
		return true
	}
	for _, p := range paths {
		if Covers(c.Paths, p) {
			return true
		}
		for _, q := range c.Paths {
			if within(q, p) {
				return true
			}
		}
	}
	return false
}

// Covers reports whether file is one of paths or lives inside one of them.
func Covers(paths []string, file string) bool {
	for _, p := range paths {
		if within(file, p) {
			return true
		}
	}
	return false
}

func within(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

// CleanTask gives one spelling to a task, so that "#012", "+12" and "12" are
// the same issue.
func CleanTask(raw string) (string, error) {
	task := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if n, err := strconv.Atoi(task); err == nil && n > 0 {
		return strconv.Itoa(n), nil
	} else if task == "" || err == nil {
		return "", fmt.Errorf("invalid task %q", raw)
	}
	return task, nil
}

// CleanPaths normalizes repository-relative paths and rejects anything else.
// ponytail: no globs and case-sensitive; add matching rules if teams need them.
func CleanPaths(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("at least one path is required")
	}
	out := make([]string, 0, len(raw))
	for _, r := range raw {
		p := path.Clean(r)
		if r == "" || p == "." || p == ".." || path.IsAbs(p) || strings.HasPrefix(p, "../") {
			return nil, fmt.Errorf("invalid path %q: use a path relative to the repository root", r)
		}
		if strings.ContainsAny(p, "*?[") {
			return nil, fmt.Errorf("invalid path %q: globs are not supported", r)
		}
		out = append(out, p)
	}
	return out, nil
}
