// Package app implements the use cases on top of the claim rules.
package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/KilloconQ/dibs/internal/claim"
)

// Store persists claims.
type Store interface {
	// List returns the claims on open issues, expired ones included.
	List() ([]claim.Claim, error)
	// Add saves a claim and returns it with its ID.
	Add(claim.Claim) (claim.Claim, error)
	Update(claim.Claim) error
	Remove(claim.Claim) error
}

// ConflictError lists the claims that prevent an operation.
type ConflictError struct{ Claims []claim.Claim }

func (e *ConflictError) Error() string { return "already claimed by someone else" }

// ErrNoClaim means the holder has no usable claim on the issue.
var ErrNoClaim = errors.New("you have no claim on that task")

// Service runs the use cases for one holder.
type Service struct {
	Store Store
	Me    claim.Holder
	Now   func() time.Time
	// Lenient requires claims only while another holder has an active one.
	Lenient bool
}

// Claim reserves paths for a task, replacing the holder's previous claim on it.
func (s Service) Claim(task string, raw []string) (claim.Claim, error) {
	var none claim.Claim
	task, err := claim.CleanTask(task)
	if err != nil {
		return none, err
	}
	paths, err := claim.CleanPaths(raw)
	if err != nil {
		return none, err
	}
	all, err := s.Store.List()
	if err != nil {
		return none, err
	}
	if b := s.blockers(all, task, paths); len(b) > 0 {
		return none, &ConflictError{b}
	}

	mine, err := s.Store.Add(claim.Claim{Task: task, Holder: s.Me, Paths: paths, Expires: s.Now().Add(claim.TTL).UTC()})
	if err != nil {
		return none, err
	}

	// Someone may have claimed between List and Add: read again, oldest wins.
	// ponytail: assumes the store shows earlier writes at once; a real lock needs a server.
	all, err = s.Store.List()
	if err != nil {
		return none, errors.Join(err, s.Store.Remove(mine))
	}
	var older []claim.Claim
	for _, c := range s.blockers(all, task, paths) {
		if c.ID < mine.ID {
			older = append(older, c)
		}
	}
	if len(older) > 0 {
		if err := s.Store.Remove(mine); err != nil {
			return none, fmt.Errorf("lost the race and could not withdraw the claim: %w", err)
		}
		return none, &ConflictError{older}
	}

	for _, c := range all {
		if c.Holder == s.Me && c.Task == task && c.ID != mine.ID {
			if err := s.Store.Remove(c); err != nil {
				return none, fmt.Errorf("claimed, but could not remove the previous claim: %w", err)
			}
		}
	}
	return mine, nil
}

func (s Service) blockers(all []claim.Claim, task string, paths []string) []claim.Claim {
	var out []claim.Claim
	for _, c := range all {
		if c.Blocks(s.Me, task, paths, s.Now()) {
			out = append(out, c)
		}
	}
	return out
}

// Status returns the active claims.
func (s Service) Status() ([]claim.Claim, error) {
	all, err := s.Store.List()
	if err != nil {
		return nil, err
	}
	out := []claim.Claim{}
	for _, c := range all {
		if c.Active(s.Now()) {
			out = append(out, c)
		}
	}
	return out, nil
}

// Renew extends an active claim. An expired one must be claimed again,
// because someone else may have taken its paths in the meantime.
func (s Service) Renew(task string) (claim.Claim, error) {
	task, err := claim.CleanTask(task)
	if err != nil {
		return claim.Claim{}, err
	}
	active, err := s.Status()
	if err != nil {
		return claim.Claim{}, err
	}
	for _, c := range active {
		if c.Holder == s.Me && c.Task == task {
			c.Expires = s.Now().Add(claim.TTL).UTC()
			return c, s.Store.Update(c)
		}
	}
	return claim.Claim{}, ErrNoClaim
}

// Release removes the holder's claim on a task.
func (s Service) Release(task string) error {
	task, err := claim.CleanTask(task)
	if err != nil {
		return err
	}
	all, err := s.Store.List()
	if err != nil {
		return err
	}
	found := false
	for _, c := range all {
		if c.Holder == s.Me && c.Task == task {
			if err := s.Store.Remove(c); err != nil {
				return err
			}
			found = true
		}
	}
	if !found {
		return ErrNoClaim
	}
	return nil
}

// Check returns the changed files that the holder's active claims do not cover.
func (s Service) Check(changed []string) ([]string, error) {
	active, err := s.Status()
	if err != nil {
		return nil, err
	}
	var paths []string
	others := false
	for _, c := range active {
		if c.Holder == s.Me {
			paths = append(paths, c.Paths...)
		} else {
			others = true
		}
	}
	outside := []string{}
	if s.Lenient && !others {
		return outside, nil
	}
	for _, f := range changed {
		if !claim.Covers(paths, f) {
			outside = append(outside, f)
		}
	}
	return outside, nil
}
