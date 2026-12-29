// Package git reads the state of the local worktree.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// Root returns the top directory of the worktree.
func Root() (string, error) {
	out, err := run("rev-parse", "--show-toplevel")
	return strings.TrimSpace(out), err
}

// Changed lists the files that differ from the default branch of origin:
// committed, uncommitted and untracked.
func Changed(root string) ([]string, error) {
	// Without an origin there is nothing to compare commits with.
	if _, err := run("-C", root, "remote", "get-url", "origin"); err != nil {
		return Uncommitted(root)
	}
	var base string
	var err error
	for _, ref := range []string{"origin/HEAD", "origin/main", "origin/master"} {
		if base, err = run("-C", root, "merge-base", ref, "HEAD"); err == nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("no common base with origin: %w", err)
	}
	diff, err := run("-C", root, "diff", "--name-only", "--no-renames", "-z", strings.TrimSpace(base))
	if err != nil {
		return nil, err
	}
	return withUntracked(root, diff)
}

// Uncommitted lists the files that differ from HEAD, untracked ones included.
func Uncommitted(root string) ([]string, error) {
	if _, err := run("-C", root, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
		// No commits yet: every file is a change.
		return withUntracked(root, "", "--cached")
	}
	diff, err := run("-C", root, "diff", "--name-only", "--no-renames", "-z", "HEAD")
	if err != nil {
		return nil, err
	}
	return withUntracked(root, diff)
}

func withUntracked(root, diff string, extra ...string) ([]string, error) {
	args := append([]string{"-C", root, "ls-files", "--others", "--exclude-standard", "-z"}, extra...)
	untracked, err := run(args...)
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(diff+untracked, func(r rune) bool { return r == 0 }), nil
}
