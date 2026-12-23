package bpktest

import "testing"

func TestGitCannotFindRepoEnclosingWorkDir(t *testing.T) {
	f := newPlainFixture(t)
	f.git("init", "--quiet", "..")
	repo := gitRepo{env: newIsolatedEnv(t, f.project), dir: f.project}

	_, err := repo.output("rev-parse", "--git-common-dir")

	assertErrorContains(t, err, "not a git repository")
}

func TestGitCannotFindRepoEnclosingSymlinkedWorkDir(t *testing.T) {
	f := newPlainFixture(t)
	f.git("init", "--quiet", "..")
	f.symlink(f.root, "../link")
	workDir := f.path("../link/proj")
	repo := gitRepo{env: newIsolatedEnv(t, workDir), dir: workDir}

	_, err := repo.output("rev-parse", "--git-common-dir")

	assertErrorContains(t, err, "not a git repository")
}

func TestGitFindsRepoAtWorkDirFromSubdirectory(t *testing.T) {
	f := newPlainFixture(t)
	f.git("init", "--quiet")
	f.mkdir("sub")
	repo := gitRepo{env: newIsolatedEnv(t, f.project), dir: f.path("sub")}

	_, err := repo.output("rev-parse", "--git-common-dir")

	f.must(err)
}
