package bpktest

import (
	"maps"
	"slices"
)

type changeKind string

const (
	added   changeKind = "added"
	removed changeKind = "removed"
	changed changeKind = "changed"
)

type fileChange struct {
	path string
	kind changeKind
}

func diffMaps[V any](before, after map[string]V, equal func(a, b V) bool) []fileChange {
	var changes []fileChange
	for _, key := range unionKeys(before, after) {
		oldValue, hadOld := before[key]
		newValue, hasNew := after[key]
		switch {
		case !hasNew:
			changes = append(changes, fileChange{path: key, kind: removed})
		case !hadOld:
			changes = append(changes, fileChange{path: key, kind: added})
		case !equal(oldValue, newValue):
			changes = append(changes, fileChange{path: key, kind: changed})
		}
	}
	return changes
}

func diffFiles(before, after map[string]fileState) []fileChange {
	return diffMaps(before, after, fileState.equal)
}

func diffNames(before, after map[string]bool) []fileChange {
	return diffMaps(before, after, func(a, b bool) bool { return a == b })
}

func unionKeys[V any](a, b map[string]V) []string {
	return slices.Compact(slices.Sorted(func(yield func(string) bool) {
		for _, m := range []map[string]V{a, b} {
			for key := range m {
				if !yield(key) {
					return
				}
			}
		}
	}))
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}
