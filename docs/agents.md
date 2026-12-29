# Using dibs with agents

dibs does not depend on any particular agent. There are three layers; use the ones
your tools allow.

## 1. Instructions (any agent)

Put this in the file your agent reads (`AGENTS.md`, `CLAUDE.md` or similar):

```md
Before editing, run `dibs claim <issue> <paths>`. If it is refused, do not edit
those paths: pick other work or tell the user. Run `dibs renew <issue>` on long
tasks and `dibs release <issue>` when done.
```

The agent can ignore instructions, so add at least one of the next two.

## 2. Git hook (any agent or person)

Rejects a push that contains changes outside your claims.

```sh
hook="$(git rev-parse --git-path hooks)/pre-push"
[ -e "$hook" ] || { printf '#!/bin/sh\nexec dibs check\n' > "$hook" && chmod +x "$hook"; }
```

## 3. Blocking edits (agents or editors with hooks)

Call `dibs allows <file>` before an edit and stop the edit if it does not exit `0`.
Each tool has its own hook format; check its documentation.

### Claude Code

`dibs hook` understands Claude Code's events. Add to `.claude/settings.json` in a
project, or `~/.claude/settings.json` for all of them:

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

Committing it in a project blocks edits for anyone without dibs installed.

## Where it applies

`hook` and `allows` only act in git repositories with a GitHub `origin`. Turn them off
in one repository with `git config dibs.off true`.
