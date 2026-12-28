package migration_test

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"grindstone/tests/support"
)

// testAttachmentRecovery brings files back with the places around their work items, and an
// upload through every interruption that it can meet.
func testAttachmentRecovery(t *testing.T) {
	store := startStorage(t)
	gate := newStorageGate(t, store)
	addr, _, stop := startServer(t, append([]string{"STORAGE_WORKSPACE_QUOTA_MB=1"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("a folder", func(t *testing.T) { testFilesOfFolder(t, a) })
	t.Run("a project", func(t *testing.T) { testFilesOfProject(t, a) })
	t.Run("another folder", func(t *testing.T) { testFilesInAnotherFolder(t, a) })
	t.Run("an interrupted upload", func(t *testing.T) { testRecoveredUpload(t, a, store, gate) })
	t.Run("a cancellation without the store", func(t *testing.T) { testCancelWithoutStore(t, a, store, gate) })
	var lost string
	t.Run("a download without the store", func(t *testing.T) { lost = testDownloadWithoutStore(t, a, store, gate) })
	logs := stop()
	for _, want := range []string{"an object without a use stays in the storage", "object storage failed"} {
		if !strings.Contains(logs, want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	if !slices.ContainsFunc(strings.Split(logs, "\n"), func(line string) bool {
		return strings.Contains(line, "level=ERROR") && strings.Contains(line, "a complete file has no object") && strings.Contains(line, "file_id="+lost)
	}) {
		t.Errorf("the log has no error about the lost file %s", lost)
	}
}

// answerLimit is how long a request may take while the store does not answer, well below
// REQUEST_TIMEOUT.
const answerLimit = 6 * time.Second

// testCancelWithoutStore cancels uploads whose bytes the server cannot remove.
func testCancelWithoutStore(t *testing.T, a identityAdmin, store support.Storage, gate *storageGate) {
	s := a.newWorkplace(t, "cancel-outage", "QUIT")
	item := s.newItem(t, s.list.ID, "Ship", "")
	refused, silent := s.reserve(t, s.owner, item.ID, "refused.txt", 5, 201, ""), s.reserve(t, s.owner, item.ID, "silent.txt", 5, 201, "")
	refused.send(t, "hello")
	silent.send(t, "hello")

	gate.shut()
	s.cancel(t, s.owner, item.ID, refused.ID, 204, "")
	gate.open()
	s.requireAvailable(t, item.ID, 1048571)

	_, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "DELETE" })
	started := time.Now()
	s.cancel(t, s.owner, item.ID, silent.ID, 204, "")
	if took := time.Since(started); took > answerLimit {
		t.Errorf("the cancellation took %s, want a few seconds", took)
	}
	resume()
	s.requireAvailable(t, item.ID, 1048576)
	// Another attempt removes what the first one left.
	s.cancel(t, s.owner, item.ID, refused.ID, 204, "")
	if _, there := storedBytes(t, store, refused.objectKey(t, store)); there {
		t.Error("the bytes are still there after another cancellation")
	}
}

// testDownloadWithoutStore asks for links to bytes that nobody can get, and returns the ID of
// the file that lost its bytes.
func testDownloadWithoutStore(t *testing.T, a identityAdmin, store support.Storage, gate *storageGate) string {
	s := a.newWorkplace(t, "download-outage", "DARK")
	item := s.newItem(t, s.list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")

	gate.shut()
	s.downloadLink(t, s.owner, item.ID, file.ID, 503, "SERVICE_UNAVAILABLE")
	s.downloadLink(t, s.owner, item.ID, unknownID, 404, "NOT_FOUND")
	gate.open()
	s.requireDownload(t, s.owner, item.ID, file.ID, "hello")

	_, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "HEAD" })
	started := time.Now()
	s.downloadLink(t, s.owner, item.ID, file.ID, 503, "SERVICE_UNAVAILABLE")
	if took := time.Since(started); took > answerLimit {
		t.Errorf("the refusal took %s, want a few seconds", took)
	}
	resume()
	s.requireDownload(t, s.owner, item.ID, file.ID, "hello")

	key := a.state.ObjectKey(t, file.ID)
	if _, err := store.Operator.DeleteObject(t.Context(), &s3.DeleteObjectInput{Bucket: &store.Bucket, Key: &key}); err != nil {
		t.Fatal(err)
	}
	s.downloadLink(t, s.owner, item.ID, file.ID, 503, "SERVICE_UNAVAILABLE")
	return a.state.FileOf(t, file.ID)
}

// requireNoDownload requires that the owner of token finds neither the file nor its work item.
func (s team) requireNoDownload(t *testing.T, token, itemID, id string) {
	t.Helper()
	s.downloadLink(t, token, itemID, id, 404, "NOT_FOUND")
	s.requireNoFiles(t, token, itemID)
}

func testFilesOfFolder(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "folder-files", "TREE")
	outer := s.folder(t, s.project, "Outer", "")
	inner := s.folder(t, s.project, "Inner", outer.ID)
	near, deep := s.team.list(t, s.project, "Near", outer.ID), s.team.list(t, s.project, "Deep", inner.ID)
	nearItem, deepItem := s.newItem(t, near.ID, "Near", ""), s.newItem(t, deep.ID, "Deep", "")
	nearFile := s.attach(t, s.owner, nearItem.ID, "near.txt", "hello")
	deepFile := s.attach(t, s.owner, deepItem.ID, "deep.txt", everyByte())
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view")...)
	_, keeper := s.member(t, "folder-files-keeper", viewer)
	leaverID, leaver := s.member(t, "folder-files-leaver", viewer)
	joinerID, joiner := s.member(t, "folder-files-joiner")
	s.requireDownload(t, leaver, nearItem.ID, nearFile.ID, "hello")
	s.requireDownload(t, leaver, deepItem.ID, deepFile.ID, everyByte())
	s.requireNoDownload(t, joiner, deepItem.ID, deepFile.ID)

	deletion := s.discard(t, s.owner, "folder", outer.ID)
	for _, token := range []string{s.owner, keeper, leaver} {
		s.requireNoDownload(t, token, nearItem.ID, nearFile.ID)
		s.requireNoDownload(t, token, deepItem.ID, deepFile.ID)
	}
	s.replace(t, s.owner, s.w.ID, leaverID, nil, []workspaceRole{viewer}, 200, "")
	s.assign(t, s.w.ID, joinerID, viewer)
	s.restore(t, s.owner, deletion, "", 204, "")

	for _, place := range []struct {
		list node
		item workItem
		want string
	}{{near, nearItem, "TREE / Outer / Near"}, {deep, deepItem, "TREE / Outer / Inner / Deep"}} {
		if n, _ := s.node(t, keeper, place.list, 200, ""); n.place() != place.want {
			t.Errorf("the list is back at %s, want %s", n.place(), place.want)
		}
		if got := s.readItem(t, keeper, place.item.ID).ListID; got != place.list.ID {
			t.Errorf("the work item is back in the list %s, want %s", got, place.list.ID)
		}
	}
	for _, token := range []string{keeper, joiner} {
		s.requireFile(t, token, nearItem.ID, nearFile)
		s.requireDownload(t, token, nearItem.ID, nearFile.ID, "hello")
		s.requireFile(t, token, deepItem.ID, deepFile)
		s.requireDownload(t, token, deepItem.ID, deepFile.ID, everyByte())
	}
	s.requireNoDownload(t, leaver, nearItem.ID, nearFile.ID)
	s.requireNoDownload(t, leaver, deepItem.ID, deepFile.ID)
}

// testFilesOfProject deletes the projects that a work item came from and went to.
func testFilesOfProject(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "project-files", "FROM")
	next, _ := s.team.project(t, s.owner, "INTO", selects(s.flow.ID), 201, "")
	folder := s.folder(t, next, "Folder", "")
	place := s.team.list(t, next, "Place", folder.ID)
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view")...)
	formerID, former := s.member(t, "project-files-former")
	s.assign(t, s.project.ID, formerID, viewer)
	latterID, latter := s.member(t, "project-files-latter")
	s.assign(t, next.ID, latterID, viewer)
	leaverID, leaver := s.member(t, "project-files-leaver", viewer)
	item := s.newItem(t, s.list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "bytes.txt", everyByte())
	requireOnly := func(reader string, others ...string) {
		t.Helper()
		s.requireFile(t, reader, item.ID, file)
		s.requireDownload(t, reader, item.ID, file.ID, everyByte())
		for _, other := range others {
			s.requireNoDownload(t, other, item.ID, file.ID)
		}
	}
	requireOnly(former, latter)
	s.moveOne(t, place.ID, item)
	requireOnly(latter, former)
	s.requireDownload(t, leaver, item.ID, file.ID, everyByte())

	// The project that it came from takes nothing along, and gives nothing back.
	left := s.discard(t, s.owner, "project", s.project.ID)
	requireOnly(latter, former)
	s.restore(t, s.owner, left, "", 204, "")
	requireOnly(latter, former)

	deletion := s.discard(t, s.owner, "project", next.ID)
	for _, token := range []string{s.owner, former, latter, leaver} {
		s.requireNoDownload(t, token, item.ID, file.ID)
	}
	s.replace(t, s.owner, s.w.ID, leaverID, nil, []workspaceRole{viewer}, 200, "")
	s.restore(t, s.owner, deletion, "", 204, "")
	requireOnly(latter, former, leaver)
	if n, _ := s.node(t, latter, place, 200, ""); n.place() != "INTO / Folder / Place" {
		t.Errorf("the list is back at %s, want INTO / Folder / Place", n.place())
	}

	s.moveOne(t, s.list.ID, s.readItem(t, s.owner, item.ID))
	requireOnly(former, latter, leaver)
}

