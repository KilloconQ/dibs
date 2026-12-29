package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/KilloconQ/dibs/internal/update"
)

// version is set by the release build.
var version = ""

func current() string {
	if version != "" {
		return version
	}
	// `go install ...@v1.2.3` records the version here.
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "dev"
}

func executable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(path)
}

// selfUpdate implements `dibs update`.
func selfUpdate() int {
	u := update.New(2 * time.Minute)
	latest, err := u.Latest()
	if err == nil && !update.Newer(latest, current()) {
		fmt.Printf("dibs %s: nothing to update (latest release %s)\n", current(), latest)
		return 0
	}
	var path string
	if err == nil {
		path, err = executable()
	}
	if err == nil {
		err = u.Install(latest, path)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "update failed:", err)
		return 2
	}
	fmt.Println("updated to", latest)
	return 0
}

// notify runs at most once a day, after a command. It never fails the command
// and writes only to stderr. The hook does not call it.
func notify() {
	cache, err := os.UserCacheDir()
	if err != nil || !update.Due(filepath.Join(cache, "dibs", "update-check"), time.Now()) {
		return
	}
	latest, err := update.New(2 * time.Second).Latest()
	if err != nil || !update.Newer(latest, current()) {
		return
	}
	out, err := exec.Command("git", "config", "--global", "--type=bool", "--get", "dibs.autoupdate").Output()
	if err == nil && strings.TrimSpace(string(out)) == "true" {
		path, err := executable()
		if err == nil {
			err = update.New(2*time.Minute).Install(latest, path)
		}
		if err == nil {
			fmt.Fprintln(os.Stderr, "dibs updated to", latest)
			return
		}
		fmt.Fprintln(os.Stderr, "dibs auto-update failed:", err)
	}
	fmt.Fprintf(os.Stderr, "dibs %s is available (you have %s): run `dibs update`\n", latest, current())
}
