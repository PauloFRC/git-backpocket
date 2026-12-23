# Testing

How tests are run and written.

## Principles

- Unit tests never call real services. Tests that do are skipped by default.
- When a test is hard to write because of how the code is structured, flag it as a candidate for a more testable design.
- Readability comes first in tests.
- One behavior per test, named for that behavior and its expected outcome. In an end-to-end script, each commented section covers one behavior.
- No logic in a test body: no loops, conditionals or computed expected values. Property tests are the exception.

## Where test code lives

- Tests: beside the code they test, in `_test.go` files.
- Helpers used by one package: a `_test.go` file in that package.
- Fixture files: `testdata/` beside the tests.
- Mocks and fakes: in the test that uses them.
- Helpers shared by several packages: an `internal/` package named for what it provides, such as `gittest`. No general `testutil` package.
- End-to-end harness: `internal/bpktest/`. Its scripts live in `cmd/git-backpocket/testdata/script/`.

## Regression tests

- After a change is implemented with TDD, re-read its tests against the final code and add tests for the ways it could realistically break later.
- Do not add a test that only restates an existing one.
- Confirm each regression test fails when the behavior it guards is broken: break the code temporarily.

## Running tests

| When | Command | Runs |
| --- | --- | --- |
| After every iteration | `make validate` | Static checks; unit, integration and end-to-end tests with the race detector and coverage floor; Markdown lint; secret scan |
| Before a milestone | `make validate-slow` | `make fuzz`, `make test-external`, `make mutate` |

- A deterministic local test belongs in `make validate`, end-to-end scripts included. Only fuzzing, mutation and tests that call real services go in `make validate-slow`.
- `make fuzz` runs each fuzz test for `FUZZTIME` (default `1m`). When it fails, keep the input it writes to `testdata/fuzz/`: `make validate` then replays it.
- `make mutate` does not fail when mutants survive. Read its report.

Go has no branch coverage: test both outcomes of a condition even when the floor passes.

## Integration tests

- Run real git against temporary repos, with a local bare repo as the remote. This is not an external service; GitHub is.
- Cover every FR and SR in `docs/product-specs/`, including clone conflicts, dual-tracking and worktrees (TR-3).
- CI runs them against git 2.30 and the latest release.

## End-to-end scripts

Scripts live in `cmd/git-backpocket/testdata/script/*.txtar` and run `git-backpocket` as a separate process. Run one script and keep its work directory:

```bash
go test ./cmd/git-backpocket -run TestScript/<name> -v -testwork
```

Commands:

- `bpk <args>` / `! bpk <args>`: run `git-backpocket` in the script's current directory and apply the checks.
- `allow exposed <path>...`: allow the next call to expose that private path.
- `allow lost <path>...`: allow the next call to change or remove that work-tree file, including `.backpocket.toml`.
- `allow changed`: allow the next failed call to change the snapshot.
- `allow hint`: allow the next failed call to omit the suggested next command.
- `allow manifest`: allow the next call to have an unreadable manifest.

Relative paths in `allow exposed` and `allow lost` resolve from the script's current directory when `allow` runs.

Checks after a call:

- `exposed`: no private path is visible to the public repo.
- `lost`: no work-tree file, backpocket commit or backpocket is lost.
  - Work-tree files are unchanged.
  - The manifest may change but not disappear.
  - Text outside the managed block in `.git/info/exclude` is unchanged.
  - Every backpocket commit reachable from refs before the call is still reachable from refs or reflogs.
  - A backpocket that existed before the call still exists.
- `public`: the public repo is unchanged.
  - This covers HEAD, refs, config, hooks and non-private index entries.
  - A `.gitignore` that was added, changed or removed is reported, unless it is private.
  - After a successful call, the file names in the public `.git` are unchanged too. `backpocket.git` and a new `info/exclude` are ignored.
- `race`: stderr has no data race warning.
- `changed`: only on failure; the snapshot and full git common-dir names are unchanged.
- `hint`: only on failure; stderr has `run "<command>"` where the command starts with `bpk`, `git-backpocket`, `git` or `gh` followed by an argument, with no colon right after the closing quote.
- `manifest`: the manifest is readable, unless `allow manifest` is set.

The `lost` check excuses a changed or missing file only when all of these hold:

- The file is in the main worktree.
- The backpocket tracked it before or after the call.
- The backpocket HEAD commit changed during the call.
- The file's old executable mode and blob hash appear at that path in backpocket history, including reflogs.

There is no allowance for a race or for lost backpocket history. An allowance applies only to the next `bpk` call; an unused or leftover allowance fails the script.

Errors that need action suggest the next command as `run "<command>"`, for example `run "git-backpocket --help"`. The `git-backpocket:` message prefix does not count.

GitHub URLs (`https://github.com/`, `git@github.com:` and `ssh://git@github.com/`) rewrite with `insteadOf` to local bare repos under `$WORK/remotes/`. Each script writes its own `.gitconfig` inside its temporary directory; the developer's global git config is never written. The default `gh` on PATH fails.

To run the suite on another git version, put its `git` first on PATH:

```bash
PATH=/path/to/git/bin:$PATH make validate-go
```

## Writing tests

- Follow the Arrange-Act-Assert (AAA) pattern: arrange the inputs, act once on the code under test, then assert on the result, with a blank line between the three parts.
- Use `testing`, with `github.com/google/go-cmp` to compare structures. No assertion library.
- A test that calls a real service starts with `externaltest.Require(t)`, the only allowed skip. Add it in `internal/externaltest/` with the first such test:

  ```go
  func Require(t *testing.T) {
  	t.Helper()
  	if os.Getenv("RUN_EXTERNAL") != "1" {
  		t.Skip("set RUN_EXTERNAL=1 to run") //nolint:forbidigo // the one approved skip
  	}
  }
  ```

- Use `pgregory.net/rapid` for properties that hold for any input, and native fuzzing for parsers of untrusted input.
- Test time and goroutines inside `testing/synctest`, never with `time.Sleep`.
- For a mutant that survives, add the missing assertion or record why it is harmless.