// testFilesInAnotherFolder moves a list between folders with readers of their own, first
// directly and then through the Trash.
func testFilesInAnotherFolder(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "moving-files", "MOVE")
	here, there := s.folder(t, s.project, "Here", ""), s.folder(t, s.project, "There", "")
	list := s.team.list(t, s.project, "Inside", here.ID)
	viewer := s.role(t, "Viewer", all("folder.view", "work_item.view")...)
	hereID, hereReader := s.member(t, "moving-files-here")
	s.assign(t, here.ID, hereID, viewer)
	thereID, thereReader := s.member(t, "moving-files-there")
	s.assign(t, there.ID, thereID, viewer)
	item := s.newItem(t, list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	s.requireDownload(t, hereReader, item.ID, file.ID, "hello")
	s.requireNoDownload(t, thereReader, item.ID, file.ID)

	s.move(t, s.owner, list, there.ID, "", 200, "")
	s.requireDownload(t, thereReader, item.ID, file.ID, "hello")
	s.requireNoDownload(t, hereReader, item.ID, file.ID)

	s.restore(t, s.owner, s.discard(t, s.owner, "list", list.ID), below(here.ID), 204, "")
	s.requireFile(t, hereReader, item.ID, file)
	s.requireDownload(t, hereReader, item.ID, file.ID, "hello")
	s.requireNoDownload(t, thereReader, item.ID, file.ID)
}

