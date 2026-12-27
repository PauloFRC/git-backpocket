# clone and setup

- `bpk clone <owner/repo | url> [dir] [--private <url>]`
- `bpk setup [<url>] [--backup]`

## Problem

On a new machine both repos must be cloned into one work tree without overwriting files.

## Users

A developer who already has a backpocket remote and moves to another machine or clone.

## Behavior

### clone

- **FR-7.1** Clone the public repo. `owner/repo` means a GitHub repository, cloned through `gh`, unless a local path with that name exists.
- **FR-7.2** Take the backpocket URL from `--private`, or else from the [private URL rule](init.md#private-url-rule). Never guess other names, such as `private-{repo}`.
- **FR-7.3** If the private repo is missing or inaccessible, still finish the public clone, and warn with the `bpk setup <url>` command to run later. Leave credentials out of the printed URL.
- **FR-7.4** Otherwise run `setup`. If it fails, keep the public clone and show the error.

### setup

- **FR-8.1** Attach a backpocket to an existing public clone. Without `<url>`, use the private URL rule. Configure it as `init` does, with an upstream on the remote's default branch, so that `status` can report ahead/behind.
- **FR-8.2** Compare before writing. If a file from the backpocket exists on disk with different content, change nothing and list the conflicts. A file with identical content is kept. `--backup` moves each conflicting file to `<file>.backpocket-bak` and continues. If that name is taken, add the first free number: `<file>.backpocket-bak.2`.
- **FR-8.3** Generate the managed exclude block from the backpocket's manifest before writing or moving any file. Generate the agent-visibility file if enabled.
- **FR-8.4** Backups are hidden from the public repo by the managed block, and never saved in the backpocket.
- **FR-8.5** Refuse and change nothing:
  - outside the work tree of a git repo;
  - if a backpocket already exists;
  - if the remote has no commits: suggest `bpk init --remote <url>`;
  - if the remote has no valid manifest;
  - if the public repo tracks a file that the backpocket also tracks, even with `--backup`. Name it, and suggest updating the public branch or removing the file from it;
  - if a rule would re-include a private path (FR-2.6).
- **FR-8.6** `.git/backpocket.git` appears only when every other step is done. After a failure or an interruption, running `setup` again starts over.

## Acceptance criteria

- One `bpk clone` gives a work tree with public and private files, and public `git status` is clean.
- With no accessible private repo, the public clone is usable and the warning contains the command to run.
- A conflicting file is unchanged without `--backup`, and preserved as `.backpocket-bak` with it.
- After a conflict, `setup --backup` succeeds without any cleanup.
- `setup --backup` keeps an existing `.backpocket-bak` file, and public `git status` shows no backup.
- No private file is visible to the public repo at any point of `setup`, even if it is interrupted.
- An interrupted `setup` succeeds when it is run again.
- `setup` fails and changes nothing when the public repo tracks a file of the backpocket.
- After `setup`, `bpk status` reports ahead/behind.

## Out of scope

- Creating a missing private repo: use `bpk init`.
