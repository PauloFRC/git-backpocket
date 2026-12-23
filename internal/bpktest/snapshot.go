package bpktest

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const manifestName = ".backpocket.toml"

const (
	worktreesKey           = "repo/worktrees"
	publicRefsKey          = "public/refs"
	publicConfigKey        = "public/config"
	backpocketHeadKey      = "backpocket/HEAD"
	backpocketRefsKey      = "backpocket/refs"
	backpocketIndexKey     = "backpocket/index"
	backpocketConfigKey    = "backpocket/config"
	backpocketCommitsKey   = "backpocket/commits"
	backpocketReachableKey = "backpocket/reachable"
)

func publicHeadKey(worktree string) string { return "public/HEAD (" + worktree + ")" }

func publicIndexKey(worktree string) string { return "public/index (" + worktree + ")" }

type snapshot struct {
	env         []string
	projectDir  string
	commonDir   string
	roots       []string // main worktree first; projectDir when outside a repo
	files       map[string]fileState
	hooks       map[string]fileState
	commonNames map[string]bool
	meta        map[string]string
	exclude     []byte
	excludePath string
}

func (s *snapshot) inRepo() bool { return s.commonDir != "" }

func (s *snapshot) mainRoot() string { return s.roots[0] }

func (s *snapshot) backpocketDir() string { return filepath.Join(s.commonDir, "backpocket.git") }

func (s *snapshot) hasBackpocket() bool {
	_, ok := s.meta[backpocketRefsKey]
	return ok
}

func (s *snapshot) backpocketIndex() map[string]string {
	return parseIndexEntries(s.meta[backpocketIndexKey])
}

func (s *snapshot) isManifest(path string) bool {
	return filepath.Base(path) == manifestName && slices.Contains(s.roots, filepath.Dir(path))
}

func (s *snapshot) publicRepo(worktree string) gitRepo {
	return gitRepo{env: s.env, dir: worktree}
}

func (s *snapshot) backpocketRepo() gitRepo {
	return backpocketRepo(s.env, s.backpocketDir(), s.mainRoot())
}

func backpocketRepo(env []string, gitDir, worktree string) gitRepo {
	return gitRepo{env: env, dir: worktree, flags: []string{"--git-dir=" + gitDir, "--work-tree=" + worktree}}
}

func allRoots(before, after *snapshot) []string {
	return slices.Compact(slices.Sorted(slices.Values(slices.Concat(before.roots, after.roots))))
}

func takeSnapshot(projectDir string, env []string) (*snapshot, error) {
	projectDir = resolvePath(projectDir)
	commonDir, err := findCommonDir(gitRepo{env: env, dir: projectDir})
	if err != nil {
		return nil, err
	}
	if commonDir == "" {
		return snapshotPlainDir(projectDir, env)
	}
	return snapshotRepo(projectDir, commonDir, env)
}

func snapshotPlainDir(projectDir string, env []string) (*snapshot, error) {
	files, err := readTree(projectDir)
	if err != nil {
		return nil, err
	}
	return &snapshot{env: env, projectDir: projectDir, roots: []string{projectDir}, files: files}, nil
}

func snapshotRepo(projectDir, commonDir string, env []string) (*snapshot, error) {
	project := gitRepo{env: env, dir: projectDir}
	roots, err := listWorktrees(project)
	if err != nil {
		return nil, err
	}
	files, err := readTrees(roots)
	if err != nil {
		return nil, err
	}
	hooks, err := readOptionalTree(filepath.Join(commonDir, "hooks"))
	if err != nil {
		return nil, err
	}
	commonNames, err := gitDirNames(commonDir)
	if err != nil {
		return nil, err
	}
	excludePath, err := gitPath(project, "info/exclude")
	if err != nil {
		return nil, err
	}
	exclude, err := readOptionalFile(excludePath)
	if err != nil {
		return nil, err
	}
	snap := &snapshot{
		env:         env,
		projectDir:  projectDir,
		commonDir:   commonDir,
		roots:       roots,
		files:       files,
		hooks:       hooks,
		commonNames: commonNames,
		exclude:     exclude,
		excludePath: excludePath,
	}
	public, err := publicMeta(snap)
	if err != nil {
		return nil, err
	}
	backpocket, err := backpocketMeta(snap)
	if err != nil {
		return nil, err
	}
	maps.Copy(public, backpocket)
	snap.meta = public
	return snap, nil
}

func publicMeta(snap *snapshot) (map[string]string, error) {
	refs, err := listRefs(snap.publicRepo(snap.mainRoot()))
	if err != nil {
		return nil, err
	}
	config, err := readOptionalFile(filepath.Join(snap.commonDir, "config"))
	if err != nil {
		return nil, err
	}
	meta := map[string]string{
		worktreesKey:    strings.Join(snap.roots, "\x00"),
		publicRefsKey:   refs,
		publicConfigKey: string(config),
	}
	for _, worktree := range snap.roots {
		repo := snap.publicRepo(worktree)
		head, err := headState(repo)
		if err != nil {
			return nil, err
		}
		index, err := listIndex(repo)
		if err != nil {
			return nil, err
		}
		meta[publicHeadKey(worktree)] = head
		meta[publicIndexKey(worktree)] = index
	}
	return meta, nil
}