// testRecoveredUpload loses the connection of the transfer, the store at the first
// confirmation and the answer of the second.
func testRecoveredUpload(t *testing.T, a identityAdmin, store support.Storage, gate *storageGate) {
	s := a.newWorkplace(t, "reconnecting", "HEAL")
	item := s.newItem(t, s.list.ID, "Ship", "")
	events := a.state.CountEvents(t, "work_item.changed")
	first := s.reserve(t, s.owner, item.ID, "bytes.txt", 100_000, 201, "")
	first.begin(t, "100000", everyByte()[:50_000]).Close()
	second := s.relink(t, s.owner, item.ID, first.ID, 200, "")
	second.send(t, everyByte())
	// What is left of the reservation is one minute.
	a.state.BackdateReservation(t, first.ID, -time.Minute)

	gate.shut()
	s.confirm(t, s.owner, item.ID, first.ID, 503, "SERVICE_UNAVAILABLE")
	s.requireAttached(t, s.owner, item.ID)
	s.requireAvailable(t, item.ID, 948576)
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 1 {
		t.Errorf("the history has %d entries after the outage, want the creation", len(entries))
	}
	gate.open()

	// The server removes the upload once the file is stored, and answers after that.
	arrived, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "DELETE" })
	ctx, hangUp := context.WithCancel(t.Context())
	defer hangUp()
	answer := make(chan error, 1)
	go func() {
		_, _, err := sendHTTP(ctx, s.base, "POST", s.path("work-items/"+item.ID+"/attachments/"+first.ID+"/confirmation"), "", s.owner)
		answer <- err
	}()
	select {
	case <-arrived:
	case err := <-answer:
		t.Fatalf("the confirmation ended before the upload was removed: %v", err)
	}
	hangUp()
	if err := <-answer; err == nil {
		t.Fatal("the confirmation got its answer, want it lost")
	}
	resume()

	listed := s.attached(t, s.owner, item.ID).Items
	if len(listed) != 1 || listed[0].ID != first.ID || listed[0].Name != "bytes.txt" || listed[0].SizeBytes != 100_000 {
		t.Fatalf("the files are %+v, want bytes.txt with 100000 bytes alone", listed)
	}
	for range 2 {
		if again := s.confirm(t, s.owner, item.ID, first.ID, 200, ""); !reflect.DeepEqual(again, listed[0]) {
			t.Errorf("another confirmation answers %+v, want %+v", again, listed[0])
		}
	}
	s.requireFile(t, s.owner, item.ID, listed[0])
	s.requireDownload(t, s.owner, item.ID, first.ID, everyByte())
	s.requireAvailable(t, item.ID, 948576)
	entries, _ := s.history(t, s.owner, item.ID, "limit=100")
	if len(entries) != 2 || !strings.HasPrefix(entries[0].describe(), "attached by reconnecting: ") {
		t.Errorf("the history is %+v, want the creation and one file", entries)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+1 {
		t.Errorf("the file left %d events, want one", n-events)
	}
	if kept := storedKeys(t, store, "files/"+s.w.ID+"/"); len(kept) != 1 {
		t.Errorf("the storage holds the files %q, want one", kept)
	}
}
