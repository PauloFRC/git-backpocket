# AGENTS.md

A map: rules for every task here, details in the linked docs. Open a doc when the task touches it.

## Project

`bpk` (binary `git-backpocket`) is a Go CLI that keeps private files, such as kanban boards, task notes and agent instructions, at their normal paths inside a public project. It versions them in a second git repo, the backpocket, stored at `.git/backpocket.git` with its own private remote. Private paths are hidden from the public repo through `.git/info/exclude`.

## Validation

Everything here must pass before a commit. Stage first: the secret scan reads only staged changes.

```bash
npx --yes markdownlint-cli2@latest "**/*.md"
betterleaks git --staged --confidence=medium --redact
```

```bash
make validate
make fix
```

## Rules

- `main` packages live in `cmd/<name>/`, everything else in `internal/`.
- Run the `git` CLI, never go-git. Use only options that exist in git 2.30; `ARCHITECTURE.md` lists the known traps.
- Before writing code that runs git, read SR-1 in `docs/SECURITY.md`: inherited `GIT_*` variables can redirect writes into the public repo.

## Principles

- Enforce invariants mechanically. A rule that matters becomes a lint, test or check.
- Parse at the boundary. External data is validated into typed structures where it enters.
- Prefer boring technology. Stable, well-known dependencies are easier to reason about.
- Hide before staging. A private path is never visible to the public repo, not even briefly.
- Never lose user files. No silent overwrite, force-push or hard reset.

## Code style

- Comment only what the code does not make obvious, such as a reason or a constraint. Keep comments short and in plain, direct language.
- Use only ASCII characters.
- Follow the [Google Go style guide](https://google.github.io/styleguide/go/). 
- Wrap errors with `%w`. Return an error or log it, never both.

## Prohibited Actions

- Do NOT commit or push without explicit approval.
- Do NOT disable, loosen or bypass a project check (lint rule, type check, test, coverage floor, guardrail), in its config or inline, without explicit approval.

## Docs

- `ARCHITECTURE.md`: code map, components, module boundaries.
- `docs/product-specs/index.md`: what the product and each feature must do; versions, and what is in scope now.
- `docs/TESTING.md`: how to run and write tests.
- `docs/QUALITY.md`: review checklist.
- `docs/SECURITY.md`: secrets, trust boundaries, data handling.
