package local

import (
	"sync"
	"testing"
	"time"

	"github.com/KilloconQ/dibs/internal/app"
	"github.com/KilloconQ/dibs/internal/claim"
)

func TestConcurrentClaimsOnlyOneWins(t *testing.T) {
	store := Store{t.TempDir()}
	var wg sync.WaitGroup
	won := make(chan string, 8)
	for _, agent := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := app.Service{Store: store, Me: claim.Holder{User: "u", Agent: agent}, Now: time.Now}
			if _, err := s.Claim(agent, []string{"src"}); err == nil {
				won <- agent
			}
		}()
	}
	wg.Wait()
	claims, err := store.List()
	if err != nil || len(won) != 1 || len(claims) != 1 {
		t.Fatalf("winners %d, stored %v, %v", len(won), claims, err)
	}
}
