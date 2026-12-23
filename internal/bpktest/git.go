package bpktest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type gitRepo struct {
	env   []string
	dir   string
	flags []string
}

func (r gitRepo) output(args ...string) (string, error) {
	return r.outputFrom(nil, args...)
}

func (r gitRepo) outputFrom(input []byte, args ...string) (string, error) {
	cmd := exec.CommandContext(context.Background(), "git")
	cmd.Args = slices.Concat(cmd.Args, r.flags, args)
	cmd.Dir = r.dir
	cmd.Env = cleanGitEnv(r.env)
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// optional treats exit code 1 as "not found".
func (r gitRepo) optional(args ...string) (string, error) {
	out, err := r.output(args...)
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 {
		return "", nil
	}
	return strings.TrimSpace(out), err
}

func (r gitRepo) list(args ...string) ([]string, error) {
	out, err := r.output(args...)
	if err != nil || out == "" {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(out, "\x00"), "\x00"), nil
}

func cleanGitEnv(env []string) []string {
	blocked := []string{
		"GIT_DIR",
		"GIT_WORK_TREE",
		"GIT_INDEX_FILE",
		"GIT_COMMON_DIR",
		"GIT_OBJECT_DIRECTORY",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES",
		"GIT_NAMESPACE",
		"GIT_OPTIONAL_LOCKS",
	}
	kept := slices.DeleteFunc(slices.Clone(env), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains(blocked, strings.ToUpper(key))
	})
	return append(kept, "GIT_OPTIONAL_LOCKS=0")
}

func absFrom(base, path string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	return resolvePath(path)
}

// resolvePath also accepts paths that do not exist.
func resolvePath(path string) string {
	path = filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return filepath.Join(resolvePath(parent), filepath.Base(path))
}
