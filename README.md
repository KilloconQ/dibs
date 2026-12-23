<div align="center">

# dibs

**Call dibs on code before your coding agent touches it.**

Path reservations for people and agents sharing a repository, stored in GitHub issues.
No server, no database.

![License: MIT](https://img.shields.io/badge/license-MIT-blue)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)

</div>

```console
$ dibs claim 12 src/auth
#12  ana/laptop:api  until 3:40PM  src/auth

$ dibs claim 15 src          # someone else, overlapping
already claimed by someone else
#12  ana/laptop:api  until 3:40PM  src/auth
```

## Install

Needs Go, git and an authenticated [`gh`](https://cli.github.com).

```sh
go install github.com/KilloconQ/dibs/cmd/dibs@latest
```

## Commands

| Command | What it does |
|---|---|
| `dibs claim <issue> <path>...` | Reserve paths, relative to the repository root |
| `dibs status` | Show who holds what |
| `dibs renew <issue>` | Extend your claim; claims expire after 2 hours |
| `dibs release <issue>` | Drop it; closing the issue also releases |
| `dibs check` | Fail if you changed files outside your claims |

Add `--json` for machine-readable output. Exit codes: `0` ok, `1` refused, `2` error.

Each worktree counts as one agent. Set `DIBS_AGENT` when several agents share one.

## Claude Code

Add to your project's `.claude/settings.json` and commit it:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Edit|Write|NotebookEdit",
        "hooks": [{ "type": "command", "command": "dibs hook || exit 2" }]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Bash",
        "hooks": [{ "type": "command", "command": "dibs hook || exit 2" }]
      }
    ]
  }
}
```

Edits to unclaimed files are blocked. Shell writes cannot be prevented, only reported
back to the agent. If a claim cannot be verified, the hook blocks.

Then tell the agent how to use it, in `CLAUDE.md` (or `AGENTS.md` for other tools):

```md
Before editing, run `dibs claim <issue> <paths>`. If it is refused, do not edit
those paths: pick other work or tell the user. Run `dibs renew <issue>` on long
tasks and `dibs release <issue>` when done.
```

## Pre-push hook

```sh
hook="$(git rev-parse --git-path hooks)/pre-push"
[ -e "$hook" ] || { printf '#!/bin/sh\nexec dibs check\n' > "$hook" && chmod +x "$hook"; }
```

## How it works

A claim is a comment on an issue labeled `dibs`. Only comments from repository
owners, members and collaborators count. When two claims race, both re-read after
writing and the older one wins.

```text
cmd/dibs         wiring
internal/claim   overlap and expiry rules, no I/O
internal/app     use cases and the Store interface
internal/github  Store on top of gh
internal/git     local worktree state
internal/cli     commands, output and the Claude Code hook
```

## Limits

- It coordinates cooperating people; it is not access control.
- Race resolution relies on re-reading, not on a real lock.
- Paths are case-sensitive and globs are not supported.
- `check` looks at the current worktree, not at the exact refs being pushed.
- It depends on GitHub being available.

## License

[MIT](LICENSE)
