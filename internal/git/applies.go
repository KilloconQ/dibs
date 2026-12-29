package git

import (
	"net/url"
	"os"
	"os/exec"
	"strings"
)

// Local reports whether `git config dibs.mode` is local.
func Local() bool {
	mode, err := run("config", "--get", "dibs.mode")
	return err == nil && strings.TrimSpace(mode) == "local"
}

// CommonDir is the git directory shared by every worktree of the clone.
func CommonDir() (string, error) {
	out, err := run("rev-parse", "--path-format=absolute", "--git-common-dir")
	return strings.TrimSpace(out), err
}

// Applies reports whether the hook should guard the working directory: a
// worktree with a GitHub origin, or any worktree in local mode, that has not set
// `git config dibs.off true`.
// It answers true when git fails for any other reason, so the hook fails closed.
func Applies() bool {
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Env = append(os.Environ(), "LC_ALL=C") // the message below is translated
	if out, err := cmd.CombinedOutput(); err != nil {
		return !strings.Contains(string(out), "not a git repository")
	}
	off, err := run("config", "--type=bool", "--get", "dibs.off")
	if err == nil && strings.TrimSpace(off) == "true" {
		return false
	}
	if Local() {
		return true
	}
	remotes, err := run("remote")
	if err != nil {
		return true
	}
	if !strings.Contains("\n"+remotes, "\norigin\n") {
		return false
	}
	origin, err := run("remote", "get-url", "origin")
	if err != nil {
		return true
	}
	return isGitHub(strings.TrimSpace(origin))
}

// isGitHub matches github.com and host names without a dot, which are SSH
// aliases that may point to it.
func isGitHub(remote string) bool {
	var host string
	if strings.Contains(remote, "://") {
		u, err := url.Parse(remote)
		if err != nil {
			return true
		}
		host = u.Hostname()
	} else {
		before, _, found := strings.Cut(remote, ":")
		if !found || strings.Contains(before, "/") {
			return false // a local path
		}
		host = before[strings.LastIndex(before, "@")+1:]
	}
	host = strings.ToLower(host)
	return host == "github.com" || host == "ssh.github.com" || (host != "" && !strings.Contains(host, "."))
}
