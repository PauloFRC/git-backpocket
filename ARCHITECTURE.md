# Architecture Overview

`bpk` is a Go CLI that gives a project a second git repository, the backpocket, sharing the same work tree. It has no daemon, database or git hooks: every command reads the manifest, runs the `git` CLI (and `gh` to create the remote) and exits. Behavior lives in `docs/product-specs/`.

## Project Structure

- `cmd/git-backpocket/`: the `main` package and the end-to-end scripts in `testdata/script/`. The binary name makes `git backpocket ...` work; `bpk` is an optional symlink to it.
- `internal/app/`: command dispatch and usage text. Other code goes under `internal/`.
- `internal/bpktest/`: end-to-end harness. It runs the scripts and checks each call for exposed or lost files.
- `docs/`: product specs and project docs.
- `.github/workflows/`: CI.

What bpk creates in a user's project:

```text
PROJ/
|-- .git/
|   |-- info/exclude       <- managed block
|   `-- backpocket.git/    <- bare private repo, work tree = PROJ/
|-- .backpocket.toml       <- manifest, tracked by the backpocket
|-- .ignore                <- managed block, tracked by neither repo
|-- kanban/                <- private, real files
`-- src/                   <- public
```

## High-Level System Diagram

```mermaid
flowchart LR
  user[User or agent] --> bpk
  bpk -->|reads, writes| manifest[.backpocket.toml]
  manifest -->|generates| blocks[Managed blocks: info/exclude, .ignore]
  blocks -->|hide private paths from| public[Public repo: .git]
  bpk -->|git CLI| backpocket[Backpocket: .git/backpocket.git]
  bpk -->|git CLI| public
  backpocket <-->|pull, push| remote[Private remote]
  bpk -->|gh CLI, init only| remote
```

## Core Components

- **Manifest**: the only source of truth for private paths and project settings. Everything derived is regenerated from it and the global config.
- **Managed blocks**: sections between `# BEGIN backpocket` and `# END backpocket`. Written only when the content changes; text outside them is never touched. `.gitignore` is never used.
- **Git access**: shells out to `git`, not go-git, so user config, credentials, hooks and `includeIf` work as usual. Environment rules: SR-1 in `docs/SECURITY.md`.

### Path resolution

`.git` is a file in submodules and linked worktrees, so `.git/...` in these docs means a path resolved through git:

| Location | Resolved as |
|---|---|
| Backpocket | `$(git rev-parse --git-common-dir)/backpocket.git` |
| Exclude file | `$(git rev-parse --git-path info/exclude)` |

git can print these paths relative to the directory it ran in. Make them absolute in Go, also before comparing them.

### Git version

Requires git >= 2.30 (TR-1). Newer options to avoid:

| Option | Needs | Use instead |
|---|---|---|
| `rev-parse --path-format=absolute` | 2.31 | Resolve in Go |
| `ls-files --format` | 2.38 | Plain or `--stage` output, with `-z` |
| `for-each-ref %(ahead-behind:)` | 2.41 | `rev-list --left-right --count` |

### Git traps

- `git check-ignore -v kanban/` prints nothing when a rule re-includes the directory. Without the trailing `/` it names the rule.
- git overwrites an ignored file without asking when a checkout, merge or rebase brings a file with the same path.
- `git clone --bare` sets no fetch refspec, so the clone has no remote-tracking branches.

### Distribution

One static binary for linux and macOS (amd64, arm64) and windows, released with goreleaser through Homebrew, Scoop and `go install` (TR-2).

## Module boundaries

Production modules, from high level to low level. Each one may import only the modules below it.

1. `cmd/git-backpocket`: only starts the program. It passes the arguments to `internal/app` and exits with the returned code. Go enforces that nothing imports it, because a `main` package cannot be imported.
2. `internal/app`: exposes `Run`, which takes the arguments and output writers and returns the exit code.

Test code:

- `internal/bpktest`: exposes `Params` and `FailGH` to the end-to-end tests. Only tests import it (`depguard`). It never imports production code (checked in review).
- Production code never imports test libraries (`depguard`).

List every new module here, and add its boundaries to `depguard` in `.golangci.yml`.

## Glossary

- Public repo: the project's normal `.git`.
- Backpocket: the bare private repo at `.git/backpocket.git`.
- Manifest: `.backpocket.toml`.
- Managed block: the part of a file that bpk generates and owns.
- Private path: a gitignore-syntax pattern listed in the manifest.
- Dual-tracked: tracked by both repos, which is always a problem (SR-3).
