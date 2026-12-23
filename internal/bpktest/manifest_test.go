package bpktest

import (
	"slices"
	"testing"
)

func assertPaths(t *testing.T, got []string, err error, want ...string) {
	t.Helper()
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("paths = %q, want %q", got, want)
	}
}

func TestManifestReadsMultilinePathsWithComments(t *testing.T) {
	manifest := []byte(`# comment
paths = [
  "kanban/", # private board
  "docs/tasks/",
]
agent_visible = true
`)

	paths, err := parseManifestPaths(manifest)

	assertPaths(t, paths, err, "kanban/", "docs/tasks/")
}

func TestManifestReadsPathsOnOneLine(t *testing.T) {
	manifest := []byte("paths = [\"one\", \"two\"]")

	paths, err := parseManifestPaths(manifest)

	assertPaths(t, paths, err, "one", "two")
}

func TestManifestReadsEmptyPaths(t *testing.T) {
	manifest := []byte("paths = []\n")

	paths, err := parseManifestPaths(manifest)

	assertPaths(t, paths, err)
}

func TestManifestReadsEscapedQuoteAndBackslash(t *testing.T) {
	manifest := []byte("paths = [\"a\\\"b\\\\c\"]\n")

	paths, err := parseManifestPaths(manifest)

	assertPaths(t, paths, err, `a"b\c`)
}

func TestManifestRejectsUnterminatedArray(t *testing.T) {
	manifest := []byte("paths = [\n  \"kanban/\"\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "line 3: paths: unterminated array")
}

func TestManifestRejectsNonStringElement(t *testing.T) {
	manifest := []byte("paths = [123]\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "line 1: paths: expected double-quoted string")
}

func TestManifestRejectsNewlineInString(t *testing.T) {
	manifest := []byte("paths = [\"kanban/]\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "control character in string")
}

func TestManifestRejectsUnterminatedString(t *testing.T) {
	manifest := []byte("paths = [\"kanban/]")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "unterminated string")
}

func TestManifestRejectsDuplicatePaths(t *testing.T) {
	manifest := []byte("paths = []\npaths = []\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "line 2: paths: duplicate paths key")
}

func TestManifestRejectsMissingValue(t *testing.T) {
	manifest := []byte("agent_visible =\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "line 1: agent_visible: missing value")
}

func TestManifestRejectsUnknownEscape(t *testing.T) {
	manifest := []byte("paths = [\"\\q\"]\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "invalid escape")
}

func TestManifestRejectsNewlineEscape(t *testing.T) {
	manifest := []byte("paths = [\"a\\nb\"]\n")

	_, err := parseManifestPaths(manifest)

	assertErrorContains(t, err, "invalid escape")
}
