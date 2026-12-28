package migration_test

import (
	"reflect"
	"strings"
	"testing"

	"grindstone/tests/support"
)

// testAttachmentLifecycle follows files through what happens to their work items while the
// cleanup runs every second.
func testAttachmentLifecycle(t *testing.T) {
	store := startStorage(t)
	addr, _, _ := startServer(t, append([]string{"STORAGE_WORKSPACE_QUOTA_MB=1", "STORAGE_CLEANUP_INTERVAL=1s", "WORKER_CONCURRENCY=1"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("another project", func(t *testing.T) { testMovedAttachment(t, a, store) })
	t.Run("the archive and the Trash", func(t *testing.T) { testRecoveredAttachment(t, a, store) })
	t.Run("two owners", func(t *testing.T) { testSharedFile(t, a, store) })
}

// requireFile requires that the work item has exactly this file for the owner of token.
func (s team) requireFile(t *testing.T, token, itemID string, want attachment) {
	t.Helper()
	if got := s.attached(t, token, itemID).Items; !reflect.DeepEqual(got, []attachment{want}) {
		t.Errorf("the files are %+v, want %+v alone", got, want)
	}
}

// requireNoFiles requires that the work item is not there for the owner of token.
func (s team) requireNoFiles(t *testing.T, token, itemID string) {
	t.Helper()
	apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/attachments"), "", token, 404, "NOT_FOUND")
}

func testMovedAttachment(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "file-moving", "FROM")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	place := s.team.list(t, next, "Place", "")
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view")...)
	formerID, former := s.member(t, "file-moving-former")
	s.assign(t, s.project.ID, formerID, viewer)
	latterID, latter := s.member(t, "file-moving-latter")
	s.assign(t, next.ID, latterID, viewer)
	item := s.newItem(t, s.list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	key := a.state.ObjectKey(t, file.ID)
	s.requireFile(t, former, item.ID, file)
	s.requireNoFiles(t, latter, item.ID)

	s.moveOne(t, place.ID, item)
	s.requireFile(t, s.owner, item.ID, file)
	s.requireFile(t, latter, item.ID, file)
	s.requireNoFiles(t, former, item.ID)
	s.requireAvailable(t, item.ID, 1048571)
	s.awaitCleanup(t, store)
	requireBytes(t, store, key, "hello")
}

func testRecoveredAttachment(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "file-keeping", "SAFE")
	p, _ := s.team.project(t, s.owner, "DEEP", selects(s.flow.ID), 201, "")
	folder := s.folder(t, p, "Folder", "")
	list := s.team.list(t, p, "Inside", folder.ID)
	outside := s.newItem(t, s.list.ID, "Outside", "")
	item := s.newItem(t, list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	key := a.state.ObjectKey(t, file.ID)
	requireKept := func(t *testing.T) {
		t.Helper()
		s.awaitCleanup(t, store)
		requireBytes(t, store, key, "hello")
		s.requireAvailable(t, outside.ID, 1048571)
	}

	t.Run("archived work item", func(t *testing.T) {
		shelved, _ := s.shelve(t, s.owner, s.readItem(t, s.owner, item.ID), true, 200, "")
		requireKept(t)
		s.requireFile(t, s.owner, item.ID, file)
		s.shelve(t, s.owner, shelved, false, 200, "")
		s.requireFile(t, s.owner, item.ID, file)
	})
	t.Run("archived project", func(t *testing.T) {
		aside := s.archive(t, s.owner, s.refreshed(t, p), true, 200, "")
		requireKept(t)
		s.requireFile(t, s.owner, item.ID, file)
		s.archive(t, s.owner, aside, false, 200, "")
		s.requireFile(t, s.owner, item.ID, file)
	})
	for _, deleted := range []struct{ kind, id string }{{"work_item", item.ID}, {"list", list.ID}, {"folder", folder.ID}, {"project", p.ID}} {
		t.Run("deleted "+strings.ReplaceAll(deleted.kind, "_", " "), func(t *testing.T) {
			deletion := s.discard(t, s.owner, deleted.kind, deleted.id)
			requireKept(t)
			s.requireNoFiles(t, s.owner, item.ID)
			s.restore(t, s.owner, deletion, "", 204, "")
			s.requireFile(t, s.owner, item.ID, file)
		})
	}
	t.Run("purged project", func(t *testing.T) {
		s.purge(t, s.owner, s.discard(t, s.owner, "project", p.ID), 204, "")
		s.requireNoFiles(t, s.owner, item.ID)
		awaitGone(t, store, key)
		support.Poll(t, reclaimLimit, "the room of the file", func() bool { return s.attached(t, s.owner, outside.ID).Limits.AvailableBytes == 1048576 })
	})
}

func testSharedFile(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "file-sharing", "BOTH")
	first, second, outside := s.newItem(t, s.list.ID, "First", ""), s.newItem(t, s.list.ID, "Second", ""), s.newItem(t, s.list.ID, "Outside", "")
	file := s.attach(t, s.owner, first.ID, "first.txt", "hello")
	key := a.state.ObjectKey(t, file.ID)
	a.state.ShareFile(t, a.state.FileOf(t, file.ID), second.ID, "second.txt")
	s.requireAvailable(t, outside.ID, 1048571)

	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", first.ID), 204, "")
	s.awaitCleanup(t, store)
	s.requireAttached(t, s.owner, second.ID, "second.txt")
	requireBytes(t, store, key, "hello")
	s.requireAvailable(t, outside.ID, 1048571)

	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", second.ID), 204, "")
	awaitGone(t, store, key)
	support.Poll(t, reclaimLimit, "the room of the file", func() bool { return s.attached(t, s.owner, outside.ID).Limits.AvailableBytes == 1048576 })
}
