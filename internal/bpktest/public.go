package bpktest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func publicProblems(call callResult) ([]problem, error) {
	before, after := call.before, call.after
	if !before.inRepo() && !after.inRepo() {
		return nil, nil
	}
	if before.inRepo() != after.inRepo() {
		return []problem{{text: "public: repository state changed: " + after.projectDir}}, nil
	}
	files, err := publicFileChanges(before, after)
	if err != nil {
		return nil, err
	}
	texts := slices.Concat(publicStateChanges(before, after), hookChanges(before, after), files)
	if !call.failed {
		texts = append(texts, gitDirChanges(before, after)...)
	}
	problems := make([]problem, len(texts))
	for i, text := range texts {
		problems[i] = problem{text: "public: " + text}
	}
	return problems, nil
}

func publicStateChanges(before, after *snapshot) []string {
	var texts []string
	if before.meta[publicRefsKey] != after.meta[publicRefsKey] {
		texts = append(texts, "refs changed: "+filepath.Join(before.commonDir, "refs"))
	}
	if before.meta[publicConfigKey] != after.meta[publicConfigKey] {
		texts = append(texts, "config changed: "+filepath.Join(before.commonDir, "config"))
	}
	if before.meta[worktreesKey] != after.meta[worktreesKey] {
		texts = append(texts, "worktrees changed")
	}
	for _, worktree := range allRoots(before, after) {
		if before.meta[publicHeadKey(worktree)] != after.meta[publicHeadKey(worktree)] {
			texts = append(texts, "HEAD changed: "+worktree)
		}
	}
	return texts
}

func hookChanges(before, after *snapshot) []string {
	var texts []string
	for _, change := range diffFiles(before.hooks, after.hooks) {
		texts = append(texts, fmt.Sprintf("hook %s: %s", change.kind, change.path))
	}
	return texts
}

func gitDirChanges(before, after *snapshot) []string {
	var texts []string
	for _, change := range diffNames(before.commonNames, after.commonNames) {
		if !expectedGitDirChange(before, after, change) {
			texts = append(texts, fmt.Sprintf("git dir %s: %s", change.kind, change.path))
		}
	}
	return texts
}

func expectedGitDirChange(before, after *snapshot, change fileChange) bool {
	if _, inBackpocket := relativeTo(before.backpocketDir(), change.path); inBackpocket {
		return true
	}
	infoDir := filepath.Join(before.commonDir, "info")
	exclude := filepath.Join(infoDir, "exclude")
	excludeCreated := !before.commonNames[exclude] && after.commonNames[exclude]
	return change.kind == added && excludeCreated && (change.path == exclude || change.path == infoDir)
}

func publicFileChanges(before, after *snapshot) ([]string, error) {
	ignoreFiles := gitignoreChanges(before, after)
	entries := indexChanges(before, after)
	if len(ignoreFiles) == 0 && len(entries) == 0 {
		return nil, nil
	}
	private, err := privateInEither(before, after)
	if err != nil {
		return nil, err
	}
	var texts []string
	for _, change := range ignoreFiles {
		if !private[change.path] {
			texts = append(texts, fmt.Sprintf(".gitignore %s: %s", change.kind, change.path))
		}
	}
	for _, change := range entries {
		if change.kind != removed || !private[change.path] {
			texts = append(texts, "index entry changed: "+change.path)
		}
	}
	return texts, nil
}

func gitignoreChanges(before, after *snapshot) []fileChange {
	return slices.DeleteFunc(diffFiles(before.files, after.files), func(change fileChange) bool {
		return filepath.Base(change.path) != ".gitignore"
	})
}

func indexChanges(before, after *snapshot) []fileChange {
	var changes []fileChange
	for _, worktree := range allRoots(before, after) {
		key := publicIndexKey(worktree)
		oldEntries := parseIndexEntries(before.meta[key])
		newEntries := parseIndexEntries(after.meta[key])
		for _, change := range diffMaps(oldEntries, newEntries, func(a, b string) bool { return a == b }) {
			path := filepath.Join(worktree, filepath.FromSlash(change.path))
			changes = append(changes, fileChange{path: path, kind: change.kind})
		}
	}
	return changes
}

func privateInEither(before, after *snapshot) (map[string]bool, error) {
	private := make(map[string]bool)
	for _, snap := range []*snapshot{before, after} {
		for _, worktree := range snap.roots {
			paths, err := privatePaths(snap, worktree, snapshotPatterns(snap, worktree))
			if err != nil {
				return nil, err
			}
			for rel := range paths {
				private[filepath.Join(worktree, filepath.FromSlash(rel))] = true
			}
		}
	}
	return private, nil
}

func snapshotPatterns(snap *snapshot, worktree string) []string {
	patterns, err := parseManifestPaths(snap.files[filepath.Join(worktree, manifestName)].content)
	if err != nil {
		return nil // exposedProblems reports the invalid manifest
	}
	return patterns
}

func parseIndexEntries(index string) map[string]string {
	entries := make(map[string]string)
	for entry := range strings.SplitSeq(index, "\x00") {
		if state, path, ok := strings.Cut(entry, "\t"); ok {
			entries[path] += state + "\n"
		}
	}
	return entries
}
