# Quality

What every review checks. Go through it before handoff too.

## Review: tests

- [ ] Refusals and edge cases are tested, not only the happy path.

## Review: errors and security

- [ ] No secret, token or credential appears in output, logs, error messages or committed files.
- [ ] No `any` or discarded error (`_ =`) added only to silence the compiler or a linter.
- [ ] Anything that can be nil is checked before use; no linter here proves it across functions.

## Review: validation

- [ ] Every check under `## Validation` in AGENTS.md ran and passed.
