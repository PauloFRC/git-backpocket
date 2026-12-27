# Quality

What every review checks. Go through it before handoff too.

## Review: structure

- [ ] The public functions and types of each new or changed module tell what it does without opening their bodies.
- [ ] Every new package with several files opens with one sentence on what it is responsible for.
- [ ] No new function, type or layer forwards calls without hiding a detail, or must be read together with its caller to make sense.
- [ ] Dependencies match `## Module boundaries` in `ARCHITECTURE.md`, and every new module is listed there.
- [ ] Existing helpers are reused, not rewritten.
- [ ] No helper or options struct exists only to satisfy a linter.
- [ ] No boolean parameter selects between two behaviors.

## Review: tests

- [ ] Refusals and edge cases are tested, not only the happy path.
- [ ] No test was removed, skipped or weakened without explicit approval.
- [ ] Every new test fails when the behavior it names is broken.
- [ ] A test of a failure checks the error or message.

## Review: errors and security

- [ ] No secret, token or credential appears in output, logs, error messages or committed files.
- [ ] Every new `//nolint` or `//nomutant` was approved and explains why the finding is wrong.
- [ ] No `any` or discarded error (`_ =`) added only to silence the compiler or a linter.
- [ ] Anything that can be nil is checked before use.

## Review: writing

- [ ] Every new or changed comment and doc line follows `## Writing (comments and docs)` in AGENTS.md.

## Review: validation

- [ ] Every required check under `## Validation` in AGENTS.md ran and passed.
