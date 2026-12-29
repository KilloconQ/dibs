# How it works

A claim is a comment on a GitHub issue: who, which paths, and when it expires. There is
no server or database. Only comments from repository owners, members and
collaborators count.

1. `claim` reads the active claims and refuses if the issue or a path is taken.
2. It writes the comment, then reads again. If two agents claimed at once, the older
   comment wins and the other withdraws.
3. Claims expire after 2 hours unless renewed. Closing the issue releases them.

## Limits

- It coordinates cooperating people and agents; it is not access control.
- Race resolution relies on re-reading GitHub, not on a real lock.
- Shell commands can write files; the Claude Code hook only reports that afterwards.
- `allows` and `hook` judge by the repository of the directory they run in.
- `check` looks at the current worktree, not at the exact refs being pushed.
- It needs GitHub: if a claim cannot be verified, edits are blocked.

## Code layout

```text
cmd/dibs         wiring and self-update
internal/claim   overlap and expiry rules, no I/O
internal/app     use cases and the Store interface
internal/github  Store on top of gh
internal/git     local worktree state
internal/cli     commands, output and hooks
internal/update  releases and checksums
```
