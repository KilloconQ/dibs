package app

import "testing"

func TestLenientRequiresClaimsOnlyWithCompany(t *testing.T) {
	_, _, ana, luis := setup()
	ana.Lenient = true
	if out, err := ana.Check([]string{"a.go"}); err != nil || len(out) != 0 {
		t.Fatalf("alone: %v, %v", out, err)
	}
	if _, err := luis.Claim("x", []string{"docs"}); err != nil {
		t.Fatal(err)
	}
	if out, err := ana.Check([]string{"a.go"}); err != nil || len(out) != 1 {
		t.Fatalf("with company: %v, %v", out, err)
	}
}
