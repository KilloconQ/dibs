package git

import (
	"os"
	"os/exec"
	"slices"
	"testing"
)

func TestChangedWithoutCommitsOrOrigin(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init", "-q"}, {"add", "staged"}} {
		if args[0] == "add" {
			os.WriteFile("staged", nil, 0o600)
			os.WriteFile("loose", nil, 0o600)
		}
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%s", out)
		}
	}
	got, err := Changed(".")
	slices.Sort(got)
	if err != nil || !slices.Equal(got, []string{"loose", "staged"}) {
		t.Fatalf("got %v, %v", got, err)
	}
}
