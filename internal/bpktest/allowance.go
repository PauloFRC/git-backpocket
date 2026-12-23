package bpktest

import (
	"slices"

	"github.com/rogpeppe/go-internal/testscript"
)

// allowance excuses one kind of problem.
type allowance struct {
	kind string
	path string // empty for kinds that take no path
}

var (
	allowChanged  = allowance{kind: "changed"}
	allowHint     = allowance{kind: "hint"}
	allowManifest = allowance{kind: "manifest"}
)

func allowExposed(path string) allowance { return allowance{kind: "exposed", path: path} }

func allowLost(path string) allowance { return allowance{kind: "lost", path: path} }

func (a allowance) String() string {
	if a.path == "" {
		return a.kind
	}
	return a.kind + " " + a.path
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
	kind, paths := args[0], args[1:]
	switch kind {
	case "exposed", "lost":
		if len(paths) == 0 {
			ts.Fatalf("usage: allow %s <path>...", kind)
			return
		}
		for _, path := range paths {
			state.pending = append(state.pending, allowance{kind: kind, path: ts.MkAbs(path)})
		}
	case "changed", "hint", "manifest":
		if len(paths) != 0 {
			ts.Fatalf("allow %s takes no arguments", kind)
			return
		}
		state.pending = append(state.pending, allowance{kind: kind})
	default:
		ts.Fatalf("allow: unknown allowance %q", kind)
	}
}
