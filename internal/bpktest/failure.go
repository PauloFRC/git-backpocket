package bpktest

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var nextCommandRE = regexp.MustCompile(`\brun[ \t]+"(?:git-backpocket|bpk|git|gh)[ \t]+[^ \t"\r\n][^"\r\n]*"`)

func failureProblems(call callResult) []problem {
	if !call.failed {
		return nil
	}
	var problems []problem
	for _, change := range snapshotChanges(call.before, call.after) {
		problems = append(problems, problem{text: "changed: " + change, excusedBy: allowChanged()})
	}
	if !hasNextCommand(call.stderr) {
		problems = append(problems, problem{text: "hint: stderr does not name a command to run next", excusedBy: allowHint()})
	}
	return problems
}

func hasNextCommand(stderr string) bool {
	return slices.ContainsFunc(nextCommandRE.FindAllStringIndex(stderr, -1), func(match []int) bool {
		reportsFailedCommand := strings.HasPrefix(stderr[match[1]:], ":")
		return !reportsFailedCommand
	})
}

func snapshotChanges(before, after *snapshot) []string {
	var changes []string
	if before.inRepo() != after.inRepo() {
		changes = append(changes, fmt.Sprintf("repository state (%s)", after.projectDir))
	}
	for _, change := range diffFiles(before.files, after.files) {
		changes = append(changes, fmt.Sprintf("file %s (%s)", change.path, change.kind))
	}
	for _, change := range diffMaps(before.meta, after.meta, func(a, b string) bool { return a == b }) {
		changes = append(changes, change.path)
	}
	for _, change := range diffNames(before.commonNames, after.commonNames) {
		changes = append(changes, fmt.Sprintf("%s (%s)", change.path, change.kind))
	}
	if !bytes.Equal(before.exclude, after.exclude) {
		changes = append(changes, before.excludePath)
	}
	return changes
}