func backpocketMeta(snap *snapshot) (map[string]string, error) {
	info, err := os.Stat(snap.backpocketDir())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("stat backpocket: %w", err)
	}
	if !info.IsDir() {
		return nil, nil
	}
	repo := snap.backpocketRepo()
	head, err := headState(repo)
	if err != nil {
		return nil, err
	}
	refs, err := listRefs(repo)
	if err != nil {
		return nil, err
	}
	index, err := listIndex(repo)
	if err != nil {
		return nil, err
	}
	config, err := readOptionalFile(filepath.Join(snap.backpocketDir(), "config"))
	if err != nil {
		return nil, err
	}
	commits, err := repo.output("rev-list", "--all")
	if err != nil {
		return nil, err
	}
	reachable, err := reachableCommits(repo)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		backpocketHeadKey:      head,
		backpocketRefsKey:      refs,
		backpocketIndexKey:     index,
		backpocketConfigKey:    string(config),
		backpocketCommitsKey:   commits,
		backpocketReachableKey: reachable,
	}, nil
}

func reachableCommits(repo gitRepo) (string, error) {
	// "rev-list --reflog" would also count the old value of a deleted ref.
	reflog, err := repo.output("reflog", "show", "--all", "--format=%H")
	if err != nil {
		return "", err
	}
	return repo.outputFrom([]byte(reflog), "rev-list", "--all", "--stdin")
}

func listRefs(repo gitRepo) (string, error) {
	return repo.output("for-each-ref", "--format=%(refname) %(objectname)")
}

func listIndex(repo gitRepo) (string, error) {
	return repo.output("ls-files", "--stage", "-z")
}

func headState(repo gitRepo) (string, error) {
	commit, err := repo.optional("rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		return "", err
	}
	branch, err := repo.optional("symbolic-ref", "-q", "HEAD")
	if err != nil {
		return "", err
	}
	return commit + " " + branch, nil
}

func headCommit(state string) string {
	commit, _, _ := strings.Cut(state, " ")
	return commit
}

func findCommonDir(project gitRepo) (string, error) {
	out, err := project.output("rev-parse", "--git-common-dir")
	if err != nil {
		if strings.Contains(err.Error(), "not a git repository") {
			return "", nil
		}
		return "", err
	}
	return absFrom(project.dir, strings.TrimSpace(out)), nil
}

func listWorktrees(project gitRepo) ([]string, error) {
	out, err := project.output("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	var worktrees []string
	for line := range strings.Lines(out) {
		if path, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "worktree "); ok {
			worktrees = append(worktrees, absFrom(project.dir, path))
		}
	}
	if len(worktrees) == 0 {
		return nil, errors.New("git worktree list printed no worktree")
	}
	return worktrees, nil
}

func gitPath(repo gitRepo, name string) (string, error) {
	out, err := repo.output("rev-parse", "--git-path", name)
	if err != nil {
		return "", err
	}
	return absFrom(repo.dir, strings.TrimSpace(out)), nil
}

type fileKindName string

const (
	fileKind    fileKindName = "file"
	dirKind     fileKindName = "dir"
	symlinkKind fileKindName = "symlink"
	otherKind   fileKindName = "other"
)

type fileState struct {
	kind    fileKindName
	mode    fs.FileMode
	content []byte
	link    string
}

func (a fileState) equal(b fileState) bool {
	return a.kind == b.kind && a.mode == b.mode && a.link == b.link && bytes.Equal(a.content, b.content)
}

func readTrees(roots []string) (map[string]fileState, error) {
	files := make(map[string]fileState)
	for _, root := range roots {
		tree, err := readTree(root)
		if err != nil {
			return nil, err
		}
		maps.Copy(files, tree)
	}
	return files, nil
}

func readOptionalTree(dir string) (map[string]fileState, error) {
	files, err := readTree(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return files, err
}

func readTree(dir string) (map[string]fileState, error) {
	files := make(map[string]fileState)
	err := walkDir(dir, func(root *os.Root, rel string, entry fs.DirEntry) error {
		if entry.Name() == ".git" {
			return skipEntry(entry)
		}
		state, err := readState(root, rel)
		if err != nil {
			return err
		}
		files[filepath.Join(dir, rel)] = state
		return nil
	})
	return files, err
}

func readState(root *os.Root, rel string) (fileState, error) {
	info, err := root.Lstat(rel)
	if err != nil {
		return fileState{}, err
	}
	state := fileState{kind: otherKind, mode: info.Mode()}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		state.kind = symlinkKind
		state.link, err = root.Readlink(rel)
	case info.IsDir():
		state.kind = dirKind
	case info.Mode().IsRegular():
		state.kind = fileKind
		state.content, err = root.ReadFile(rel)
	}
	return state, err
}

func gitDirNames(commonDir string) (map[string]bool, error) {
	volatileNames := []string{
		"objects",
		"logs",
		"backpocket.git/objects",
		"backpocket.git/logs",
		"backpocket.git/FETCH_HEAD",
		"backpocket.git/ORIG_HEAD",
		"backpocket.git/COMMIT_EDITMSG",
	}
	names := make(map[string]bool)
	err := walkDir(commonDir, func(_ *os.Root, rel string, entry fs.DirEntry) error {
		if slices.Contains(volatileNames, filepath.ToSlash(rel)) {
			return skipEntry(entry)
		}
		if !entry.IsDir() || isTopLevelGitDir(rel) {
			names[filepath.Join(commonDir, rel)] = true
		}
		return nil
	})
	return names, err
}

func isTopLevelGitDir(rel string) bool {
	parent := filepath.Dir(rel)
	return parent == "." || parent == "backpocket.git"
}

func skipEntry(entry fs.DirEntry) error {
	if entry.IsDir() {
		return fs.SkipDir
	}
	return nil
}

func walkDir(dir string, visit func(root *os.Root, rel string, entry fs.DirEntry) error) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return fs.WalkDir(root.FS(), ".", func(rel string, entry fs.DirEntry, err error) error {
		if err != nil || rel == "." {
			return err
		}
		return visit(root, filepath.FromSlash(rel), entry)
	})
}

func readOptionalFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}
