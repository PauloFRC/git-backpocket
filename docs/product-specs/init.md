# init

`bpk init [--remote <url> | --local]`

## Problem

Private files (kanban, task notes, agent instructions) belong next to the code but must never reach the public repo. Versioning them needs a second repo that is tedious and risky to wire up by hand.

## Users

A developer adding private files to an existing public project.

## Behavior

- **FR-1.1** Refuse outside the work tree of a git repo, or if a backpocket or `.backpocket.toml` already exists. Exception: a backpocket with no commits is left over from an interrupted `init`, so start over and keep an existing manifest.
- **FR-1.2** With no flags, create a private remote derived from the public `origin` by the private URL rule below.
  - Check that `origin` supports auto-creation: its host is one that `gh` is logged in to.
  - With no `origin`, warn, explain how to add a remote later, and initialize locally.
  - Run three separate steps, so a failure points at one of them:
    1. `gh repo create <host>/<owner>/<name> --private`, without `--source`, `--push` or `--clone`, so `gh` touches no local repo.
    2. Add the derived URL as the backpocket's `origin`. Never take it from `gh` output: without a TTY `gh` prints only the web URL, and it picks ssh or https from its own `git_protocol`.
    3. Push the initial commit and set the upstream.
- **FR-1.3** `--remote <url>` uses an existing remote: add it as the backpocket's `origin`, push the initial commit and set the upstream. Refuse a remote that already has commits, and suggest `bpk setup <url>`. `--local` uses no remote. The two flags cannot be combined.
- **FR-1.4** Locally, in this order:
  - create the bare backpocket with `status.showUntrackedFiles=no`;
  - write the managed exclude block (SR-7);
  - generate a commented `.backpocket.toml` that shows every project option, and the [agent-visibility](agent-visibility.md) file if enabled;
  - make an initial commit.
- **FR-1.5** If any step fails, undo every local change (backpocket, manifest, managed blocks) and say what to run next. After a remote failure, suggest `--remote <url>` or `--local`. If the private repo was already created, keep it, name it and suggest `bpk init --remote <private URL>`. Leave credentials out of the printed URL.

### Private URL rule

Used by `init` and `clone`. Read the public URL from the value stored in `remote.origin.url`; do not use `git remote get-url`, which applies the user's `insteadOf` rules and can expose a token stored in one of them. Accept any URL form git accepts (`https://`, `ssh://`, `user@host:path`, `file://`, local path). Ignore a trailing `/`. In `user@host:path`, the path starts after the `:`. Replace the last path segment with `private_name` from the global config (default `{repo}-private`, where `{repo}` is the public name without `.git`). Keep everything else, and keep a `.git` suffix only if the public URL had one.

| Public URL | Private URL |
|---|---|
| `https://github.com/me/proj.git` | `https://github.com/me/proj-private.git` |
| `git@github.com:me/proj` | `git@github.com:me/proj-private` |
| `https://github.com/me/proj/` | `https://github.com/me/proj-private` |
| `git@example.com:proj.git` | `git@example.com:proj-private.git` |
| `ssh://git@git.example.com:2222/team/sub/proj.git` | `ssh://git@git.example.com:2222/team/sub/proj-private.git` |
| `/srv/git/proj.git` | `/srv/git/proj-private.git` |

## Acceptance criteria

- After `init`, public `git status` shows no file created by bpk.
- Every row of the URL table holds.
- After a failure at any step, the project is as it was before `init`, and a created private repo still exists.
- An interrupted `init` succeeds when it is run again.
- `init --remote` with a URL the public repo uses fails, pushes nothing and changes nothing.
- `init --remote` with a remote that has commits fails and suggests `bpk setup`.
- `init --local`, and `init` with no `origin`, give a working backpocket with no remote.
- `init` fails and changes nothing if the project already has a backpocket with commits.
- No message shows a credential from the public URL.

## Out of scope

- Creating remotes on hosts other than GitHub: use `--remote`.
