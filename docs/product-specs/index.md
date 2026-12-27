# Product specs

What the product must do. One file per feature or workflow, with these sections: Problem, Users, Behavior, Acceptance criteria, Out of scope.

Requirement IDs (`FR-1.2`, `SR-1`) are stable: cite them in tests and tasks, and never reuse one.

## Specs

- [init.md](init.md): create a backpocket and its private remote; the private URL rule (FR-1).
- [clone-setup.md](clone-setup.md): get both repos on a new machine (FR-7, FR-8).
- [private-paths.md](private-paths.md): `add` and `rm` (FR-2, FR-3).
- [daily-use.md](daily-use.md): `status`, `commit`, `sync` and git passthrough (FR-4, FR-5, FR-6, FR-11).
- [config.md](config.md): the manifest, global config and `bpk config` (FR-10).
- [doctor.md](doctor.md): check and repair the setup (FR-9).
- [agent-visibility.md](agent-visibility.md): keep private files searchable by coding agents (AV).

## Rules for every command

- **SR-1** Inherited git variables never redirect a write to the wrong repo. Details in `docs/SECURITY.md`.
- **SR-2** No command overwrites or deletes a work-tree file without an explicit flag. The one exception is `sync`, which applies changes and deletions from other clones, and only to files whose current content is already saved in the backpocket.
- **SR-3** A path is tracked by at most one of the two repos. `add` removes it from the public index, `setup`, `commit` and `sync` refuse to continue, and `status` and `doctor` report it.
- **SR-4** Private files live only in the main worktree. In a linked worktree (`--git-dir` and `--git-common-dir` differ once both are absolute), every command that uses the current project fails, changes nothing and prints the main worktree's path. If the public repo is bare, there is no main worktree: say that bpk needs a normal clone.
- **SR-5** Private files are the same on every public branch: the backpocket uses one branch, and switching the public branch never switches it.
  - Known limit: if a public branch still tracks a private file, switching to it makes git overwrite the file, and switching back deletes it. bpk cannot prevent this. `add` and `status` warn about it.
- **SR-6** bpk never uses a remote of the public repo as the backpocket's remote. `init`, `setup`, `sync` and `bpk push` refuse, and `doctor` reports it. Compare URLs without credentials, a trailing `/` or `.git`; the ssh and https forms of the same host and path are equal.
- **SR-7** Hide first. The managed exclude block lists the manifest, its `paths`, the generated agent-visibility file and `*.backpocket-bak*`. A path enters the block before bpk writes or stages its files.
- **TR-4** Every error says what to run next.
- **TR-5** If the backpocket or the manifest is missing, or the manifest cannot be read, a command that needs it fails, changes nothing and leaves the managed block as it is. `status` and `doctor` report the problem.
- bpk installs no git hooks and puts no backpocket configuration in the public repo.

## Out of scope for the product

- Encryption and secret management: use git-crypt or sops.
- Sharing private files with a team. It works, but is not a design target.
- Rewriting public history.
- Different private files per public branch or worktree, and sharing them with linked worktrees.
- A GUI.

## Versions

What to build now. A requirement not listed here is not scheduled: do not implement it. A version is accepted when integration tests show the acceptance criteria of its requirements passing (see `docs/TESTING.md`).

### v0.1

Hide private files from the public repo and version them in a private remote named `<repo>-private`.

| Command | Requirements |
|---|---|
| `init` | [FR-1](init.md) |
| `setup` | [FR-8](clone-setup.md) |
| `add`, `rm` | [FR-2, FR-3](private-paths.md) |
| `status`, `commit`, `sync`, passthrough | [FR-4, FR-5, FR-6, FR-11](daily-use.md) |
| All | Rules for every command, above |

Differences from the specs in this version:

- The `-private` suffix is fixed: there is no global config, so `private_name` is not read.
- The manifest holds only `paths`, and its header does not mention `bpk config` or `bpk doctor`. No command generates `.ignore` or `.rgignore`.
- `clone`, `config` and `doctor` fail as unknown commands (FR-11.2).
- When the managed block is out of sync, `status` suggests `bpk commit`, because `doctor` does not exist yet.
