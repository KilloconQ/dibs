package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/KilloconQ/dibs/internal/claim"
)

type memory struct {
	claims []claim.Claim
	next   int64
	// beforeAdd simulates a rival writing between List and Add.
	beforeAdd func()
}

func (m *memory) List() ([]claim.Claim, error) { return slices.Clone(m.claims), nil }

func (m *memory) Add(c claim.Claim) (claim.Claim, error) {
	if f := m.beforeAdd; f != nil {
		m.beforeAdd = nil
		f()
	}
	m.next++
	c.ID = m.next
	m.claims = append(m.claims, c)
	return c, nil
}

func (m *memory) Update(c claim.Claim) error {
	i := slices.IndexFunc(m.claims, func(x claim.Claim) bool { return x.ID == c.ID })
	m.claims[i] = c
	return nil
}

func (m *memory) Remove(c claim.Claim) error {
	m.claims = slices.DeleteFunc(m.claims, func(x claim.Claim) bool { return x.ID == c.ID })
	return nil
}

func setup() (*memory, *time.Time, Service, Service) {
	m, now := &memory{}, time.Now()
	clock := func() time.Time { return now }
	return m, &now,
		Service{Store: m, Me: claim.Holder{User: "ana", Agent: "a"}, Now: clock},
		Service{Store: m, Me: claim.Holder{User: "luis", Agent: "b"}, Now: clock}
}

func TestClaimLifecycle(t *testing.T) {
	m, now, ana, luis := setup()
	if _, err := ana.Claim("1", []string{"src/auth"}); err != nil {
		t.Fatal(err)
	}
	var conflict *ConflictError
	if _, err := luis.Claim("2", []string{"src"}); !errors.As(err, &conflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	if _, err := ana.Claim("1", []string{"src/auth", "docs"}); err != nil || len(m.claims) != 1 {
		t.Fatalf("reclaim should replace: %v, %v", m.claims, err)
	}
	if err := luis.Release("1"); !errors.Is(err, ErrNoClaim) {
		t.Fatalf("cannot release another holder's claim: %v", err)
	}
	*now = now.Add(claim.TTL)
	if _, err := ana.Renew("1"); !errors.Is(err, ErrNoClaim) {
		t.Fatalf("expired claim must not renew: %v", err)
	}
	if _, err := luis.Claim("2", []string{"src"}); err != nil {
		t.Fatalf("expired claim must not block: %v", err)
	}
}

func TestClaimLosesRace(t *testing.T) {
	m, _, ana, luis := setup()
	m.beforeAdd = func() {
		if _, err := luis.Claim("2", []string{"src"}); err != nil {
			t.Fatal(err)
		}
	}
	var conflict *ConflictError
	if _, err := ana.Claim("1", []string{"src/auth"}); !errors.As(err, &conflict) {
		t.Fatalf("want conflict, got %v", err)
	}
	if len(m.claims) != 1 || m.claims[0].Holder != luis.Me {
		t.Fatalf("loser must withdraw: %v", m.claims)
	}
}

func TestCheck(t *testing.T) {
	_, _, ana, _ := setup()
	if _, err := ana.Claim("1", []string{"src"}); err != nil {
		t.Fatal(err)
	}
	out, err := ana.Check([]string{"src/a.go", "go.mod"})
	if err != nil || !slices.Equal(out, []string{"go.mod"}) {
		t.Fatalf("got %v, %v", out, err)
	}
}
