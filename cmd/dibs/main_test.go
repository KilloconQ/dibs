package main

import (
	"strings"
	"testing"
)

func TestChecksForUpdates(t *testing.T) {
	for args, want := range map[string]bool{
		"status": true, "--json status": true, "claim 1 a": true,
		"hook": false, "check": false, "--json check": false, "allows a": false, "--json allows a": false, "": false,
	} {
		if got := checksForUpdates(strings.Fields(args)); got != want {
			t.Errorf("%q: got %v, want %v", args, got, want)
		}
	}
}
