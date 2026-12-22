# Agent visibility

## Problem

ripgrep, fd and most coding-agent search tools respect `.git/info/exclude`, so hiding private files from the public repo also hides them from agents.

## Users

Developers whose coding agents need to find private files.

## Behavior

- **AV-1** Keep a managed block of negations (`!/kanban/`) in `.ignore`, tracked by the backpocket and excluded from the public repo. If the public repo already tracks `.ignore`, use `.rgignore`.
- **AV-2** Controlled by `agent_visible`: on by default in the global config, overridable per project.

## Acceptance criteria

- With `agent_visible = true`, `rg` finds text in a private file and public `git status` does not show the file.
- A `.ignore` tracked by the public repo is not modified.

## Out of scope

- Search tools that read neither `.ignore` nor `.rgignore`.
