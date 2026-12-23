// Command dibs reserves paths of a GitHub repository between coding agents.
package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/KilloconQ/dibs/internal/app"
	"github.com/KilloconQ/dibs/internal/claim"
	"github.com/KilloconQ/dibs/internal/cli"
	"github.com/KilloconQ/dibs/internal/git"
	"github.com/KilloconQ/dibs/internal/github"
)

func main() {
	os.Exit(cli.CLI{
		In:     os.Stdin,
		Out:    os.Stdout,
		Err:    os.Stderr,
		Locate: git.Locate,
		Uncommitted: func() ([]string, error) {
			root, err := git.Root()
			if err != nil {
				return nil, err
			}
			return git.Uncommitted(root)
		},
		Service: service,
		Changed: func() ([]string, error) {
			root, err := git.Root()
			if err != nil {
				return nil, err
			}
			return git.Changed(root)
		},
	}.Run(os.Args[1:]))
}

func service() (app.Service, error) {
	agent := os.Getenv("DIBS_AGENT")
	if agent == "" {
		// One agent per worktree unless told otherwise.
		root, err := git.Root()
		if err != nil {
			return app.Service{}, err
		}
		host, err := os.Hostname()
		if err != nil {
			return app.Service{}, err
		}
		agent = host + ":" + filepath.Base(root)
	}
	store := github.New()
	user, err := store.Login()
	if err != nil {
		return app.Service{}, err
	}
	return app.Service{Store: store, Me: claim.Holder{User: user, Agent: agent}, Now: time.Now}, nil
}
