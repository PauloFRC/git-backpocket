# Testing

How tests are run and written.

## Approach

- Prefer test-driven development: write the failing test first, then the code. Always for bug fixes and changes to existing behavior; a brand-new feature whose shape is still unclear may get its tests after the code.

## Running tests

```bash
make cover
RUN_EXTERNAL=1 go test ./...
make mutate
```

Go has no branch coverage: test both outcomes of a condition even when the floor passes.

## Integration tests

- Run real git against temporary repos, with a local bare repo as the remote. This is not an external service; GitHub is.
- Cover every FR and SR in `docs/product-specs/`, including clone conflicts, dual-tracking and worktrees (TR-3).
- CI runs them against git 2.30 and the latest release.

## Writing tests

- Unit tests never call real services. Tests that do are marked and skipped by default.
- Shared helpers go in `internal/testutil/`.
- Use `testing`, with `github.com/google/go-cmp` to compare structures. No assertion library.
- A test that calls a real service starts with `testutil.RequireExternal(t)`, the only allowed skip. Add it with the first such test:

  ```go
  func RequireExternal(t *testing.T) {
  	t.Helper()
  	if os.Getenv("RUN_EXTERNAL") != "1" {
  		t.Skip("set RUN_EXTERNAL=1 to run") //nolint:forbidigo // the one approved skip
  	}
  }
  ```

- Use `pgregory.net/rapid` for properties that hold for any input, and native fuzzing for parsers of untrusted input.
- Test time and goroutines inside `testing/synctest`, never with `time.Sleep`.
- For a mutant that survives, add the missing assertion or record why it is harmless.
