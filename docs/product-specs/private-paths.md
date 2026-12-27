# add and rm

- `bpk add <path>...`
- `bpk rm <path>...`

## Problem

Making a path private takes several steps across two repos. In the wrong order, the file is briefly visible to the public repo.

## Users

Anyone choosing which files of a project are private.

## Behavior

### add

- **FR-2.1** Append each path to `paths` in the manifest, relative to the project root and with a leading `/`, so `add kanban/` covers only the top-level `kanban/` and not `src/kanban/`. Store directories as `/dir/`, so files created later are covered. Escape characters that are special in gitignore syntax. A path that an entry already covers gets no new entry; the other steps still run.
- **FR-2.2** Regenerate the managed exclude block before staging, so the path is never visible to the public repo.
- **FR-2.3** If the public repo tracks a matching file, remove it from the public index, keep it on disk, and remind the user to commit the removal in the public repo. If it is in public history, warn that it remains there and suggest history-rewriting tools; never run them.
- **FR-2.4** Stage the path and the manifest in the backpocket. Do not commit. Files that are also ignored follow FR-2.8.
- **FR-2.5** Refuse:
  - the project root, `.git` and anything inside it;
  - paths outside the work tree, or reached through a symlink;
  - the manifest, `.ignore` and `.rgignore`;
  - paths that do not exist. Patterns such as `*.local.md` are written in the manifest by hand.
- **FR-2.6** Refuse a path that would stay visible to the public repo because another rule re-includes it (for example `!kanban/`). Such a rule can be in a public `.gitignore`, which overrides `.git/info/exclude`, or below the managed block in `.git/info/exclude`. Name the file, line and rule.
- **FR-2.7** Warn when another local public branch still tracks the path, and name the branch: switching to it overwrites the private file (SR-5).
- **FR-2.8** Some private files are also ignored by a public `.gitignore` or by the user's global ignore file:
  - a file that an entry matches directly is saved anyway;
  - a new file covered only through its directory is skipped, and `status` lists it (FR-4.4);
  - if the private directory itself is ignored, everything in it is saved.
- **FR-2.9** Check every path before changing anything. If one is refused, or its public index entry differs from both the file and the last public commit, fail and change nothing. If a later step fails, undo the earlier ones. After an interruption, running the same `add` again completes it.

### rm

- **FR-3.1** Remove the path from the manifest and the backpocket index, and stage the manifest. Do not commit. The file stays on disk in this clone.
- **FR-3.2** Remove it from the managed block and warn that:
  - the public repo can now see it, unless another rule hides it. To keep it hidden, add it to `.git/info/exclude` outside the managed block;
  - the next `sync` of every other clone deletes it there (FR-6.10).
- **FR-3.3** Each path must be an entry in `paths`, written in any form `add` accepts. Refuse a path covered only by a wider entry, and name that entry. Refuse a path no entry covers. If one path is refused, change nothing.

## Acceptance criteria

- After `add kanban/`, a new file in `kanban/` does not appear in public `git status`.
- After `add kanban/`, a new file in `src/kanban/` still appears in public `git status`, and the backpocket does not track it.
- Adding a publicly tracked file leaves it on disk, tracked only by the backpocket, with the history warning shown.
- Adding a directory with publicly tracked files does the same for each of them.
- Each refused path fails without changing the manifest, either index or the exclude file, even when the other paths are valid.
- `add .` fails and changes nothing.
- Adding the same path twice leaves one entry.
- Adding a path re-included by a rule in a public `.gitignore`, or below the managed block, fails without changing anything and names the file, line and rule.
- Adding a path tracked by another local public branch succeeds and names the branch.
- `add AGENTS.local.md` stages the file when the public `.gitignore` has `*.local.md`.
- After `rm`, the file is still on disk, and both warnings are shown.
- `rm kanban/card.md` fails and names `/kanban/` when that is the entry.

## Out of scope

- Rewriting public history.
- Making one file public inside a private directory.
