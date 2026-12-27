package bpktest

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func exposedProblems(snap *snapshot) ([]problem, error) {
	if !snap.inRepo() {
		return nil, nil
	}
	var problems []problem
	for _, worktree := range snap.roots {
		patterns, err := readManifest(worktree)
		if err != nil {
			problems = append(problems, problem{text: fmt.Sprintf("manifest: %v", err), excusedBy: allowManifest()})
		}
		private, err := privatePaths(snap, worktree, patterns)
		if err != nil {
			return nil, err
		}
		visible, err := visiblePaths(snap.publicRepo(worktree))
		if err != nil {
			return nil, err
		}
		for _, rel := range sortedKeys(private) {
			if visible[rel] {
				path := filepath.Join(worktree, filepath.FromSlash(rel))
				problems = append(problems, problem{text: "exposed: " + path, excusedBy: allowExposed(path)})
			}
		}
	}
	return problems, nil
}

func readManifest(worktree string) ([]string, error) {
	path := filepath.Join(worktree, manifestName)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	patterns, err := parseManifestPaths(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return patterns, nil
}

func privatePaths(snap *snapshot, worktree string, patterns []string) (map[string]bool, error) {
	private := map[string]bool{manifestName: true}
	if worktree == snap.mainRoot() {
		for path := range snap.backpocketIndex() {
			private[path] = true
		}
	}
	matched, err := matchingPaths(snap.publicRepo(worktree), patterns)
	if err != nil {
		return nil, err
	}
	for _, path := range matched {
		private[path] = true
	}
	return private, nil
}

func matchingPaths(repo gitRepo, patterns []string) ([]string, error) {
	if len(patterns) == 0 {
		return nil, nil
	}
	args := []string{"ls-files", "-z", "-c", "-o", "-i"}
	for _, pattern := range patterns {
		args = append(args, "--exclude="+pattern)
	}
	return repo.list(args...)
}

func visiblePaths(repo gitRepo) (map[string]bool, error) {
	paths, err := repo.list("ls-files", "-z", "-c", "-o", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	visible := make(map[string]bool, len(paths))
	for _, path := range paths {
		visible[path] = true
	}
	return visible, nil
}
