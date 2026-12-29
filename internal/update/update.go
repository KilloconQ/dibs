// Package update finds and installs newer releases of dibs.
package update

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const repo = "KilloconQ/dibs"

// Updater reads releases. The fields exist so that tests can replace them.
type Updater struct {
	API, Downloads string
	Client         *http.Client
}

// New returns an Updater for the public releases on GitHub.
func New(timeout time.Duration) Updater {
	return Updater{
		API:       "https://api.github.com/repos/" + repo,
		Downloads: "https://github.com/" + repo + "/releases/download",
		Client:    &http.Client{Timeout: timeout},
	}
}

// Asset is the release file name for this platform.
func Asset() string {
	name := "dibs_" + runtime.GOOS + "_" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func (u Updater) get(url string) ([]byte, error) {
	res, err := u.Client.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 100<<20))
}

// Latest returns the tag of the newest release.
func (u Updater) Latest() (string, error) {
	data, err := u.get(u.API + "/releases/latest")
	if err != nil {
		return "", err
	}
	var release struct {
		Tag string `json:"tag_name"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return "", err
	}
	if _, ok := parse(release.Tag); !ok {
		return "", fmt.Errorf("unexpected release tag %q", release.Tag)
	}
	return release.Tag, nil
}

// Install replaces the executable at path with the one of the release,
// after checking it against the release checksums.
func (u Updater) Install(tag, path string) error {
	sums, err := u.get(u.Downloads + "/" + tag + "/checksums.txt")
	if err != nil {
		return err
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == Asset() {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("release %s has no checksum for %s", tag, Asset())
	}
	binary, err := u.get(u.Downloads + "/" + tag + "/" + Asset())
	if err != nil {
		return err
	}
	if got := sha256.Sum256(binary); hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("checksum mismatch for %s: nothing was changed", Asset())
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".dibs-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(binary)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	// Windows cannot overwrite a running executable, but can rename it.
	old := path + ".old"
	_ = os.Remove(old)
	if err := os.Rename(path, old); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("%w (restore: %v)", err, os.Rename(old, path))
	}
	_ = os.Remove(old) // fails on Windows while running; removed next time
	return nil
}

// Newer reports whether latest is a later version than current. Development
// builds are never considered outdated.
func Newer(latest, current string) bool {
	l, ok := parse(latest)
	c, ok2 := parse(current)
	if !ok || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// parse accepts exactly vMAJOR.MINOR.PATCH.
func parse(v string) (out [3]int, ok bool) {
	rest, found := strings.CutPrefix(v, "v")
	parts := strings.Split(rest, ".")
	if !found || len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Due reports whether the daily check should run, and records that it did.
// stamp is the file whose age marks the last check.
func Due(stamp string, now time.Time) bool {
	if info, err := os.Stat(stamp); err == nil && now.Sub(info.ModTime()) < 24*time.Hour {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(stamp), 0o755); err != nil {
		return false
	}
	return os.WriteFile(stamp, nil, 0o644) == nil && os.Chtimes(stamp, now, now) == nil
}
