package cli

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/KilloconQ/dibs/internal/app"
)

func TestHook(t *testing.T) {
	const input = `{"tool_input":{"file_path":"/repo/a.go"}}`
	down := func() (app.Service, error) { return app.Service{}, errors.New("offline") }

	cases := []struct {
		name    string
		in      string
		guarded bool
		want    int
	}{
		{"outside the repository", input, false, OK},
		{"cannot verify fails closed", input, true, hookBlock},
		{"bad input", "nope", false, hookBlock},
		{"no file", "{}", false, hookBlock},
		{"shell with changes, cannot verify", `{"tool_name":"Bash"}`, false, hookBlock},
	}
	for _, tc := range cases {
		c := CLI{
			Applies: func() bool { return true },
			In:      strings.NewReader(tc.in), Err: io.Discard, Service: down,
			Uncommitted: func() ([]string, error) { return []string{"a.go"}, nil },
			Locate:      func(string) (string, bool, error) { return "a.go", tc.guarded, nil },
		}
		if got := c.Run([]string{"hook"}); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
