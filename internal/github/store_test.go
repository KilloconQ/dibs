package github

import (
	"testing"

	"github.com/KilloconQ/dibs/internal/claim"
)

func TestBodyRoundTripAndTrust(t *testing.T) {
	text, err := body(claim.Claim{Holder: claim.Holder{User: "forged", Agent: "x-->"}, Paths: []string{"a-->b"}})
	if err != nil {
		t.Fatal(err)
	}
	c := comment{ID: 7, Body: text, Association: "COLLABORATOR"}
	c.User.Login = "ana"
	got, ok := parse(c, 3)
	if !ok || got.ID != 7 || got.Task != "3" || got.Holder.User != "ana" || got.Paths[0] != "a-->b" {
		t.Fatalf("got %+v, %v", got, ok)
	}
	c.Association = "NONE"
	if _, ok := parse(c, 3); ok {
		t.Fatal("outsiders must be ignored")
	}
}
