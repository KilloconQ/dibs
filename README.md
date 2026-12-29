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

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/KilloconQ/dibs/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/KilloconQ/dibs/main/install.ps1 | iex
```

Needs git and an authenticated [`gh`](https://cli.github.com).

## Commands

| Command | What it does |
|---|---|
| `dibs claim <issue> <path>...` | Reserve paths, relative to the repository root |
| `dibs status` | Show who holds what |
| `dibs renew <issue>` | Extend your claim; claims expire after 2 hours |
| `dibs release <issue>` | Drop it; closing the issue also releases |
| `dibs check` | Fail if you changed files outside your claims |

Add `--json` for machine-readable output. Exit codes: `0` ok, `1` refused, `2` error.

dibs works with any agent, or none: it is a command line tool.

Working alone on one machine? Use [local mode](docs/commands.md#local-mode): no issues, no network.

## Documentation

- [Installing and updating](docs/installation.md)
- [Commands](docs/commands.md)
- [Using it with agents](docs/agents.md)
- [How it works, and its limits](docs/how-it-works.md)

## License

[MIT](LICENSE)
