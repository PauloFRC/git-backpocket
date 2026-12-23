package bpktest

import "testing"

func TestDeletedManifestIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.remove(manifestName) })

	assertProblems(t, got, "lost: $ROOT/proj/.backpocket.toml (manifest removed)")
}

func TestChangedManifestIsNotLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.write(manifestName, baseManifest+"# changed\n") })

	assertProblems(t, got)
}

func TestDeletedPublicFileIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.remove("src.txt") })

	assertProblems(t, got, "lost: $ROOT/proj/src.txt")
}

func TestOverwrittenPublicFileIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.write("src.txt", "changed\n") })

	assertProblems(t, got, "lost: $ROOT/proj/src.txt")
}

func TestChangedSymlinkTargetIsLost(t *testing.T) {
	f := newFixture(t)
	f.symlink("src.txt", "link")

	got := f.succeed(func() {
		f.remove("link")
		f.symlink("other.txt", "link")
	})

	assertProblems(t, got, "lost: $ROOT/proj/link")
}

func TestChangedFileModeIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.chmod("src.txt", 0o400) })

	assertProblems(t, got, "lost: $ROOT/proj/src.txt")
}

func TestPrivateFileRemovedWithoutCommitIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.backpocket("rm", "kanban/a.md") })

	assertProblems(t, got, "lost: $ROOT/proj/kanban/a.md")
}

func TestDeletedStagedFileIsLostWhenOnlyItsContentIsCommitted(t *testing.T) {
	f := newFixture(t)
	f.write("kanban/new.md", "private\n")
	f.backpocket("add", "kanban/new.md")

	got := f.succeed(func() { f.remove("kanban/new.md") })

	assertProblems(t, got, "lost: $ROOT/proj/kanban/new.md")
}

func TestExecutableModeNeverCommittedIsLost(t *testing.T) {
	f := newFixture(t)
	f.chmod("kanban/a.md", 0o700)

	got := f.succeed(func() {
		f.chmod("kanban/a.md", 0o600)
		f.write(manifestName, baseManifest+"# sync\n")
		f.saveToBackpocket(manifestName)
	})

	assertProblems(t, got, "lost: $ROOT/proj/kanban/a.md")
}

func TestCommittedChangeToPrivateFileIsNotLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() {
		f.write("kanban/a.md", "changed\n")
		f.saveToBackpocket("kanban/a.md")
	})

	assertProblems(t, got)
}

func TestCommittedDeletionOfPrivateFileIsNotLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() {
		f.backpocket("rm", "kanban/a.md")
		f.commitBackpocket()
	})

	assertProblems(t, got)
}

func TestCommittedChangeToPrivateSymlinkIsNotLost(t *testing.T) {
	f := newFixture(t)
	f.symlink("a.md", "kanban/link")
	f.saveToBackpocket("kanban/link")

	got := f.succeed(func() {
		f.remove("kanban/link")
		f.symlink("b.md", "kanban/link")
		f.saveToBackpocket("kanban/link")
	})

	assertProblems(t, got)
}

func TestCommittedDeletionOfPrivateSymlinkIsNotLost(t *testing.T) {
	f := newFixture(t)
	f.symlink("a.md", "kanban/link")
	f.saveToBackpocket("kanban/link")

	got := f.succeed(func() {
		f.backpocket("rm", "kanban/link")
		f.commitBackpocket()
	})

	assertProblems(t, got)
}

func TestContentFoundOnlyInReflogIsNotLost(t *testing.T) {
	f := newFixture(t)
	initial := f.backpocket("rev-parse", "HEAD")
	f.backpocket("config", "core.logAllRefUpdates", "true")
	f.write("kanban/a.md", "reflog old\n")
	f.saveToBackpocket("kanban/a.md")
	f.backpocket("update-ref", "refs/heads/main", initial)

	got := f.succeed(func() {
		f.write("kanban/a.md", "new\n")
		f.saveToBackpocket("kanban/a.md")
	})

	assertProblems(t, got)
}

func TestDeletedBackpocketIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.removeAll(".git/backpocket.git") })

	assertProblems(t, got, "lost: backpocket removed: $ROOT/proj/.git/backpocket.git")
}

func TestUnreachableBackpocketCommitIsLost(t *testing.T) {
	f := newFixture(t)
	commit := f.backpocket("rev-parse", "HEAD")

	got := f.succeed(func() { f.backpocket("update-ref", "-d", "HEAD") })

	assertProblems(t, got, "lost: backpocket commit "+commit+" no longer reachable in $ROOT/proj/.git/backpocket.git")
}

func TestRebasedBackpocketCommitIsNotLost(t *testing.T) {
	f := newFixture(t)
	f.backpocket("config", "core.logAllRefUpdates", "true")
	base := f.backpocket("rev-parse", "HEAD")
	tree := f.backpocket("rev-parse", "HEAD^{tree}")
	feature := f.backpocket("commit-tree", tree, "-p", base, "-m", "feature")
	upstream := f.backpocket("commit-tree", tree, "-p", base, "-m", "main")
	f.backpocket("update-ref", "--create-reflog", "refs/heads/feature", feature)
	f.backpocket("update-ref", "refs/heads/main", upstream)

	got := f.succeed(func() { f.backpocket("rebase", "main", "feature") })

	assertProblems(t, got)
}

func TestChangeInsideManagedBlockIsNotLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.replaceExclude("# END backpocket", "# extra inside\n# END backpocket") })

	assertProblems(t, got)
}

func TestChangeOutsideManagedBlockIsLost(t *testing.T) {
	f := newFixture(t)

	got := f.succeed(func() { f.replaceExclude("# after block", "# outside changed") })

	assertProblems(t, got, "lost: $ROOT/proj/.git/info/exclude (text outside managed block changed)")
}

func TestFinalNewlineAddedToExcludeIsNotLost(t *testing.T) {
	f := newFixture(t)
	f.replaceExclude("# after block\n", "# after block")

	got := f.succeed(func() { f.write(".git/info/exclude", baseExclude) })

	assertProblems(t, got)
}

func TestDeletedPublicFileInLinkedWorktreeIsLost(t *testing.T) {
	f := newFixture(t)
	f.addLinkedWorktree()

	got := f.succeed(func() { f.remove("../linked/src.txt") })

	assertProblems(t, got, "lost: $ROOT/linked/src.txt")
}

func TestDeletedPrivateFileInLinkedWorktreeIsLost(t *testing.T) {
	f := newFixture(t)
	f.addLinkedWorktree()
	f.write("../linked/kanban/a.md", "private\n")

	got := f.succeed(func() { f.remove("../linked/kanban/a.md") })

	assertProblems(t, got, "lost: $ROOT/linked/kanban/a.md")
}

func TestDeletedFileNoLongerTrackedByBackpocketIsLost(t *testing.T) {
	f := newFixture(t)
	f.backpocket("rm", "--cached", "kanban/a.md")
	f.commitBackpocket()

	got := f.succeed(func() {
		f.remove("kanban/a.md")
		f.write(manifestName, baseManifest+"# sync\n")
		f.saveToBackpocket(manifestName)
	})

	assertProblems(t, got, "lost: $ROOT/proj/kanban/a.md")
}
