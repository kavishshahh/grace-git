# Grace

<p align="center">
  <img src="assets/grace-logo.png" alt="Grace logo" width="360">
</p>

Turn Git into a royal language.

Grace is a cross-platform CLI that wraps Git in a medieval command style. You still get real Git under the hood, but the experience feels more like commanding a kingdom than interrogating a repository.

```sh
grace inspect
grace proclaim "Fix login bug"
grace dispatch
```

```text
🏰 The kingdom has matters awaiting Your Majesty's judgment.

📜 Your decree has been sealed within the Royal Archives.

⚔️  The decree has reached the distant kingdom.
```

## Demo

Watch Grace hold court:

![Grace demo](assets/grace-demo.gif)

[Open the MP4 demo](assets/grace-demo.mp4)

## The Idea

Git is powerful. Git is everywhere. Git is also, occasionally, a tiny bureaucratic thundercloud.

Grace keeps Git fully intact and adds a more delightful layer on top:

- `status` becomes `inspect`
- `commit` becomes `proclaim`
- `push` becomes `dispatch`
- `pull` becomes `summon`
- branches become thrones
- logs become chronicles

No repository changes. No replacement version control system. Just Git, wearing a crown.

## Install

Download the latest release from:

[github.com/kavishshahh/grace-git/releases/latest](https://github.com/kavishshahh/grace-git/releases/latest)

### Windows

Download:

```text
GraceSetup-<version>-windows-amd64.exe
```

Open it, click through the installer, then open a new terminal:

```powershell
grace inspect
```

The installer places Grace in your user programs folder and adds it to your PATH automatically.

If you prefer PowerShell:

```powershell
iwr https://raw.githubusercontent.com/kavishshahh/grace-git/master/scripts/install.ps1 -UseB | iex
```

### macOS and Linux

```sh
curl -fsSL https://raw.githubusercontent.com/kavishshahh/grace-git/master/scripts/install.sh | sh
```

The installer uses `/usr/local/bin` when writable, otherwise `~/.local/bin`.

## Royal Commands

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

## A Royal Session

```sh
grace inspect
```

```text
🏰 Peace reigns throughout the kingdom.

No matters require Your Majesty's attention.
```

```sh
grace appoint feature/auth
```

```text
👑 You now preside over the throne of 'feature/auth'.
```

```sh
grace proclaim "Add login validation"
```

```text
📜 Your decree has been sealed within the Royal Archives.
```

```sh
grace dispatch
```

```text
⚔️  The decree has reached the distant kingdom.
```

## The Royal Court

Run Grace with no command to enter interactive court mode:

```sh
grace
```

```text
👑 Welcome back, Your Majesty.

The Royal Court awaits your command.

> inspect
> proclaim "Polish the README"
> dispatch
```

The court supports command history, arrow-key navigation, `exit`, `quit`, and Ctrl+C.

## What Grace Is Not

Grace is not a Git replacement.

Grace does not invent a new repository format, hide Git compatibility, or store secret state inside your project. Each command maps to a normal Git command and runs through the Git already installed on your machine.

If Git can work in your repository, Grace can hold court there.

## Releasing

Create and push a version tag:

```sh
git tag v0.1.1
git push origin v0.1.1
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

Grace is written in Go and uses Cobra for the CLI.

```sh
go mod tidy
go build ./...
go test ./...
```

Git must be installed and available on `PATH`.

## Tagline

Grace: turn Git into a royal language.
