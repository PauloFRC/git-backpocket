package bpktest

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	baseManifest = `# Managed by bpk.
# Private path patterns.

paths = [
  "/kanban/",
]
`
	unterminatedManifest = "paths = [\n  \"kanban/\"\n"

	baseExclude = `# before block
# BEGIN backpocket
/kanban/
/.backpocket.toml
# END backpocket
# after block
`
	failureWithHint = "fatal: failed; run \"bpk status\"\n"
)

// fixture is a public project with src.txt committed and kanban/a.md committed to its backpocket.
type fixture struct {
	t       *testing.T
	root    string
	env     []string
	project string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := newPlainFixture(t)
	f.git("init", "--quiet")
	f.write("src.txt", "public\n")
	f.write("kanban/a.md", "private\n")
	f.write(manifestName, baseManifest)
	f.write(".git/info/exclude", baseExclude)
	f.git("add", "src.txt")
	f.git("commit", "--quiet", "-m", "initial")
	f.git("init", "--bare", "--quiet", ".git/backpocket.git")
	f.saveToBackpocket(manifestName, "kanban/a.md")
	return f
}

func newPlainFixture(t *testing.T) *fixture {
	t.Helper()
	root := resolvePath(t.TempDir())
	f := &fixture{t: t, root: root, env: newIsolatedEnv(t, root), project: filepath.Join(root, "proj")}
	f.mkdir(".")
	return f
}

func newIsolatedEnv(t *testing.T, workDir string) []string {
	t.Helper()
	env, err := isolatedEnv(workDir, os.Getenv("PATH"))
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) path(rel string) string {
	return filepath.Join(f.project, filepath.FromSlash(rel))
}

func (f *fixture) mkdir(rel string) {
	f.t.Helper()
	f.must(os.MkdirAll(f.path(rel), 0o750))
}

func (f *fixture) write(rel, content string) {
	f.t.Helper()
	f.mkdir(filepath.Dir(rel))
	f.must(os.WriteFile(f.path(rel), []byte(content), 0o600))
}

func (f *fixture) remove(rel string) {
	f.t.Helper()
	f.must(os.Remove(f.path(rel)))
}

func (f *fixture) removeAll(rel string) {
	f.t.Helper()
	f.must(os.RemoveAll(f.path(rel)))
}

func (f *fixture) chmod(rel string, mode os.FileMode) {
	f.t.Helper()
	f.must(os.Chmod(f.path(rel), mode))
}

func (f *fixture) symlink(target, rel string) {
	f.t.Helper()
	f.must(os.Symlink(target, f.path(rel)))
}

func (f *fixture) replaceExclude(old, replacement string) {
	f.t.Helper()
	if !strings.Contains(baseExclude, old) {
		f.t.Fatalf("base exclude does not contain %q", old)
	}
	f.write(".git/info/exclude", strings.Replace(baseExclude, old, replacement, 1))
}

func (f *fixture) git(args ...string) {
	f.t.Helper()
	_, err := gitRepo{env: f.env, dir: f.project}.output(args...)
	f.must(err)
}

func (f *fixture) backpocket(args ...string) string {
	f.t.Helper()
	out, err := backpocketRepo(f.env, f.path(".git/backpocket.git"), f.project).output(args...)
	f.must(err)
	return strings.TrimSpace(out)
}

func (f *fixture) saveToBackpocket(paths ...string) {
	f.t.Helper()
	f.backpocket(slices.Concat([]string{"add"}, paths)...)
	f.commitBackpocket()
}

func (f *fixture) commitBackpocket() {
	f.t.Helper()
	f.backpocket("commit", "--quiet", "-m", "save")
}

func (f *fixture) addLinkedWorktree() {
	f.t.Helper()
	f.git("worktree", "add", "--quiet", "-b", "side", "../linked")
}

func (f *fixture) openThroughSymlink() {
	f.t.Helper()
	f.symlink(f.project, "../link")
	f.project = filepath.Join(f.root, "link")
}

func (f *fixture) succeed(change func(), allowed ...allowance) []string {
	f.t.Helper()
	return f.succeedWith("", change, allowed...)
}

func (f *fixture) succeedWith(stderr string, change func(), allowed ...allowance) []string {
	f.t.Helper()
	return f.problems(allowed, func() (string, error) {
		change()
		return stderr, nil
	})
}

func (f *fixture) fail(stderr string, change func(), allowed ...allowance) []string {
	f.t.Helper()
	return f.problems(allowed, func() (string, error) {
		change()
		return stderr, errors.New("command failed")
	})
}

// problems replaces the temporary root with $ROOT.
func (f *fixture) problems(allowed []allowance, run func() (string, error)) []string {
	f.t.Helper()
	err := checkCall(f.project, f.env, allowed, run)
	if err == nil {
		return nil
	}
	return strings.Split(strings.ReplaceAll(err.Error(), f.root, "$ROOT"), "\n")
}

func noChange() {}

func assertProblems(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func assertErrorContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want it to contain %q", err, want)
	}
}
