# Quality

What every review checks. Go through it before handoff too.

## Review: tests

- [ ] Refusals and edge cases are tested, not only the happy path.
- [ ] No test was removed, skipped or weakened without explicit approval.

## Review: errors and security

- [ ] No secret, token or credential appears in output, logs, error messages or committed files.
- [ ] No `any` or discarded error (`_ =`) added only to silence the compiler or a linter.
- [ ] Anything that can be nil is checked before use.

## Review: writing

- [ ] Every new or changed comment and doc line follows `## Writing (comments and docs)` in AGENTS.md.

## Review: validation

- [ ] `make validate` ran and passed. For a milestone, `make validate-slow` instead.
