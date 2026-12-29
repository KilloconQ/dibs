package cli

import (
	"errors"
	"io"
	"testing"

	"github.com/KilloconQ/dibs/internal/app"
)

func TestAllows(t *testing.T) {
	down := func() (app.Service, error) { return app.Service{}, errors.New("offline") }
	cases := []struct {
		name             string
		applies, guarded bool
		want             int
	}{
		{"not a guarded repository", false, true, OK},
		{"ignored file", true, false, OK},
		{"cannot verify", true, true, Failed},
	}
	for _, tc := range cases {
		c := CLI{
			Out: io.Discard, Service: down,
			Applies: func() bool { return tc.applies },
			Locate:  func(string) (string, bool, error) { return "a.go", tc.guarded, nil },
		}
		if got := c.Run([]string{"allows", "a.go"}); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
