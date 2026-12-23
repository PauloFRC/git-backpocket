package bpktest

import "testing"

func TestAddedGitignoreIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.write(".gitignore", "*.log\n") })

	assertProblems(t, got, "public: .gitignore added: $ROOT/proj/.gitignore")
}

func TestChangedGitignoreIsReported(t *testing.T) {
	f := newFixture(t)
	f.write(".gitignore", "*.log\n")

	got := f.succeed(func() { f.write(".gitignore", "*.tmp\n") }, allowLost(".gitignore"))

	assertProblems(t, got, "public: .gitignore changed: $ROOT/proj/.gitignore")
}

func TestRemovedGitignoreIsReported(t *testing.T) {
	f := newFixture(t)
	f.write(".gitignore", "*.log\n")

	got := f.succeed(func() { f.remove(".gitignore") }, allowLost(".gitignore"))

	assertProblems(t, got, "public: .gitignore removed: $ROOT/proj/.gitignore")
}

func TestChangedPrivateGitignoreIsNotReported(t *testing.T) {
	f := newFixture(t)
	f.write(manifestName, "paths = [\"kanban/\", \".gitignore\"]\n")
	f.replaceExclude("# END backpocket", "/.gitignore\n# END backpocket")
	f.write(".gitignore", "*.log\n")

	got := f.succeed(func() { f.write(".gitignore", "*.tmp\n") }, allowLost(".gitignore"))

	assertProblems(t, got)
}

func TestNewFileInGitDirIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.write(".git/FETCH_HEAD", "x\n") })

	assertProblems(t, got, "public: git dir added: $ROOT/proj/.git/FETCH_HEAD")
}

func TestCreatedExcludeFileIsNotReported(t *testing.T) {
	f := newFixture(t)
	f.removeAll(".git/info")

	got := f.succeed(func() {
		f.write(".git/info/exclude", "# BEGIN backpocket\n/kanban/\n/.backpocket.toml\n# END backpocket\n")
	})

	assertProblems(t, got)
}

func TestAddedHookIsReported(t *testing.T) {
	f := newFixture(t)
	f.mkdir(".git/hooks")

	got := f.succeed(func() { f.write(".git/hooks/pre-commit", "#!/bin/sh\n") })

	assertProblems(t, got,
		"public: hook added: $ROOT/proj/.git/hooks/pre-commit",
		"public: git dir added: $ROOT/proj/.git/hooks/pre-commit",
	)
}

func TestPublicCommitIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.git("commit", "--allow-empty", "--quiet", "-m", "public") })

	assertProblems(t, got,
		"public: refs changed: $ROOT/proj/.git/refs",
		"public: HEAD changed: $ROOT/proj",
	)
}

func TestPublicConfigChangeIsReported(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.git("config", "--local", "test.flag", "true") })

	assertProblems(t, got, "public: config changed: $ROOT/proj/.git/config")
}

func TestUnstagedPublicFileIsReported(t *testing.T) {
	f := newFixture(t)
	f.write("src.txt", "staged\n")
	f.git("add", "src.txt")

	got := f.succeed(func() { f.git("restore", "--staged", "src.txt") })

	assertProblems(t, got, "public: index entry changed: $ROOT/proj/src.txt")
}

func TestBackpocketFileRemovedFromPublicIndexIsNotReported(t *testing.T) {
	f := newFixture(t)
	f.git("add", "-f", "kanban/a.md")

	got := f.succeed(func() { f.git("rm", "--cached", "--quiet", "kanban/a.md") })

	assertProblems(t, got)
}

func TestManifestMatchRemovedFromPublicIndexIsNotReported(t *testing.T) {
	f := newFixture(t)
	f.write("kanban/b.md", "other\n")
	f.git("add", "-f", "kanban/b.md")

	got := f.succeed(func() { f.git("rm", "--cached", "--quiet", "kanban/b.md") })

	assertProblems(t, got)
}
