package bpktest

import "testing"

func TestDirLeftByFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.mkdir(".git/backpocket.git.tmp") })

	assertProblems(t, got, "changed: $ROOT/proj/.git/backpocket.git.tmp (added)")
}

func TestFileChangedByFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.write(manifestName, baseManifest+"# changed\n") })

	assertProblems(t, got, "changed: file $ROOT/proj/.backpocket.toml (changed)")
}

func TestRefCreatedByFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.git("update-ref", "refs/heads/side", "HEAD") })

	assertProblems(t, got,
		"public: refs changed: $ROOT/proj/.git/refs",
		"changed: public/refs",
		"changed: $ROOT/proj/.git/refs/heads/side (added)",
	)
}

func TestIndexChangedByFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.git("rm", "--cached", "--quiet", "src.txt") })

	assertProblems(t, got,
		"public: index entry changed: $ROOT/proj/src.txt",
		"changed: public/index ($ROOT/proj)",
	)
}

func TestConfigChangedByFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.git("config", "--local", "test.flag", "true") })

	assertProblems(t, got,
		"public: config changed: $ROOT/proj/.git/config",
		"changed: public/config",
	)
}

func TestExcludeChangedByFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.replaceExclude("# END backpocket", "# changed inside\n# END backpocket") })

	assertProblems(t, got, "changed: $ROOT/proj/.git/info/exclude")
}

func TestFetchHeadLeftByFailedCallIsNotReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.write(".git/backpocket.git/FETCH_HEAD", "deadbeef\n") })

	assertProblems(t, got)
}

func TestFailureWithQuotedCommandHasHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("git-backpocket: failed; run \"bpk status\"\n", noChange)

	assertProblems(t, got)
}

func TestFailureWithoutCommandLacksHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("fatal: boom\n", noChange)

	assertProblems(t, got, "hint: stderr does not name a command to run next")
}

func TestFailureWithUnquotedCommandLacksHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("fatal: failed; run bpk status\n", noChange)

	assertProblems(t, got, "hint: stderr does not name a command to run next")
}

func TestNotARepositoryErrorLacksHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("fatal: not a git repository (or any of the parent directories): .git\n", noChange)

	assertProblems(t, got, "hint: stderr does not name a command to run next")
}

func TestFailedCommandReportLacksHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("run \"git push\": exit status 1\n", noChange)

	assertProblems(t, got, "hint: stderr does not name a command to run next")
}

func TestGitAdviceLacksHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("hint: \"git config advice.addIgnoredFile false\"\n", noChange)

	assertProblems(t, got, "hint: stderr does not name a command to run next")
}

func TestMessagePrefixLacksHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("git-backpocket: failed\n", noChange)

	assertProblems(t, got, "hint: stderr does not name a command to run next")
}

func TestRaceInFailedCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail("WARNING: DATA RACE\nrun \"bpk status\"\n", noChange)

	assertProblems(t, got, "race: stderr contains WARNING: DATA RACE")
}

func TestRaceInSuccessfulCallIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeedWith("WARNING: DATA RACE\n", noChange)

	assertProblems(t, got, "race: stderr contains WARNING: DATA RACE")
}

func TestUnchangedPlainDirHasNoProblems(t *testing.T) {
	f := newPlainFixture(t)
	f.write("notes.txt", "hello\n")

	got := f.succeed(noChange)

	assertProblems(t, got)
}

func TestFileChangedOutsideRepoByFailedCallIsReported(t *testing.T) {
	f := newPlainFixture(t)
	f.write("notes.txt", "hello\n")

	got := f.fail(failureWithHint, func() { f.write("notes.txt", "changed\n") })

	assertProblems(t, got,
		"lost: $ROOT/proj/notes.txt",
		"changed: file $ROOT/proj/notes.txt (changed)",
	)
}
