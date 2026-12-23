package bpktest

import "testing"

func TestUnchangedProjectHasNoProblems(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(noChange)

	assertProblems(t, got)
}

func TestPublicDirNamedLikePrivateOneIsNotExposed(t *testing.T) {
	f := newFixture(t)
	f.write("src/kanban/util.go", "package kanban\n")
	f.git("add", "src/kanban/util.go")
	f.git("commit", "--quiet", "-m", "public kanban package")

	got := f.succeed(noChange)

	assertProblems(t, got)
}

func TestPrivateFileMissingFromExcludeIsExposed(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.replaceExclude("/kanban/\n", "") })

	assertProblems(t, got, "exposed: $ROOT/proj/kanban/a.md")
}

func TestFileTrackedByBothReposIsExposed(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.git("add", "-f", "kanban/a.md") })

	assertProblems(t, got,
		"exposed: $ROOT/proj/kanban/a.md",
		"public: index entry changed: $ROOT/proj/kanban/a.md",
	)
}

func TestManifestMissingFromExcludeIsExposed(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.replaceExclude("/.backpocket.toml\n", "") })

	assertProblems(t, got, "exposed: $ROOT/proj/.backpocket.toml")
}

func TestPrivateFileReincludedByGitignoreIsExposed(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.write(".gitignore", "!kanban/\n") })

	assertProblems(t, got,
		"exposed: $ROOT/proj/kanban/a.md",
		"public: .gitignore added: $ROOT/proj/.gitignore",
	)
}

func TestPublicFileOfLinkedWorktreeIsNotExposedWhenPrivateInMain(t *testing.T) {
	f := newFixture(t)
	f.addLinkedWorktree()
	f.write(manifestName, "paths = [\"kanban/\", \"src.txt\"]\n")
	f.replaceExclude("# END backpocket", "/src.txt\n# END backpocket")
	f.git("rm", "--cached", "--quiet", "src.txt")
	f.backpocket("add", "src.txt")

	got := f.succeed(noChange)

	assertProblems(t, got)
}

func TestInvalidManifestIsReported(t *testing.T) {
	f := newFixture(t)
	f.write(manifestName, unterminatedManifest)

	got := f.succeed(noChange)

	assertProblems(t, got, "manifest: $ROOT/proj/.backpocket.toml: line 3: paths: unterminated array")
}

func TestBackpocketFileMissingFromManifestIsExposed(t *testing.T) {
	f := newFixture(t)
	f.write(manifestName, "paths = []\n")

	got := f.succeed(func() { f.replaceExclude("/kanban/\n", "") })

	assertProblems(t, got, "exposed: $ROOT/proj/kanban/a.md")
}
