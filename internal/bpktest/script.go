// Package bpktest runs git-backpocket test scripts and checks each call for exposed or lost files.
package bpktest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rogpeppe/go-internal/testscript"
)

// Params needs git-backpocket registered as a command in testscript.Main.
func Params(dir string) testscript.Params {
	return testscript.Params{
		Dir:   dir,
		Setup: setupScript,
		Cmds: map[string]func(*testscript.TestScript, bool, []string){
			"bpk":   cmdBPK,
			"allow": cmdAllow,
		},
	}
}

// FailGH keeps test scripts away from the developer's gh.
func FailGH() {
	fmt.Fprintln(os.Stderr, "test harness: gh is not available in tests")
	os.Exit(127)
}

type scriptKey struct{}

type scriptState struct {
	env     []string
	pending []allowance
}

func setupScript(e *testscript.Env) error {
	env, err := isolatedEnv(e.WorkDir, e.Getenv("PATH"))
	if err != nil {
		return err
	}
	for _, entry := range env {
		key, value, _ := strings.Cut(entry, "=")
		e.Setenv(key, value)
	}
	e.Setenv("GORACE", "atexit_sleep_ms=10")
	state := &scriptState{env: env}
	e.Values[scriptKey{}] = state
	e.Defer(func() {
		if len(state.pending) > 0 {
			e.T().Fatal(problemsError(nil, state.pending))
		}
	})
	return nil
}

func isolatedEnv(workDir, pathEnv string) ([]string, error) {
	home := filepath.Join(workDir, "home")
	xdg := filepath.Join(workDir, "xdg")
	remotes := filepath.Join(workDir, "remotes")
	for _, dir := range []string{home, xdg, remotes} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(testGitConfig(remotes)), 0o600); err != nil {
		return nil, fmt.Errorf("write .gitconfig: %w", err)
	}
	return []string{
		"PATH=" + pathEnv,
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + xdg,
		"REMOTES=" + remotes,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ALLOW_PROTOCOL=file",
		"GIT_CEILING_DIRECTORIES=" + resolvePath(filepath.Dir(workDir)),
	}, nil
}

// testGitConfig redirects both pushes and pulls from GitHub to remotes.
func testGitConfig(remotes string) string {
	return fmt.Sprintf(`[user]
	name = Test User
	email = test@example.com
[init]
	defaultBranch = main
[commit]
	gpgsign = false
[tag]
	gpgsign = false
[url "file://%s/"]
	insteadOf = https://github.com/
	insteadOf = git@github.com:
	insteadOf = ssh://git@github.com/
`, filepath.ToSlash(remotes))
}
