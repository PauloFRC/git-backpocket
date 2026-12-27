# AGENTS.md

A map: rules for every task here, details in the linked docs. Open a doc when the task touches it.

## Project

`bpk` (binary `git-backpocket`) is a Go CLI that keeps private files, such as task notes and agent instructions, at their normal paths inside a public project. It versions them in a second git repo, the backpocket, stored at `.git/backpocket.git` with its own private remote. Private paths are hidden from the public repo through `.git/info/exclude`.

## Validation

Run each check at the stage given for it.

```bash
make validate        # after every iteration and before a commit
make validate-task   # before review
make validate-deep   # on demand, slow
make fix             # fix format and lint
```

## Rules

- `main` packages live in `cmd/<name>/`, everything else in `internal/`.
- Run the `git` CLI, never go-git. Use only options that exist in git 2.30; `ARCHITECTURE.md` lists the known traps.
- Before writing code that runs git, read SR-1 in `docs/SECURITY.md`: inherited `GIT_*` variables can redirect writes into the public repo.

## Principles

- Enforce invariants mechanically. A rule that matters becomes a lint, test or check.
- Hide before staging. A private path is never visible to the public repo, not even briefly.
- Never lose user files. No silent overwrite, force-push or hard reset.

## Code style

- Follow the [Google Go style guide](https://google.github.io/styleguide/go/).
- Wrap errors with `%w`. Return an error or log it, never both.
- When a value can only be one of a fixed list, give it a named type and declare its constants in one block.
- When each option carries different data, use an interface with an unexported method, marked `//sumtype:decl`.

## Writing (comments and docs)

- Comment only what would surprise a reader of the code: a tool's odd behavior, a hidden constraint, a non-obvious contract. Delete comments that restate names, types or control flow.
- State the surprising fact and stop. The code already shows what is done about it, so leave out "so ...", "because ..." and "which means ...".
- One comment, one fact, one short line, next to the code it explains. If it needs more, use a better name or extract a function. If the reader would still need the function's body, keep the code inline and comment the reason.
- Exception: the entry file of a package with several files opens with one sentence on what the package is responsible for.
- Example. Bad: "Refuses to replace a file bpk did not write, and lists the conflicts instead." Good: "Never overwrites a file it did not write."
- TODOs are acceptable for features agreed to be implemented in the future.

## Prohibited Actions

- Do NOT commit or push without explicit approval.
- Do NOT disable, loosen or bypass a project check (lint rule, type check, test, coverage floor, mutation gate, guardrail), in its config or inline, without explicit approval.
- Do NOT add `//nolint` or `//nomutant` without explicit approval.

## Docs

- `ARCHITECTURE.md`: code map, components, module boundaries.
- `docs/product-specs/index.md`: what the product and each feature must do; versions, and what is in scope now.
- `docs/DEVELOPMENT.md`: how to structure and write code. Read it before changing code.
- `docs/TESTING.md`: how to run and write tests.
- `docs/QUALITY.md`: review checklist.
- `docs/SECURITY.md`: secrets, trust boundaries, data handling.
