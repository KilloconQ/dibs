// Command dibs reserves paths of a GitHub repository between coding agents.
package main

import (
	"fmt"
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
	args := os.Args[1:]
	if len(args) == 1 {
		switch args[0] {
		case "version", "--version":
			fmt.Println(current())
			return
		case "update":
			os.Exit(selfUpdate())
		}
	}
	code := cli.CLI{
		In:      os.Stdin,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Applies: git.Applies,
		Locate:  git.Locate,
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
	}.Run(args)
	if checksForUpdates(args) {
		notify()
	}
	os.Exit(code)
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

// checksForUpdates excludes what guards edits and pushes: hook, allows and check.
// --json may come before the command.
func checksForUpdates(args []string) bool {
	for _, a := range args {
		if a != "--json" {
			return a != "hook" && a != "allows" && a != "check"
		}
	}
	return false
}
