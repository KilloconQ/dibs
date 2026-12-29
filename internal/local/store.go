// Package local stores claims in the repository's git directory, which every
// worktree of a clone shares.
package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/KilloconQ/dibs/internal/claim"
)

// Store implements app.Store on a JSON file.
type Store struct{ Dir string }

func (s Store) file() string { return filepath.Join(s.Dir, "claims.json") }

// List returns every stored claim.
func (s Store) List() ([]claim.Claim, error) {
	data, err := os.ReadFile(s.file())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var claims []claim.Claim
	if err := json.Unmarshal(data, &claims); err != nil {
		return nil, fmt.Errorf("corrupt %s: %w", s.file(), err)
	}
	return claims, nil
}

// Add saves a claim with an ID greater than any stored one.
func (s Store) Add(c claim.Claim) (claim.Claim, error) {
	err := s.change(func(all []claim.Claim) []claim.Claim {
		c.ID = time.Now().UnixNano()
		for _, other := range all {
			c.ID = max(c.ID, other.ID+1)
		}
		return append(all, c)
	})
	return c, err
}

func (s Store) Update(c claim.Claim) error {
	return s.change(func(all []claim.Claim) []claim.Claim {
		for i := range all {
			if all[i].ID == c.ID {
				all[i] = c
			}
		}
		return all
	})
}

func (s Store) Remove(c claim.Claim) error {
	return s.change(func(all []claim.Claim) []claim.Claim {
		return slices.DeleteFunc(all, func(x claim.Claim) bool { return x.ID == c.ID })
	})
}

// change rewrites the file under a lock, dropping claims that expired a day ago.
func (s Store) change(edit func([]claim.Claim) []claim.Claim) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()

	all, err := s.List()
	if err != nil {
		return err
	}
	all = slices.DeleteFunc(edit(all), func(c claim.Claim) bool { return time.Since(c.Expires) > 24*time.Hour })
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.file())
}

// lock creates an exclusive lock file.
// ponytail: a lock left by a crash is taken over after 30s; use flock if that bites.
func (s Store) lock() (func(), error) {
	path := filepath.Join(s.Dir, "lock")
	deadline := time.Now().Add(5 * time.Second)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if info, statErr := os.Stat(path); statErr == nil && time.Since(info.ModTime()) > 30*time.Second {
			_ = os.Remove(path)
			continue
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("cannot lock %s: %w", path, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
