# Security

## Secrets

- Never commit `.env` files or any credential.
- [betterleaks](https://github.com/betterleaks/betterleaks) (version 2) scans staged, unstaged and untracked files in `make validate`; ignored files are skipped. CI scans the whole history.
- Never pass `--validate` or `--analyze` to it: they send the secrets found to their providers.
- Mark a deliberate fake with `betterleaks:allow` on its line. Revoke a real secret that was committed; deleting it is not enough.
- bpk stores and reads no credentials: `git` and `gh` handle authentication.

## Trust boundaries

- Command-line paths: `add` refuses the project root, `.git`, and anything outside the work tree (FR-2.5).
- Manifest and global config: may be edited by hand, and a pull can change the manifest. Parse and validate on every read.
- Remote URLs: parsed by the private URL rule in `docs/product-specs/init.md`.
- Environment: see SR-1.

### SR-1: environment isolation

Inherited git variables can redirect bpk's writes into the public repo. They are set when bpk runs from a hook (`GIT_INDEX_FILE`) or as `git --git-dir=... backpocket` (`GIT_DIR`).

- Every git call removes `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_COMMON_DIR`, `GIT_OBJECT_DIRECTORY`, `GIT_ALTERNATE_OBJECT_DIRECTORIES`, `GIT_NAMESPACE` and `GIT_CONFIG`. Flags alone are not enough: `GIT_INDEX_FILE` and `GIT_OBJECT_DIRECTORY` override `--git-dir`, and `GIT_CONFIG` changes the file that `git config` reads and writes.
- Every other variable is kept, so authentication and `git -c ... backpocket` keep working: `GIT_SSH`, `GIT_SSH_COMMAND`, `GIT_ASKPASS`, `GIT_CONFIG_PARAMETERS`, `GIT_CONFIG_COUNT`, `GIT_CONFIG_KEY_<n>`, `GIT_CONFIG_VALUE_<n>`.
- Calls against the backpocket always pass `--git-dir` and `--work-tree`, never relying on discovery from inside the bare repo. This also works with `safe.bareRepository=explicit`.

## Data handling

- Private files are stored in the work tree, the backpocket and its remote, unencrypted. They must never enter the public repo.
- `bpk init` creates the remote as private. With `--remote`, its visibility is up to the user, but it can never be a remote of the public repo (SR-6).
- A file that was public stays in public history after `bpk add`; bpk only warns (FR-2.3).
- Never print credentials embedded in a remote URL.

## Dependencies

- `make vuln` reports known vulnerabilities the code can reach. It needs the network: run it in CI and after changing dependencies.
