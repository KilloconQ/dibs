package git

import (
	"net/url"
	"os"
	"os/exec"
	"strings"
)

// Applies reports whether the hook should guard the working directory: a
// worktree with a GitHub origin that has not set `git config dibs.off true`.
// It answers true when git fails for any other reason, so the hook fails closed.
func Applies() bool {
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Env = append(os.Environ(), "LC_ALL=C") // the message below is translated
	if out, err := cmd.CombinedOutput(); err != nil {
		return !strings.Contains(string(out), "not a git repository")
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
	if !isGitHub(strings.TrimSpace(origin)) {
		return false
	}
	off, err := run("config", "--type=bool", "--get", "dibs.off")
	return err != nil || strings.TrimSpace(off) != "true"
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
