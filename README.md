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

## Development

```sh
go mod tidy
go build ./...
go test ./...
```

Git must be installed and available on `PATH`.
