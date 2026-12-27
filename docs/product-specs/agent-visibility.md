# Agent visibility

## Problem

ripgrep, fd and most coding-agent search tools respect `.git/info/exclude`, so hiding private files from the public repo also hides them from agents.

## Users

Developers whose coding agents need to find private files.

## Behavior

- **AV-1** Keep a managed block of negations (`!/kanban/`) in `.ignore`. Each clone generates its own: neither repo tracks it. An entry in `paths` that is already a negation is written without the `!`.
- **AV-2** Controlled by `agent_visible`: on by default in the global config, overridable per project.
- **AV-3** If the public repo tracks `.ignore`, use `.rgignore`. If it tracks both, generate neither and warn.
- **AV-4** Update the file whenever the managed exclude block is updated.
- **AV-5** When `agent_visible` is turned off, remove the managed block. Delete the file only if nothing else is in it.

## Acceptance criteria

- With `agent_visible = true`, `rg` finds text in a private file and public `git status` does not show the file.
- A `.ignore` tracked by the public repo is not modified.
- Two clones with different global `agent_visible` values can both `sync` without changing each other's `.ignore`.
- Turning `agent_visible` off keeps the user's own lines in `.ignore`.

## Out of scope

- Search tools that read neither `.ignore` nor `.rgignore`.
