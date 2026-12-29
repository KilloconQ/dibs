# Commands

| Command | What it does |
|---|---|
| `dibs claim <task> <path>...` | Reserve paths for an open issue. Claiming the same issue again replaces your paths |
| `dibs status` | List active claims |
| `dibs renew <task>` | Extend your claim by 2 hours |
| `dibs release <task>` | Drop your claim. Closing the issue releases too |
| `dibs check` | Fail if the worktree changed files outside your claims |
| `dibs allows <file>...` | Exit `0` if you may edit the files |
| `dibs hook` | Claude Code hook, reads the event from stdin |
| `dibs update` | Install the latest release |
| `dibs version` | Print the version |

`--json` gives machine-readable output for `claim`, `status`, `renew`, `release`,
`check` and `allows`.

Exit codes: `0` ok, `1` refused, `2` error. `hook` uses `2` to block, as Claude Code expects.

## Paths

Relative to the repository root. A directory covers everything inside it. Paths are
case-sensitive and globs are not supported.

```sh
dibs claim 12 src/auth docs/auth.md
```

## Who is "you"

Your GitHub user plus an agent name: by default the machine and worktree folder, so two
worktrees are two agents. Set `DIBS_AGENT` when several agents share a worktree.

## Local mode

```sh
git config --global dibs.mode local   # or without --global, for one repository
```

Claims live in the clone's git directory, shared by its worktrees: no GitHub, no
network, and the task is any name (`dibs claim login src/auth`). A claim is only
required while another agent holds one. Two agents that edit without claiming are not
detected, and a submodule is its own repository: claims of the parent do not cover
it. In GitHub mode the task must be an open issue number.
