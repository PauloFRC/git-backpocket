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

## Property tests

- Consider property tests for every complex or sensitive flow, such as hiding private paths, syncing, or anything that could lose user files.
- Look hard for a good invariant before deciding there is none. Ask what must hold for any input, any starting state and any order of operations. For example: no private path is ever visible to the public repo, a round trip restores the original, or running twice equals running once.
- Take the property from the spec, not from the code, and name the requirement in the test.
- Never compute the expected value with production code or a copy of its logic. Check a round trip, an invariant, or the result of an independent tool.
- Confirm the property fails when the rule it guards is broken: break the code temporarily.

## Running tests

| When | Command |
| --- | --- |
| For quick feedback while editing | `make test` |
| After every iteration | `make validate` |
| Before review | `make validate-task` |
| On demand, slow | `make validate-deep` |

- Tests that call real services run only with `RUN_EXTERNAL=1`, which `make validate-deep` sets.
- When `make fuzz` fails, keep the input it writes to `testdata/fuzz/`: `make validate` then replays it.

## Integration tests

- Run real git against temporary repos, with a local bare repo as the remote. This is not an external service; GitHub is.
- Cover every FR and SR in `docs/product-specs/`, including clone conflicts, dual-tracking and the linked-worktree refusal (TR-3).
- CI runs them against git 2.30 and the latest release.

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

- Use `pgregory.net/rapid` for property tests, named `TestProperty<Rule>`, and native fuzzing for parsers of untrusted input.
- Test time and goroutines inside `testing/synctest`, never with `time.Sleep`.
- An approved mutant exception is written `//nomutant:<type> <reason>`, on the line it applies to. `//nomutant:all` is rejected.

## End-to-end scripts

Each `cmd/git-backpocket/testdata/script/*.txtar` file is one test, run by [testscript](https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript). Commands and assertions come first, then the files to create before they run:

```txtar
# An unknown command fails and is named in the error.
cd proj
exec git init --quiet
! bpk frobnicate
stderr 'unknown command "frobnicate"'

-- proj/public.txt --
public
```

- Call the CLI with `bpk`, not `exec git-backpocket`.
- GitHub URLs resolve to local bare repos in `$WORK/remotes/`.

Run one script and keep its work directory:

```bash
go test ./cmd/git-backpocket -run TestScript/<name> -v -testwork
```

To test another git version, put it first on PATH: `PATH=/path/to/git/bin:$PATH make validate-go`.

### The oracle

`internal/bpktest/` is a test oracle. It snapshots the project before and after each call, and fails the script on any of these problems:

| Problem | Meaning | Excused by |
| --- | --- | --- |
| `exposed` | The public repo can see a private path | `allow exposed <path>...` |
| `lost` | A work-tree file changed or disappeared, unless the call made a backpocket commit and history holds the old version | `allow lost <path>...` |
| `lost` | The manifest disappeared, or user text in `.git/info/exclude` changed | `allow lost <path>...` |
| `lost` | A backpocket or one of its commits disappeared | never |
| `public` | The public repo changed, other than removing a private path from its index | never |
| `race` | The race detector reported a data race | never |
| `manifest` | The manifest cannot be read | `allow manifest` |
| `changed` | A failed call changed something | `allow changed` |
| `hint` | A failed call did not suggest a next command as `run "<command>"` | `allow hint` |

`allow` expects a problem from the next `bpk` call only. An allowance that excuses nothing fails the script:

```txtar
allow lost notes.md
bpk <args>
```

Never import production code into `internal/bpktest/`: a bug shared with the oracle goes unnoticed.

