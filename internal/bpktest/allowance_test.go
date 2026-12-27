package bpktest

import "testing"

func TestAllowExposedExcusesThatPath(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.replaceExclude("/kanban/\n", "") }, allowExposed("kanban/a.md"))

	assertProblems(t, got)
}

func TestAllowExposedDoesNotExcuseAnotherPath(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.replaceExclude("/kanban/\n", "") }, allowExposed("src.txt"))

	assertProblems(t, got,
		"exposed: $ROOT/proj/kanban/a.md",
		"allowance: unused exposed $ROOT/proj/src.txt",
	)
}

func TestUnusedAllowExposedIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(noChange, allowExposed("kanban/a.md"))

	assertProblems(t, got, "allowance: unused exposed $ROOT/proj/kanban/a.md")
}

func TestAllowLostExcusesManifestDeletion(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.remove(manifestName) }, allowLost(manifestName))

	assertProblems(t, got)
}

func TestAllowLostExcusesFileDeletion(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.remove("src.txt") }, allowLost("src.txt"))

	assertProblems(t, got)
}

func TestAllowLostIsUnusedWhenBackpocketSavedTheFile(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() {
		f.write("kanban/a.md", "changed\n")
		f.saveToBackpocket("kanban/a.md")
	}, allowLost("kanban/a.md"))

	assertProblems(t, got, "allowance: unused lost $ROOT/proj/kanban/a.md")
}

func TestAllowChangedExcusesFailedCall(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, func() { f.write(manifestName, baseManifest+"# changed\n") }, allowChanged())

	assertProblems(t, got)
}

func TestUnusedAllowChangedIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, noChange, allowChanged())

	assertProblems(t, got, "allowance: unused changed")
}

func TestAllowHintExcusesMissingHint(t *testing.T) {
	f := newFixture(t)

	got := f.fail("fatal: from git\n", noChange, allowHint())

	assertProblems(t, got)
}

func TestUnusedAllowHintIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.fail(failureWithHint, noChange, allowHint())

	assertProblems(t, got, "allowance: unused hint")
}

func TestAllowManifestExcusesInvalidManifest(t *testing.T) {
	f := newFixture(t)
	f.write(manifestName, unterminatedManifest)

	got := f.succeed(noChange, allowManifest())

	assertProblems(t, got)
}

func TestUnusedAllowManifestIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(noChange, allowManifest())

	assertProblems(t, got, "allowance: unused manifest")
}

func TestAllowExposedAppliesThroughSymlinkedProject(t *testing.T) {
	f := newFixture(t)
	f.openThroughSymlink()

	got := f.succeed(func() { f.replaceExclude("/kanban/\n", "") }, allowExposed("kanban/a.md"))

	assertProblems(t, got)
}

func TestAllowLostAppliesThroughSymlinkedProject(t *testing.T) {
	f := newFixture(t)
	f.openThroughSymlink()

	got := f.succeed(func() { f.remove("src.txt") }, allowLost("src.txt"))

	assertProblems(t, got)
}
