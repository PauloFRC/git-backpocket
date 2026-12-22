# add and rm

- `bpk add <path>...`
- `bpk rm <path>... [--keep-excluded]`

## Problem

Making a path private takes several steps across two repos. In the wrong order, the file is briefly visible to the public repo.

## Users

Anyone choosing which files of a project are private.

## Behavior

### add

- **FR-2.1** Append each path to `paths` in the manifest. Store directories as `dir/`, so files created later are covered.
- **FR-2.2** Regenerate the managed exclude block before staging, so the path is never visible to the public repo.
- **FR-2.3** If the public repo tracks a matching path, run `git rm --cached` on it and warn that it remains in public history. Suggest history-rewriting tools; never run them.
- **FR-2.4** Stage the path and the manifest in the backpocket. Do not commit.
- **FR-2.5** Refuse paths outside the work tree, paths inside `.git/`, and the manifest itself.

### rm

- **FR-3.1** Remove the path from the manifest and the backpocket index. The file stays on disk.
- **FR-3.2** Remove it from the managed block and warn that the public repo can now see it. `--keep-excluded` keeps it hidden.

## Acceptance criteria

- After `add kanban/`, a new file in `kanban/` does not appear in public `git status`.
- Adding a publicly tracked file leaves it on disk, tracked only by the backpocket, with the history warning shown.
- Each refused path fails without changing the manifest, the index or the exclude file.
- After `rm`, the file is still on disk.

## Out of scope

- Rewriting public history.
