package update

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.2.0", "v0.1.9", true},
		{"v0.10.0", "v0.9.0", true},
		{"v0.1.0", "v0.1.0", false},
		{"v0.1.0", "v0.2.0", false},
		{"v0.2.0", "dev", false},
		{"v0.2.0", "v0.1.1-0.20261229-abcdef", false},
	}
	for _, c := range cases {
		if got := Newer(c.latest, c.current); got != c.want {
			t.Errorf("Newer(%s, %s) = %v", c.latest, c.current, got)
		}
	}
}

func TestInstallVerifiesChecksum(t *testing.T) {
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte("new")))
	served := "new"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if filepath.Base(r.URL.Path) == "checksums.txt" {
			fmt.Fprintf(w, "%s  %s\n", sum, Asset())
			return
		}
		fmt.Fprint(w, served)
	}))
	defer server.Close()
	u := Updater{Downloads: server.URL, Client: server.Client()}
	path := filepath.Join(t.TempDir(), "dibs")
	if err := os.WriteFile(path, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	read := func() string { b, _ := os.ReadFile(path); return string(b) }

	served = "tampered"
	if err := u.Install("v1.0.0", path); err == nil || read() != "old" {
		t.Fatalf("a bad download must change nothing: %v, %q", err, read())
	}
	served = "new"
	if err := u.Install("v1.0.0", path); err != nil || read() != "new" {
		t.Fatalf("got %v, %q", err, read())
	}
}

func TestDue(t *testing.T) {
	stamp, now := filepath.Join(t.TempDir(), "a", "stamp"), time.Now()
	if !Due(stamp, now) || Due(stamp, now.Add(time.Hour)) || !Due(stamp, now.Add(25*time.Hour)) {
		t.Fatal("want one check per day")
	}
}
