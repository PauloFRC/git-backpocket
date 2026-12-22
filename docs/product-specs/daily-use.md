# status, commit, sync and passthrough

- `bpk status`
- `bpk commit [-m <msg>] [git commit flags]`
- `bpk sync [-m <msg>]`
- `bpk <any git command>`

## Problem

Private files change all the time. Saving and syncing them must be quick and must never lose work.

## Users

Developers and coding agents working in a project with a backpocket.

## Behavior

### status

- **FR-4.1** Show modified, deleted and untracked files that match the manifest. Read-only: it never changes the exclude file.
- **FR-4.2** Show problems: dual-tracked paths, a managed block out of sync with the manifest (suggest `bpk doctor --fix`), and ahead/behind state against the remote.

### commit

- **FR-5.1** Re-sync the managed block, then stage the manifest and everything that matches it (new, modified, deleted).
- **FR-5.2** Drop from the index any tracked file no pattern covers anymore. Keep it on disk.
- **FR-5.3** Pass remaining flags to `git commit`.
- **FR-5.4** Re-sync the managed block after committing if needed.

### sync

- **FR-6.1** Commit if there are changes (default message `bpk sync <timestamp>`), then `pull --rebase`, then `push`.
- **FR-6.2** Never force-push or hard-reset. On a conflict, stop in a normal git conflict state and print instructions.
- **FR-6.3** Re-read the manifest and re-sync the managed block before and after the pull, which may add private paths.
- **FR-6.4** Use the remote's default branch. Never assume `main`.

### Passthrough

- **FR-11.1** Any unrecognized subcommand runs git against the backpocket: `bpk log`, `bpk diff`, `bpk push`.

## Acceptance criteria

- A new `kanban/card-12.md` shows as untracked in `bpk status` and is included by `bpk commit`.
- `bpk status` leaves the exclude file unchanged, even when it is out of sync.
- Two clones that change different files converge after each runs `sync`.
- A conflicting `sync` loses no commit on either side and can be continued with normal git commands.
- A private path pulled by `sync` is hidden from the public repo when the command ends.
- `sync` works when the default branch is not `main`.

## Out of scope

- Automatic conflict resolution.
- Background sync.
