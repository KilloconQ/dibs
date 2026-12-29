# Installing and updating

Requirements: git, [`gh`](https://cli.github.com) signed in (`gh auth login`), and a
repository with a GitHub `origin` and issues enabled.

## Install

| System | Command | Installed to |
|---|---|---|
| macOS, Linux | `curl -fsSL https://raw.githubusercontent.com/KilloconQ/dibs/main/install.sh \| sh` | `~/.local/bin` |
| Windows | `irm https://raw.githubusercontent.com/KilloconQ/dibs/main/install.ps1 \| iex` | `%LOCALAPPDATA%\dibs` |
| With Go | `go install github.com/KilloconQ/dibs/cmd/dibs@latest` | `$(go env GOPATH)/bin` |

Set `DIBS_DIR` to install somewhere else. Both scripts verify the release checksum.

## Update

```sh
dibs version
dibs update
```

After a command, at most once a day, dibs tells you on stderr that a newer release
exists. `hook`, `allows` and `check` never look for updates.

To install new releases automatically (off by default):

```sh
git config --global dibs.autoupdate true
```

This trusts every future release of this repository. Checksums catch corrupted
downloads, not a compromised release.

## Uninstall

Delete the binary, and remove the hook and instructions you added.
