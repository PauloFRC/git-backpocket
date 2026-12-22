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
- [worktrees.md](worktrees.md): linked worktrees (WT).

## Rules for every command

- **SR-1** Inherited git variables never redirect a write to the wrong repo. Details in `docs/SECURITY.md`.
- **SR-2** No command overwrites or deletes a work-tree file without an explicit flag.
- **SR-3** A path is tracked by at most one of the two repos. `add`, `status` and `doctor` enforce this.
- **TR-4** Every error says what to run next.
- bpk installs no git hooks and puts no backpocket configuration in the public repo.

## Out of scope for the product

- Encryption and secret management: use git-crypt or sops.
- Sharing private files with a team. It works, but is not a design target.
- Rewriting public history.
- A GUI.

## Versions

What to build now. A requirement not listed here is not scheduled: do not implement it. A version is accepted when integration tests show the acceptance criteria of its requirements passing (see `docs/TESTING.md`).

### v0.1

Hide private files from the public repo and version them in a private remote named `<repo>-private`.

| Command | Requirements |
|---|---|
| `init` | [FR-1](init.md) |
| `add`, `rm` | [FR-2, FR-3](private-paths.md) |
| `status`, `commit`, `sync`, passthrough | [FR-4, FR-5, FR-6, FR-11](daily-use.md) |
| All | Rules for every command, above; refuse to run in a [linked worktree](worktrees.md) |

Differences from the specs in this version:

- The `-private` suffix is fixed: there is no global config, so `private_name` is not read.
- The manifest holds only `paths`. `init` does not generate `.ignore` or `.rgignore`.
- When the managed block is out of sync, `status` suggests `bpk commit`, because `doctor` does not exist yet.
- Worktrees and branches don't have different behavior yet.
