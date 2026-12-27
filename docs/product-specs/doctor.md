# doctor

`bpk doctor [--fix]`

## Problem

Manual edits, interrupted commands or plain git use can leave the two repos and the generated files inconsistent.

## Users

Anyone whose setup misbehaves, or who edited the manifest by hand.

## Behavior

- **FR-9.1** Check each item in the table.
- **FR-9.2** `--fix` repairs the items marked "yes" and reports the others.

| Check | `--fix` repairs it |
|---|---|
| The managed exclude block matches the manifest | yes |
| The [agent-visibility](agent-visibility.md) file matches the manifest and settings | yes |
| The backpocket has the git settings that `init` and `setup` write | yes |
| The backpocket exists | no |
| The manifest is valid | no |
| No path is dual-tracked | no |
| No rule re-includes a private path (FR-4.3) | no |
| The remote is reachable and is not a public remote (SR-6) | no |
| No `sync` is stopped by a conflict | no |
| The git version is supported | no |

- **FR-9.3** A backpocket with no remote is valid: say `local only`, without reporting a problem.

## Acceptance criteria

- Each broken state above is reported with the command that fixes it.
- Without `--fix`, nothing changes.
- After a manual manifest edit, `doctor --fix` re-syncs the exclude file and a second `doctor` reports no problem.
- `doctor` reports no problem after `bpk init --local`.

## Out of scope

- Repairs that could lose data: report them instead.
