package git

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Locate returns file relative to its worktree root. guarded is false for
// files that claims do not govern: ignored ones and those outside this
// repository. Other worktrees of this repository are guarded.
func Locate(file string) (rel string, guarded bool, err error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", false, err
	}
	// The file and its directories may not exist yet: resolve symlinks on the
	// closest existing one.
	dir, rest := filepath.Dir(abs), filepath.Base(abs)
	for {
		if _, err := os.Stat(dir); err == nil {
			break
		}
		dir, rest = filepath.Dir(dir), filepath.Join(filepath.Base(dir), rest)
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return "", false, err
	}

	here, err := run("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", false, err
	}
	out, err := run("-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir", "--show-toplevel")
	if err != nil {
		return "", false, nil // not inside a worktree
	}
	there, root, _ := strings.Cut(strings.TrimSpace(out), "\n")
	if there != strings.TrimSpace(here) {
		return "", false, nil
	}
	rel, err = filepath.Rel(root, filepath.Join(dir, rest))
	if err != nil {
		return "", false, err
	}
	_, err = run("-C", root, "check-ignore", "-q", "--", rel)
	if err == nil {
		return "", false, nil
	}
	// check-ignore exits 1 when the file is not ignored.
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return filepath.ToSlash(rel), true, nil
	}
	return "", false, err
}
