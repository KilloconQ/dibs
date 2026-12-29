package git

import (
	"os"
	"os/exec"
	"testing"
)

func TestApplies(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Chdir(t.TempDir())
	step := func(want bool, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
		if got := Applies(); got != want {
			t.Errorf("after git %v: got %v, want %v", args, got, want)
		}
	}
	if Applies() {
		t.Error("a plain directory must not be guarded")
	}
	step(false, "init", "-q")
	step(true, "remote", "add", "origin", "git@github.com:a/b.git")
	step(false, "config", "dibs.off", "true")
	step(true, "config", "dibs.off", "false")
	step(false, "remote", "set-url", "origin", "git@gitlab.com:a/b.git")
}

func TestIsGitHub(t *testing.T) {
	for remote, want := range map[string]bool{
		"git@github.com:o/r.git":               true,
		"https://GitHub.com/o/r.git":           true,
		"ssh://git@ssh.github.com:443/o/r.git": true,
		"git@gh-work:o/r.git":                  true,
		"https://gitlab.com/o/github-m.git":    false,
		"/tmp/github/r.git":                    false,
		"../r.git":                             false,
		"file:///tmp/r.git":                    false,
	} {
		if got := isGitHub(remote); got != want {
			t.Errorf("%s: got %v, want %v", remote, got, want)
		}
	}
}

func TestAppliesFailsClosed(t *testing.T) {
	t.Chdir(t.TempDir())
	if out, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	if err := os.WriteFile(".git/config", []byte("[[["), 0o600); err != nil {
		t.Fatal(err)
	}
	if !Applies() {
		t.Error("a broken repository must stay guarded")
	}
}
