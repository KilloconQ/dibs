package claim

import (
	"testing"
	"time"
)

func TestBlocks(t *testing.T) {
	now := time.Now()
	ana, luis := Holder{"ana", "a"}, Holder{"luis", "b"}
	held := Claim{Task: "1", Holder: ana, Paths: []string{"src/auth"}, Expires: now.Add(time.Hour)}

	cases := []struct {
		name string
		h    Holder
		task string
		path string
		at   time.Time
		want bool
	}{
		{"same path", luis, "2", "src/auth", now, true},
		{"child", luis, "2", "src/auth/login.go", now, true},
		{"parent", luis, "2", "src", now, true},
		{"sibling with common prefix", luis, "2", "src/authz", now, false},
		{"same issue", luis, "1", "docs", now, true},
		{"own claim", ana, "2", "src/auth", now, false},
		{"expired", luis, "2", "src/auth", now.Add(2 * time.Hour), false},
	}
	for _, c := range cases {
		if got := held.Blocks(c.h, c.task, []string{c.path}, c.at); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCleanPaths(t *testing.T) {
	got, err := CleanPaths([]string{"./src/auth/"})
	if err != nil || got[0] != "src/auth" {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range []string{"", ".", "..", "../x", "/etc", "src/*"} {
		if _, err := CleanPaths([]string{bad}); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
