# doctor

`bpk doctor [--fix]`

## Problem

Manual edits, interrupted commands or plain git use can leave the two repos and the generated files inconsistent.

## Users

Anyone whose setup misbehaves, or who edited the manifest by hand.

## Behavior

- **FR-9.1** Check:
  - the backpocket exists, and its remote;
  - the manifest is valid;
  - the managed exclude block matches the manifest;
  - no path is dual-tracked;
  - the [agent-visibility](agent-visibility.md) file;
  - the minimum git version.
- **FR-9.2** `--fix` repairs whatever is safe to repair automatically, including re-syncing the exclude file after a manual manifest edit.

## Acceptance criteria

- Each broken state above is reported with the command that fixes it.
- Without `--fix`, nothing changes.
- After a manual manifest edit, `doctor --fix` re-syncs the exclude file and a second `doctor` reports no problem.

## Out of scope

- Repairs that could lose data: report them instead.
