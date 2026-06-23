# Grace

Grace turns Git into a royal language.

It is a cross-platform CLI wrapper around Git. Grace does not replace Git or reimplement version control; it runs ordinary Git commands and narrates common outcomes with a polished medieval tone.

## Commands

| Grace | Git |
| --- | --- |
| `grace inspect` | `git status` |
| `grace proclaim "message"` | `git commit -m "message"` |
| `grace dispatch` | `git push` |
| `grace summon` | `git pull` |
| `grace herald` | `git fetch` |
| `grace throne <branch>` | `git checkout <branch>` |
| `grace appoint <branch>` | `git checkout -b <branch>` |
| `grace unite <branch>` | `git merge <branch>` |
| `grace chronicles` | `git log --oneline --decorate --graph -n 20` |
| `grace vault` | `git stash` |
| `grace restore` | `git stash pop` |
| `grace pardon <revision>` | `git revert <revision>` |
| `grace decree <tag>` | `git tag <tag>` |

## Interactive Court

Run Grace without arguments to enter the Royal Court REPL:

```sh
grace
```

The REPL supports history, arrow-key navigation, `exit`, `quit`, and Ctrl+C.

## Install

Download a binary from the [latest GitHub release](https://github.com/kavishshahh/grace-git/releases/latest), or use the installer for your OS.

Windows:

Download `GraceSetup-<version>-windows-amd64.exe` from the latest release, open it, then follow the installer. It installs Grace and adds it to your user PATH automatically. Open a new terminal after installation and run `grace inspect`.

If you download the Windows zip manually, extract it first, right-click `install.ps1`, choose "Run with PowerShell", then open a new terminal.

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/kavishshahh/grace-git/master/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
iwr https://raw.githubusercontent.com/kavishshahh/grace-git/master/scripts/install.ps1 -UseB | iex
```

The Windows installer places `grace.exe` in `%LOCALAPPDATA%\Programs\Grace` and adds that folder to your user PATH. The macOS/Linux installer uses `/usr/local/bin` when writable, otherwise `~/.local/bin`.

## Releasing

Create and push a version tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions will publish release archives for:

| OS | CPU | Asset |
| --- | --- | --- |
| macOS Intel | amd64 | `grace_<version>_darwin_amd64.tar.gz` |
| macOS Apple Silicon | arm64 | `grace_<version>_darwin_arm64.tar.gz` |
| Linux | amd64 | `grace_<version>_linux_amd64.tar.gz` |
| Linux | arm64 | `grace_<version>_linux_arm64.tar.gz` |
| Windows | amd64 | `grace_<version>_windows_amd64.zip` |
| Windows | arm64 | `grace_<version>_windows_arm64.zip` |
| Windows installer | amd64 | `GraceSetup-<version>-windows-amd64.exe` |
| Windows installer | arm64 | `GraceSetup-<version>-windows-arm64.exe` |

## Development

```sh
go mod tidy
go build ./...
go test ./...
```

Git must be installed and available on `PATH`.
