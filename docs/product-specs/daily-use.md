# status, commit, sync and passthrough

- `bpk status`
- `bpk commit [-m <msg>] [git commit flags]`
- `bpk sync [-m <msg>]`
- `bpk sync --continue | --abort`
- `bpk <log | show | diff | ...>`

## Problem

Private files change all the time. Saving and syncing them must be quick and must never lose work.

## Users

Developers and coding agents working in a project with a backpocket.

## Behavior

### status

- **FR-4.1** Show modified, deleted and untracked files that match the manifest. Read-only: it never changes the exclude file.
- **FR-4.2** Show problems: dual-tracked paths, a managed block out of sync with the manifest (suggest `bpk doctor --fix`), a `sync` stopped by a conflict, and ahead/behind state against the remote as of the last fetch. With no remote, show `local only`, which is not a problem.
- **FR-4.3** Report a private path that has become visible because a rule re-includes it, naming the file, line and rule. The rule can be in a public `.gitignore` or below the managed block in `.git/info/exclude`.
- **FR-4.4** List the private files that are not saved because they are also ignored (FR-2.8).
- **FR-4.5** Warn about private files that another local public branch still tracks, naming the branch (SR-5).

### commit

- **FR-5.1** Re-sync the managed block, then stage the manifest and everything that matches it (new, modified, deleted). FR-2.8 decides which ignored files are saved.
- **FR-5.2** Drop from the index any tracked file no pattern covers anymore, except the manifest. Keep it on disk, and give the same warnings as `rm` (FR-3.2).
- **FR-5.3** Pass remaining flags to `git commit`. Refuse `--dry-run`, suggesting `bpk status`, and refuse paths: a commit always saves everything.
- **FR-5.4** Re-sync the managed block after committing if needed.
- **FR-5.5** If a private path has become visible as described in FR-4.3, still save the files and warn with the same file, line and rule.
- **FR-5.6** With nothing to commit, succeed, and say whether the managed block was repaired.
- **FR-5.7** If the public repo tracks a file that matches the manifest, fail before changing anything, name the file and suggest `bpk add <path>`, which removes it from the public index (FR-2.3).

### sync

- **FR-6.1** Run these steps in order:
  1. Commit if there are changes, as `bpk commit` does (default message `bpk sync <timestamp>`).
  2. Fetch.
  3. Check the incoming files (FR-6.7).
  4. Hide the incoming private paths (FR-6.3).
  5. Rebase the local commits onto the fetched branch.
  6. Re-sync the managed block with the resulting manifest.
  7. Push.
- **FR-6.2** Never force-push or hard-reset. On a conflict, stop, list the conflicted files, and say to edit them and run `bpk sync --continue`, or to run `bpk sync --abort`.
- **FR-6.3** Before the rebase writes any file, read the manifest from the fetched commit and add its paths to the managed block, keeping the current ones. Until the rebase finishes or is aborted, the block hides the paths of both manifests. If the fetched manifest cannot be read, stop before the rebase.
- **FR-6.4** Use the remote's default branch. Never assume `main`. If the remote has no branches, skip steps 3 to 6, then push the local branch and set the upstream.
- **FR-6.5** If a private path has become visible as described in FR-4.3, still save the files and warn with the same file, line and rule.
- **FR-6.6** While a conflict is unresolved:
  - `sync --continue` marks the conflicted files as resolved, continues the rebase, and runs steps 6 and 7. It refuses while a file still has conflict markers or the manifest cannot be read. It can stop at another conflict.
  - `sync --abort` returns to the state after step 1 and re-syncs the managed block.
  - `status` and passthrough work. Every other command that changes the backpocket or the manifest fails and suggests these two.
  - With no conflict in progress, both flags fail and change nothing.
- **FR-6.7** Stop before the rebase if a file that is new in the fetched commits:
  - is tracked by the public repo here. Name it and suggest updating the public branch;
  - exists on disk, untracked, with different content, even if it is ignored. Name it and suggest `bpk add <path>`, which makes it a normal conflict, or moving it. A file with identical content is not a problem.
- **FR-6.8** With no remote, fail before committing and suggest `bpk remote add origin <url>`.
- **FR-6.9** If the push is rejected because the remote has new commits, keep the local commits and suggest running `bpk sync` again.
- **FR-6.10** Files deleted or removed with `bpk rm` in another clone are deleted from disk here. List them, say that the backpocket's history still has them, and show how to restore one.

### Passthrough

- **FR-11.1** `log`, `show`, `diff`, `blame`, `grep`, `shortlog`, `ls-files`, `fetch`, `push` and `remote` run git against the backpocket, with their arguments unchanged. They work even when the manifest cannot be read.
- **FR-11.2** Any other subcommand that is not a bpk command fails as unknown and runs nothing. The error lists the commands above and shows how to run git directly on the backpocket, with `--git-dir` and `--work-tree`.

## Acceptance criteria

### status and commit

- A new `kanban/card-12.md` shows as untracked in `bpk status` and is included by `bpk commit`.
- `bpk status` leaves the exclude file unchanged, even when it is out of sync.
- `bpk status` shows `local only` after `bpk init --local`.
- `bpk status` reports a dual-tracked file, a managed block out of sync, and the number of commits ahead and behind.
- `bpk status` reports a private path re-included by a public `.gitignore` rule, or by a rule below the managed block, with the file, line and rule.
- `bpk commit` still saves a private path re-included by a public `.gitignore` rule and warns with the file, line and rule.
- With `*.tmp` in the public `.gitignore`, `bpk commit` skips a new `kanban/a.tmp` and `bpk status` lists it.
- `bpk commit` with only the managed block out of sync repairs it and succeeds.
- `bpk commit` fails and changes nothing when the public repo tracks a file that matches the manifest.
- After an entry is removed from the manifest by hand, `bpk commit` stops tracking its files, keeps them on disk and warns.

### sync

- Two clones that change different files converge after each runs `sync`.
- A conflicting `sync` loses no commit on either side. After the files are edited, `sync --continue` finishes it.
- `sync --abort` restores the files as they were after the local commit.
- When both clones add a private path, the manifest conflicts, and neither path is visible to the public repo at any point.
- A private path pulled by `sync` is never visible to the public repo, even if the command is interrupted.
- An untracked local file that also arrives from the remote with different content is unchanged, and `sync` names it.
- After `rm` and `sync` in one clone, `sync` in the other deletes the file and lists it.
- `sync` with no remote fails without committing.
- `sync` works when the default branch is not `main`.
- `bpk sync` still saves a private path re-included by a public `.gitignore` rule and warns with the file, line and rule.

### Passthrough

- `bpk log` shows the backpocket's commits.
- `bpk clean -fd` fails and deletes nothing.

## Out of scope

- Automatic conflict resolution.
- Background sync.
