# Quality

What every review checks. Go through it before handoff too.

## Review: tests

- [ ] Refusals and edge cases are tested, not only the happy path.
- [ ] No test was removed, skipped or weakened without explicit approval.
- [ ] Every new test fails when the behavior it names is broken.
- [ ] A test of a failure checks the error or message.

## Review: code structure

- [ ] Existing helpers are reused, not rewritten.
- [ ] No helper or options struct exists only to satisfy a linter.
- [ ] No boolean parameter selects between two behaviors.

## Review: errors and security

- [ ] No secret, token or credential appears in output, logs, error messages or committed files.
- [ ] Every new `//nolint` or `//nomutant` was approved and explains why the finding is wrong.
- [ ] No `any` or discarded error (`_ =`) added only to silence the compiler or a linter.
- [ ] Anything that can be nil is checked before use.

## Review: writing

- [ ] Every new or changed comment and doc line follows `## Writing (comments and docs)` in AGENTS.md.

## Review: validation

- [ ] Every required check under `## Validation` in AGENTS.md ran and passed.
