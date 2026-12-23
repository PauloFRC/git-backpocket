package bpktest

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

func lostProblems(before, after *snapshot) ([]problem, error) {
	files, err := lostFiles(before, after)
	if err != nil {
		return nil, err
	}
	return slices.Concat(files, lostExcludeText(before, after), lostHistory(before, after)), nil
}

func lostFiles(before, after *snapshot) ([]problem, error) {
	var problems []problem
	for _, change := range diffFiles(before.files, after.files) {
		old := before.files[change.path]
		if change.kind == added || old.kind == dirKind {
			continue
		}
		if before.isManifest(change.path) {
			if change.kind == removed {
				problems = append(problems, lostProblem(change.path, " (manifest removed)"))
			}
			continue
		}
		saved, err := savedByBackpocket(before, after, change.path)
		if err != nil {
			return nil, err
		}
		if !saved {
			problems = append(problems, lostProblem(change.path, ""))
		}
	}
	return problems, nil
}

func lostProblem(path, detail string) problem {
	return problem{text: "lost: " + path + detail, excusedBy: allowLost(path)}
}

func lostExcludeText(before, after *snapshot) []problem {
	if !before.inRepo() || sameUserText(outsideManagedBlock(before.exclude), outsideManagedBlock(after.exclude)) {
		return nil
	}
	return []problem{lostProblem(before.excludePath, " (text outside managed block changed)")}
}

func lostHistory(before, after *snapshot) []problem {
	if !before.hasBackpocket() {
		return nil
	}
	if !after.hasBackpocket() {
		return []problem{{text: "lost: backpocket removed: " + before.backpocketDir()}}
	}
	reachable := strings.Fields(after.meta[backpocketReachableKey])
	var problems []problem
	for commit := range strings.FieldsSeq(before.meta[backpocketCommitsKey]) {
		if !slices.Contains(reachable, commit) {
			problems = append(problems, problem{
				text: fmt.Sprintf("lost: backpocket commit %s no longer reachable in %s", commit, before.backpocketDir()),
			})
		}
	}
	return problems
}

func savedByBackpocket(before, after *snapshot, path string) (bool, error) {
	if !after.hasBackpocket() || !committedToBackpocket(before, after) {
		return false, nil
	}
	rel, ok := relativeTo(after.mainRoot(), path)
	if !ok || !trackedByBackpocket(before, after, rel) {
		return false, nil
	}
	repo := after.backpocketRepo()
	blob, ok, err := blobOf(repo, rel, before.files[path])
	if err != nil || !ok {
		return false, err
	}
	history, err := repo.output("--literal-pathspecs", "log", "--all", "--reflog", "--full-history", "-m",
		"--format=", "--raw", "--no-renames", "--no-abbrev", "-z", "--", rel)
	if err != nil {
		return false, err
	}
	return historyHas(history, rel, blob), nil
}

func committedToBackpocket(before, after *snapshot) bool {
	return headCommit(before.meta[backpocketHeadKey]) != headCommit(after.meta[backpocketHeadKey])
}

func trackedByBackpocket(before, after *snapshot, rel string) bool {
	_, trackedBefore := before.backpocketIndex()[rel]
	_, trackedAfter := after.backpocketIndex()[rel]
	return trackedBefore || trackedAfter
}

type gitBlob struct {
	mode string
	hash string
}

func blobOf(repo gitRepo, rel string, state fileState) (blob gitBlob, ok bool, err error) {
	switch state.kind {
	case fileKind:
		hash, err := repo.outputFrom(state.content, "hash-object", "--stdin", "--path="+rel)
		return gitBlob{mode: gitFileMode(state), hash: strings.TrimSpace(hash)}, true, err
	case symlinkKind:
		hash, err := repo.outputFrom([]byte(state.link), "hash-object", "--stdin")
		return gitBlob{mode: "120000", hash: strings.TrimSpace(hash)}, true, err
	case dirKind, otherKind:
	}
	return gitBlob{}, false, nil
}

func gitFileMode(state fileState) string {
	if state.mode.Perm()&0o111 != 0 {
		return "100755"
	}
	return "100644"
}

// historyHas reads records of the form ":oldmode newmode oldhash newhash status\0path\0".
func historyHas(history, rel string, blob gitBlob) bool {
	tokens := strings.Split(history, "\x00")
	for i, token := range tokens[:len(tokens)-1] {
		record, isRecord := strings.CutPrefix(token, ":")
		fields := strings.Fields(record)
		if !isRecord || len(fields) < 5 || tokens[i+1] != rel {
			continue
		}
		oldBlob := gitBlob{mode: fields[0], hash: fields[2]}
		newBlob := gitBlob{mode: fields[1], hash: fields[3]}
		if blob == oldBlob || blob == newBlob {
			return true
		}
	}
	return false
}

func outsideManagedBlock(data []byte) []byte {
	lines := bytes.SplitAfter(data, []byte{'\n'})
	begin := indexLine(lines, "# BEGIN backpocket")
	if begin < 0 {
		return data
	}
	length := indexLine(lines[begin:], "# END backpocket")
	if length < 0 {
		return data
	}
	return bytes.Join(slices.Delete(lines, begin, begin+length+1), nil)
}

func indexLine(lines [][]byte, want string) int {
	return slices.IndexFunc(lines, func(line []byte) bool {
		return strings.TrimRight(string(line), "\r\n") == want
	})
}

// sameUserText lets bpk finish the user's last line with a newline.
func sameUserText(before, after []byte) bool {
	if bytes.Equal(before, after) {
		return true
	}
	unfinished := len(before) > 0 && !bytes.HasSuffix(before, []byte{'\n'})
	return unfinished && bytes.Equal(slices.Concat(before, []byte{'\n'}), after)
}

func relativeTo(root, path string) (string, bool) {
	rel, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}
