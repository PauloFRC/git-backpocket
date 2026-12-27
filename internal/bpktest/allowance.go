package bpktest

import (
	"slices"

	"github.com/rogpeppe/go-internal/testscript"
)

type allowanceKind string

const (
	exposedKind  allowanceKind = "exposed"
	lostKind     allowanceKind = "lost"
	changedKind  allowanceKind = "changed"
	hintKind     allowanceKind = "hint"
	manifestKind allowanceKind = "manifest"
)

// allowance excuses one kind of problem.
type allowance struct {
	kind allowanceKind
	path string // empty for kinds that take no path
}

func allowExposed(path string) allowance { return allowance{kind: exposedKind, path: path} }

func allowLost(path string) allowance { return allowance{kind: lostKind, path: path} }

func allowChanged() allowance { return allowance{kind: changedKind} }

func allowHint() allowance { return allowance{kind: hintKind} }

func allowManifest() allowance { return allowance{kind: manifestKind} }

func (a allowance) String() string {
	if a.path == "" {
		return string(a.kind)
	}
	return string(a.kind) + " " + a.path
}

func resolveAllowances(base string, allowed []allowance) []allowance {
	resolved := slices.Clone(allowed)
	for i, a := range resolved {
		if a.path != "" {
			resolved[i].path = absFrom(base, a.path)
		}
	}
	return resolved
}

func unexcused(problems []problem, allowed []allowance) []problem {
	return slices.DeleteFunc(slices.Clone(problems), func(p problem) bool {
		return slices.Contains(allowed, p.excusedBy)
	})
}

func unusedAllowances(problems []problem, allowed []allowance) []allowance {
	return slices.DeleteFunc(slices.Clone(allowed), func(a allowance) bool {
		return slices.ContainsFunc(problems, func(p problem) bool { return p.excusedBy == a })
	})
}

func cmdAllow(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) == 0 {
		ts.Fatalf("usage: allow <exposed|lost|changed|hint|manifest> [path...]")
		return
	}
	state, ok := ts.Value(scriptKey{}).(*scriptState)
	if !ok {
		ts.Fatalf("allow: missing script state")
		return
	}
	kind, paths := allowanceKind(args[0]), args[1:]
	switch kind {
	case exposedKind, lostKind:
		if len(paths) == 0 {
			ts.Fatalf("usage: allow %s <path>...", kind)
			return
		}
		for _, path := range paths {
			state.pending = append(state.pending, allowance{kind: kind, path: ts.MkAbs(path)})
		}
	case changedKind, hintKind, manifestKind:
		if len(paths) != 0 {
			ts.Fatalf("allow %s takes no arguments", kind)
			return
		}
		state.pending = append(state.pending, allowance{kind: kind})
	default:
		ts.Fatalf("allow: unknown allowance %q", kind)
	}
}
