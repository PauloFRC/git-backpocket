# Worktrees

Worktree support is not scheduled yet; see the versions in [index.md](index.md#versions).

## Problem

Private files are not in a new linked worktree. Some should be shared by all worktrees (a kanban board), others should be separate for each.

## Users

Developers and agents working in several linked worktrees of one project.

## Behavior

Until worktrees are supported, bpk refuses to run in a linked worktree (`--git-dir` and `--git-common-dir` differ) and names the main worktree to run it from.

Once supported:

- **WT-1** Detect or provision linked worktrees through `bpk` commands, without git hooks.
- **WT-2** `shared` paths: symlink to the main checkout's copy. Only directories, unless `allow_file_symlinks = true`, which warns that atomic saves break file symlinks.
- **WT-3** `worktree` paths: a separate backpocket clone at `$(git rev-parse --git-path backpocket.git)`, run inside the worktree. Copies sync through the remote.
- **WT-4** Where symlinks are unavailable (Windows without Developer Mode), fall back to WT-3 and warn.

## Acceptance criteria

- Until worktrees are supported, any command in a linked worktree fails, changes nothing and prints the main worktree's path.
- An edit to a `shared` directory in one worktree is visible in all of them.
- An edit to a `worktree` path reaches another worktree only through the remote.

## Out of scope

- Symlinks in the main checkout: private files there are always real files.
