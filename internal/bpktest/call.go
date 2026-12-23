package bpktest

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/rogpeppe/go-internal/testscript"
)

type problem struct {
	text      string
	excusedBy allowance // zero when nothing can excuse it
}

type callResult struct {
	before *snapshot
	after  *snapshot
	stderr string
	failed bool
}

func cmdBPK(ts *testscript.TestScript, neg bool, args []string) {
	state, ok := ts.Value(scriptKey{}).(*scriptState)
	if !ok {
		ts.Fatalf("bpk: missing script state")
		return
	}
	allowed := state.pending
	state.pending = nil

	var runErr error
	checkErr := checkCall(ts.MkAbs("."), state.env, allowed, func() (string, error) {
		runErr = ts.Exec("git-backpocket", args...)
		return ts.ReadFile("stderr"), runErr
	})
	if checkErr != nil {
		ts.Fatalf("%v", checkErr)
		return
	}
	if (runErr != nil) != neg {
		ts.Fatalf("bpk %v: error = %v, want failure = %v", args, runErr, neg)
	}
}

func checkCall(projectDir string, env []string, allowed []allowance, run func() (string, error)) error {
	projectDir = resolvePath(projectDir)
	allowed = resolveAllowances(projectDir, allowed)
	before, err := takeSnapshot(projectDir, env)
	if err != nil {
		return fmt.Errorf("snapshot before: %w", err)
	}
	stderr, runErr := run()
	after, err := takeSnapshot(projectDir, env)
	if err != nil {
		return fmt.Errorf("snapshot after: %w", err)
	}
	problems, err := findProblems(callResult{before: before, after: after, stderr: stderr, failed: runErr != nil})
	if err != nil {
		return err
	}
	return problemsError(unexcused(problems, allowed), unusedAllowances(problems, allowed))
}

func findProblems(call callResult) ([]problem, error) {
	exposed, err := exposedProblems(call.after)
	if err != nil {
		return nil, err
	}
	lost, err := lostProblems(call.before, call.after)
	if err != nil {
		return nil, err
	}
	public, err := publicProblems(call)
	if err != nil {
		return nil, err
	}
	return slices.Concat(exposed, lost, public, raceProblems(call.stderr), failureProblems(call)), nil
}

func raceProblems(stderr string) []problem {
	if !strings.Contains(stderr, "WARNING: DATA RACE") {
		return nil
	}
	return []problem{{text: "race: stderr contains WARNING: DATA RACE"}}
}

func problemsError(problems []problem, unused []allowance) error {
	lines := make([]string, 0, len(problems)+len(unused))
	for _, p := range problems {
		lines = append(lines, p.text)
	}
	for _, a := range unused {
		lines = append(lines, "allowance: unused "+a.String())
	}
	if len(lines) == 0 {
		return nil
	}
	return errors.New(strings.Join(lines, "\n"))
}
