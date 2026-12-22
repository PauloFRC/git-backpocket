# clone and setup

- `bpk clone <owner/repo | url> [dir] [--private <url>]`
- `bpk setup [<url>] [--backup]`

## Problem

On a new machine both repos must be cloned into one work tree without overwriting files.

## Users

A developer who already has a backpocket remote and moves to another machine or clone.

## Behavior

### clone

- **FR-7.1** Clone the public repo.
- **FR-7.2** Take the backpocket URL from `--private`, or else from the [private URL rule](init.md#private-url-rule). Never guess other names, such as `private-{repo}`.
- **FR-7.3** If the private repo is missing or inaccessible, still finish the public clone, and warn with the `bpk setup <url>` command to run later.
- **FR-7.4** Otherwise run `setup`.

### setup

- **FR-8.1** Attach a backpocket to an existing public clone: bare-clone it into `.git/backpocket.git`, then configure the upstream and default branch.
- **FR-8.2** Check out without `-f`. If a file exists with different content, stop and list the conflicts. `--backup` moves each one to `<file>.backpocket-bak` and continues.
- **FR-8.3** Generate the managed exclude block, and the agent-visibility file if enabled.

## Acceptance criteria

- One `bpk clone` gives a work tree with public and private files, and public `git status` is clean.
- With no accessible private repo, the public clone is usable and the warning contains the command to run.
- A conflicting file is unchanged without `--backup`, and preserved as `.backpocket-bak` with it.

## Out of scope

- Creating a missing private repo: use `bpk init`.
