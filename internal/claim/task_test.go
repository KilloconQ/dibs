package claim

import "testing"

func TestCleanTask(t *testing.T) {
	for _, same := range []string{"12", "#12", "012", "+12", " 12 "} {
		if got, err := CleanTask(same); err != nil || got != "12" {
			t.Errorf("%q: got %q, %v", same, got, err)
		}
	}
	if got, err := CleanTask("login"); err != nil || got != "login" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "#", "0", "-3"} {
		if _, err := CleanTask(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
