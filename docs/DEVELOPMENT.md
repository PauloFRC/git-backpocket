# Development

How code is written and changed.

## Principles

- Parse at the boundary. External data is validated into typed structures where it enters.
- Work in small, incremental changes that keep validation working throughout.
- Never swallow errors silently. Return them with context, and tell the user what to run next (TR-4).

## Code readability

- Code is read more often than it is written. Optimize for the reader.
- Top-level functions read as domain steps. Keep one level of abstraction per function.
- Split a function when the sub-problem deserves its own name.
- Name things with the terms in the `ARCHITECTURE.md` Glossary. Add a term there before introducing a new one.

## Functional style

- Prefer pure functions with no side effects.
- Prefer immutable patterns.
- Keep side effects isolated. Here they are calls to `git` and `gh`, file writes and terminal output.
- The outer layer takes its effectful dependencies as parameters, so tests can pass fakes.
- A function either returns data or changes state, never both.
- A function that applies a side effect says so (`saveReport`, not `handleReport`).

## Test-driven development

- Write the failing test first, then the code that makes it pass.
- ALWAYS follow for bug fixes and changes to existing behavior. A brand-new feature whose shape is still unclear may get its tests after the code.
- `docs/TESTING.md` covers how to run and write the tests.
- Once the implementation is finished, add regression tests and property tests where `docs/TESTING.md` calls for them.

## Existing solutions

- Before writing code for a generic problem, search for libraries and tools that already solve it.
- Recommend candidates with their trade-offs. Do not add a dependency without approval.
