# add and rm

- `bpk add <path>...`
- `bpk rm <path>... [--keep-excluded]`

## Problem

Making a path private takes several steps across two repos. In the wrong order, the file is briefly visible to the public repo.

## Users

Anyone choosing which files of a project are private.

## Behavior

### add

- **FR-2.1** Append each path to `paths` in the manifest, relative to the project root and with a leading `/`, so `add kanban/` covers only the top-level `kanban/` and not `src/kanban/`. Store directories as `/dir/`, so files created later are covered.
- **FR-2.2** Regenerate the managed exclude block before staging, so the path is never visible to the public repo.
- **FR-2.3** If the public repo tracks a matching path, run `git rm --cached` on it and warn that it remains in public history. Suggest history-rewriting tools; never run them.
- **FR-2.4** Stage the path and the manifest in the backpocket. Do not commit.
- **FR-2.5** Refuse paths outside the work tree, paths inside `.git/`, and the manifest itself.
- **FR-2.6** Refuse a path that would stay visible to the public repo because a rule in a public `.gitignore` re-includes it (for example `!kanban/`), since such a rule overrides `.git/info/exclude`. Change nothing and name the file, line and rule.

### rm

- **FR-3.1** Remove the path from the manifest and the backpocket index. The file stays on disk.
- **FR-3.2** Remove it from the managed block and warn that the public repo can now see it. `--keep-excluded` keeps it hidden.

## Acceptance criteria

- After `add kanban/`, a new file in `kanban/` does not appear in public `git status`.
- After `add kanban/`, a new file in `src/kanban/` still appears in public `git status`, and the backpocket does not track it.
- Adding a publicly tracked file leaves it on disk, tracked only by the backpocket, with the history warning shown.
- Each refused path fails without changing the manifest, the index or the exclude file.
- After `rm`, the file is still on disk.
- Adding a path re-included by a public `.gitignore` rule fails without changing anything and names the file, line and rule.

## Out of scope

- Rewriting public history.
