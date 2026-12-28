package migration_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/redis/go-redis/v9"

	"grindstone/tests/support"
)

const reclaimLimit = 60 * time.Second

// testAttachmentCleanup lets workers reclaim what nobody needs. One server runs at a time, so
// it is known which one takes a task.
func testAttachmentCleanup(t *testing.T) {
	store := startStorage(t)
	gate := newStorageGate(t, store)
	t.Setenv("STORAGE_WORKSPACE_QUOTA_MB", "1")
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "1s")
	t.Setenv("WORKER_CONCURRENCY", "1")
	t.Run("what is left behind", func(t *testing.T) { testReclaimedFiles(t, store, gate) })
	t.Run("a slow confirmation during a sweep", func(t *testing.T) { testSweepDuringConfirmation(t, store, gate) })
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("an upload after the cancellation", func(t *testing.T) { testUploadAfterCancellation(t, a, store) })
	t.Run("a file that gets an owner in time", func(t *testing.T) { testReclaimLooksAgain(t, a, store, gate) })
	t.Run("a confirmation during the cleanup", func(t *testing.T) { testConfirmationDuringCleanup(t, a, store, gate) })
	t.Run("open views", func(t *testing.T) { testAttachmentsInOpenViews(t, a, store) })
	t.Run("a purge during the cleanup", func(t *testing.T) { testPurgeDuringCleanup(t, a, store) })
}

// testSweepDuringConfirmation holds a confirmation between its copy and its commit for longer
// than STORAGE_UPLOAD_EXPIRY, while the cleanup looks for objects without a record.
func testSweepDuringConfirmation(t *testing.T, store support.Storage, gate *storageGate) {
	addr, _, stop := startServer(t, append([]string{"STORAGE_UPLOAD_EXPIRY=1s", "REQUEST_TIMEOUT=30s"}, generousLimits...)...)
	defer stop()
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "sweep-racing", "SLOW")
	item := s.newItem(t, s.list.ID, "Ship", "")
	id := s.reserve(t, s.owner, item.ID, "slow.txt", 5, 201, "").ID
	// The reservation lasts, so that only the copy is at stake.
	a.state.BackdateReservation(t, id, -10*time.Minute)
	s.relink(t, s.owner, item.ID, id, 200, "").send(t, "hello")

	release := a.state.HoldRow(t, "workspaces", s.w.ID)
	answer := make(chan string, 1)
	go func() {
		status, body, err := sendHTTP(t.Context(), a.base, "POST", s.path("work-items/"+item.ID+"/attachments/"+id+"/confirmation"), "", s.owner)
		answer <- fmt.Sprintf("%d %s %v", status, body, err)
	}()
	a.state.AwaitBlocked(t, 1)
	copies := storedKeys(t, store, "files/"+s.w.ID+"/")
	if len(copies) != 1 {
		t.Fatalf("the storage holds the copies %q, want one", copies)
	}
	time.Sleep(3 * time.Second) // The copy is older than the setting now.
	// The worker has one slot, so the first search is over when the second one starts.
	for range 2 {
		arrived, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "GET" && r.URL.Query().Get("prefix") == "files/" })
		<-arrived
		resume()
	}
	release()
	if got := <-answer; !strings.HasPrefix(got, "200 ") {
		t.Fatalf("the confirmation = %s, want 200", got)
	}
	requireBytes(t, store, copies[0], "hello")
	s.requireDownload(t, s.owner, item.ID, id, "hello")
}

// testAttachmentsInOpenViews follows a workspace while somebody attaches files. Only a file that
// people can see is news to them.
func testAttachmentsInOpenViews(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "attach-watching", "WATCH")
	item := s.newItem(t, s.list.ID, "Ship", "")
	w := watch(t, a.base, s.owner, s.w.ID)

	cancelled := s.reserve(t, s.owner, item.ID, "cancelled.txt", 5, 201, "")
	s.cancel(t, s.owner, item.ID, cancelled.ID, 204, "")
	kept := s.reserve(t, s.owner, item.ID, "kept.txt", 5, 201, "")
	kept.send(t, "hello")
	s.confirm(t, s.owner, item.ID, kept.ID, 200, "")
	w.expectChanged(t, s.team, item)

	a.state.BackdateReservation(t, cancelled.ID, 7*time.Minute)
	support.Poll(t, reclaimLimit, "the removal of the cancelled upload", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 1 })
	w.expectChanged(t, s.team, s.newItem(t, s.list.ID, "Next", ""))
}

// testUploadAfterCancellation writes with a link that outlives its upload.
func testUploadAfterCancellation(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "reclaim-cancelled", "AFTER")
	item := s.newItem(t, s.list.ID, "Ship", "")
	u := s.reserve(t, s.owner, item.ID, "late.txt", 5, 201, "")
	key := u.objectKey(t, store)
	s.cancel(t, s.owner, item.ID, u.ID, 204, "")
	u.send(t, "hello")

	// A link lasts five minutes, so the record waits longer than that.
	a.state.BackdateReservation(t, u.ID, 5*time.Minute+30*time.Second)
	s.awaitCleanup(t, store)
	requireBytes(t, store, key, "hello")
	if got := a.state.StoredFiles(t, s.w.ID); !slices.Contains(got, "5 pending") {
		t.Errorf("the files are %q, want the cancelled upload among them", got)
	}
	a.state.BackdateReservation(t, u.ID, 6*time.Minute+time.Second)
	awaitGone(t, store, key)
	support.Poll(t, reclaimLimit, "the removal of the record", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 0 })
}

// storedObjects describes all objects of the store as the first part of the key and the bytes.
func storedObjects(t *testing.T, store support.Storage) []string {
	t.Helper()
	listed, err := store.Operator.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{Bucket: &store.Bucket})
	if err != nil {
		t.Fatal(err)
	}
	objects := []string{}
	for _, object := range listed.Contents {
		prefix, _, _ := strings.Cut(*object.Key, "/")
		objects = append(objects, fmt.Sprintf("%s %d", prefix, *object.Size))
	}
	slices.Sort(objects)
	return objects
}

// storedBytes returns what the store holds under key, or false without such an object.
func storedBytes(t *testing.T, store support.Storage, key string) (string, bool) {
	t.Helper()
	object, err := store.Operator.GetObject(t.Context(), &s3.GetObjectInput{Bucket: &store.Bucket, Key: &key})
	if _, missing := errors.AsType[*types.NoSuchKey](err); missing {
		return "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	defer object.Body.Close()
	body, err := io.ReadAll(object.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body), true
}

// requireBytes requires that the store holds want under key.
func requireBytes(t *testing.T, store support.Storage, key, want string) {
	t.Helper()
	if got, there := storedBytes(t, store, key); !there || got != want {
		t.Errorf("the store holds %q (there: %t), want %q", got, there, want)
	}
}

// putObject stores body under key past the application.
func putObject(t *testing.T, store support.Storage, key, body string) {
	t.Helper()
	if _, err := store.Operator.PutObject(t.Context(), &s3.PutObjectInput{Bucket: &store.Bucket, Key: &key, Body: strings.NewReader(body)}); err != nil {
		t.Fatal(err)
	}
}

// awaitGone waits until no object has the key.
func awaitGone(t *testing.T, store support.Storage, key string) {
	t.Helper()
	support.Poll(t, reclaimLimit, "the removal of an object", func() bool {
		_, there := storedBytes(t, store, key)
		return !there
	})
}

// testReclaimedFiles prepares files on a server that lets reservations last an hour. Another
// one, which takes objects without a record for old after four seconds, cleans up.
func testReclaimedFiles(t *testing.T, store support.Storage, gate *storageGate) {
	addr, _, stop := startServer(t, append([]string{"STORAGE_CLEANUP_INTERVAL=24h"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "reclaiming", "LEFT")
	item, trashed, purged := s.newItem(t, s.list.ID, "Ship", ""), s.newItem(t, s.list.ID, "Trashed", ""), s.newItem(t, s.list.ID, "Purged", "")
	send := func(name string, size int) upload {
		t.Helper()
		u := s.reserve(t, s.owner, item.ID, name, size, 201, "")
		u.send(t, strings.Repeat("x", size))
		return u
	}
	incomplete := send("incomplete.txt", 100)
	expired := s.reserve(t, s.owner, item.ID, "expired.txt", 200, 201, "")
	recent := send("recent.txt", 300)
	again := send("confirmed.txt", 400)
	confirmed := s.confirm(t, s.owner, item.ID, again.ID, 200, "")
	restorable := s.attach(t, s.owner, trashed.ID, "restorable.txt", strings.Repeat("r", 500))
	s.attach(t, s.owner, purged.ID, "purged.txt", strings.Repeat("p", 600))
	a.state.BackdateReservation(t, incomplete.ID, 2*time.Hour)
	a.state.BackdateReservation(t, expired.ID, 2*time.Hour)
	deletion := s.discard(t, s.owner, "work_item", trashed.ID)
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", purged.ID), 204, "")
	// The link of a confirmed file still works, and a crash can leave a copy without a record.
	again.send(t, strings.Repeat("z", 400))
	putObject(t, store, "files/"+s.w.ID+"/lost", strings.Repeat("l", 700))
	putObject(t, store, "elsewhere/kept", strings.Repeat("k", 800))
	stop()

	gate.shut()
	addr, _, stop = startServer(t, append([]string{"STORAGE_UPLOAD_EXPIRY=1s", "REQUEST_TIMEOUT=2s", "METRICS_ENABLED=true"}, generousLimits...)...)
	s.base = "http://" + addr
	require := func(when string, available int64, files, objects []string) {
		t.Helper()
		s.requireAvailable(t, item.ID, available)
		if got := a.state.StoredFiles(t, s.w.ID); !slices.Equal(got, files) {
			t.Errorf("%s the files are %q, want %q", when, got, files)
		}
		if got := storedObjects(t, store); !slices.Equal(got, objects) {
			t.Errorf("%s the objects are %q, want %q", when, got, objects)
		}
	}
	allFiles := []string{"100 pending", "200 pending", "300 pending", "400 complete", "500 complete", "600 complete"}
	allObjects := []string{"elsewhere 800", "files 400", "files 500", "files 600", "files 700", "uploads 100", "uploads 300", "uploads 400"}
	support.Poll(t, reclaimLimit, "attempts to reclaim", func() bool { return gate.refusals("DELETE") >= 6 && gate.refusals("GET") >= 2 })
	// 1048576 less 300, 400, 500 and 600: expired reservations do not count.
	require("without the store", 1046776, allFiles, allObjects)

	// A complete file has two places. As long as one is there, it keeps its record.
	refused := gate.refusals("DELETE")
	gate.refuse(func(r *http.Request) bool { return r.Method == "DELETE" && strings.Contains(r.URL.Path, "/files/") })
	support.Poll(t, reclaimLimit, "the removal of the reservations", func() bool {
		return len(a.state.StoredFiles(t, s.w.ID)) == 4 && len(storedObjects(t, store)) == 6 && gate.refusals("DELETE") > refused+6
	})
	unreserved := []string{"300 pending", "400 complete", "500 complete", "600 complete"}
	require("with a part of the store", 1046776, unreserved, []string{"elsewhere 800", "files 400", "files 500", "files 600", "files 700", "uploads 300"})

	// A crash between the store and the database leaves the record.
	repair := a.state.FailRows(t, "DELETE", "stored_files")
	gate.open()
	left := []string{"elsewhere 800", "files 400", "files 500", "uploads 300"}
	support.Poll(t, reclaimLimit, "the removal of the objects", func() bool { return len(storedObjects(t, store)) == 4 })
	require("without the database", 1046776, unreserved, left)
	repair()
	support.Poll(t, reclaimLimit, "the removal of the last record", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 3 })
	kept := []string{"300 pending", "400 complete", "500 complete"}
	require("after the cleanup", 1047376, kept, left)

	// Each marker goes with a full round, because its key comes last.
	for range 2 {
		putObject(t, store, "files/~marker", "m")
		awaitGone(t, store, "files/~marker")
	}
	require("after another cleanup", 1047376, kept, left)
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireAttached(t, s.owner, trashed.ID, "restorable.txt")
	requireBytes(t, store, a.state.ObjectKey(t, restorable.ID), strings.Repeat("r", 500))
	requireBytes(t, store, a.state.ObjectKey(t, confirmed.ID), strings.Repeat("x", 400))
	s.confirm(t, s.owner, item.ID, incomplete.ID, 404, "NOT_FOUND")
	s.confirm(t, s.owner, item.ID, recent.ID, 200, "")
	s.requireAttached(t, s.owner, item.ID, "recent.txt", "confirmed.txt")

	testSweptPages(t, store, gate)
	metrics := scrapeMetrics(t, s.base)
	for _, line := range []string{`jobs_total{job="file_reclaim",outcome="reclaimed"}`, `jobs_total{job="file_reclaim",outcome="error"}`,
		`jobs_total{job="storage_sweep",outcome="done"}`, `jobs_total{job="storage_sweep",outcome="error"}`} {
		if !strings.Contains(metrics, line) {
			t.Errorf("the metrics lack %s", line)
		}
	}
	logs := stop()
	for _, message := range []string{"unused file reclaimed", "objects without a file removed", "queued task failed"} {
		if !strings.Contains(logs, message) {
			t.Errorf("the log lacks %q", message)
		}
	}
	for _, secret := range []string{store.SecretKey, store.Env["STORAGE_ACCESS_KEY"], "X-Amz-", "uploads/", "files/", "incomplete.txt", "purged.txt"} {
		if strings.Contains(logs+metrics, secret) {
			t.Errorf("the log or the metrics contain %s", secret)
		}
	}
}

// testSweptPages leaves more objects than the store lists at once.
func testSweptPages(t *testing.T, store support.Storage, gate *storageGate) {
	t.Helper()
	gate.shut()
	var sending sync.WaitGroup
	for worker := range 13 {
		sending.Go(func() {
			for i := range 77 { // 1001 in all.
				key := fmt.Sprintf("uploads/lost-%d-%d", worker, i)
				if _, err := store.Operator.PutObject(t.Context(), &s3.PutObjectInput{Bucket: &store.Bucket, Key: &key, Body: strings.NewReader("l")}); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	sending.Wait()
	time.Sleep(5 * time.Second) // All are old enough for one round.
	pages := gate.furtherPages()
	gate.open()
	support.Poll(t, reclaimLimit, "the removal of 1001 objects", func() bool { return len(storedKeys(t, store, "uploads/lost-")) == 0 })
	if gate.furtherPages() == pages {
		t.Error("the cleanup read one page alone")
	}
}

func scrapeMetrics(t *testing.T, base string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "GET", base+"/metrics", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("the metrics = %d: %v", res.StatusCode, err)
	}
	return string(body)
}

// testReclaimLooksAgain gives a file an owner after the cleanup found it without one.
func testReclaimLooksAgain(t *testing.T, a identityAdmin, store support.Storage, gate *storageGate) {
	s := a.newWorkplace(t, "reclaim-late", "AGAIN")
	dropped, next := s.newItem(t, s.list.ID, "Dropped", ""), s.newItem(t, s.list.ID, "Next", "")
	attached := s.attach(t, s.owner, dropped.ID, "first.txt", "hello")
	key, file := a.state.ObjectKey(t, attached.ID), a.state.FileOf(t, attached.ID)
	// A sweep occupies the only slot of the worker until tasks for the file wait behind it.
	arrived, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "GET" && r.URL.Query().Has("list-type") })
	<-arrived
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", dropped.ID), 204, "")
	queue := redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR")})
	defer queue.Close()
	support.Poll(t, reclaimLimit, "a task for the file", func() bool {
		waiting, err := queue.LRange(t.Context(), "asynq:{default}:pending", 0, -1).Result()
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(waiting, func(id string) bool {
			task, err := queue.HGet(t.Context(), "asynq:{default}:t:"+id, "msg").Result()
			return err == nil && strings.Contains(task, file)
		})
	})
	a.state.ShareFile(t, file, next.ID, "second.txt")
	resume()
	// Another task follows those for the file.
	s.awaitCleanup(t, store)
	requireBytes(t, store, key, "hello")
	s.requireAttached(t, s.owner, next.ID, "second.txt")
}

// awaitCleanup returns once the only slot of the worker did everything that was queued before.
func (s workplace) awaitCleanup(t *testing.T, store support.Storage) {
	t.Helper()
	marker := s.newItem(t, s.list.ID, "Marker", "")
	key := s.state.ObjectKey(t, s.attach(t, s.owner, marker.ID, "marker.txt", "marker").ID)
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", marker.ID), 204, "")
	awaitGone(t, store, key)
}

// testConfirmationDuringCleanup lets confirmations meet the cleanup of their expired upload.
func testConfirmationDuringCleanup(t *testing.T, a identityAdmin, store support.Storage, gate *storageGate) {
	s := a.newWorkplace(t, "reclaim-racing", "MEET")
	item := s.newItem(t, s.list.ID, "Ship", "")
	send := func(name string) upload {
		t.Helper()
		u := s.reserve(t, s.owner, item.ID, name, 5, 201, "")
		u.send(t, "hello")
		return u
	}
	copying := func(r *http.Request) bool { return r.Header.Get("X-Amz-Copy-Source") != "" }
	// confirming starts a confirmation and returns once it asked the store for the copy.
	confirming := func(t *testing.T, u upload) (finish func() string) {
		t.Helper()
		arrived, resume := gate.hold(t, copying)
		answer := make(chan string, 1)
		go func() {
			status, body, err := sendHTTP(t.Context(), a.base, "POST", s.path("work-items/"+item.ID+"/attachments/"+u.ID+"/confirmation"), "", s.owner)
			answer <- fmt.Sprintf("%d %s %v", status, body, err)
		}()
		<-arrived
		return func() string {
			resume()
			return <-answer
		}
	}

	t.Run("the cleanup is at work", func(t *testing.T) {
		u := send("late.txt")
		key := u.objectKey(t, store)
		arrived, resume := gate.hold(t, func(r *http.Request) bool { return r.Method == "DELETE" && strings.HasSuffix(r.URL.Path, key) })
		a.state.BackdateReservation(t, u.ID, 2*time.Hour)
		<-arrived
		// Nobody waits for the store, neither this confirmation nor other work.
		s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")
		s.attach(t, s.owner, item.ID, "meanwhile.txt", "hello")
		resume()
		support.Poll(t, reclaimLimit, "the removal of the record", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 1 })
		s.confirm(t, s.owner, item.ID, u.ID, 404, "NOT_FOUND")
	})
	t.Run("the record went during the copy", func(t *testing.T) {
		u := send("gone.txt")
		finish := confirming(t, u)
		a.state.BackdateReservation(t, u.ID, 2*time.Hour)
		support.Poll(t, reclaimLimit, "the removal of the record", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 1 })
		if got := finish(); !strings.HasPrefix(got, "404 ") || !strings.Contains(got, "NOT_FOUND") {
			t.Errorf("the confirmation = %s, want 404 NOT_FOUND", got)
		}
	})
	t.Run("the bytes went during the copy", func(t *testing.T) {
		u := send("half.txt")
		finish := confirming(t, u)
		repair := a.state.FailRows(t, "DELETE", "stored_files")
		a.state.BackdateReservation(t, u.ID, 2*time.Hour)
		awaitGone(t, store, u.objectKey(t, store))
		got := finish()
		repair()
		if !strings.HasPrefix(got, "409 ") || !strings.Contains(got, "ATTACHMENT_EXPIRED") {
			t.Errorf("the confirmation = %s, want 409 ATTACHMENT_EXPIRED", got)
		}
		support.Poll(t, reclaimLimit, "the removal of the record", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 1 })
	})
	s.requireAttached(t, s.owner, item.ID, "meanwhile.txt")
	s.requireAvailable(t, item.ID, 1048571)
	if kept := storedKeys(t, store, "files/"+s.w.ID+"/"); len(kept) != 1 {
		t.Errorf("the storage holds %q, want one file", kept)
	}
}

// testPurgeDuringCleanup lets a purge and the cleanup need the same attachment.
func testPurgeDuringCleanup(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "reclaim-purging", "PURGE")
	other := s.newItem(t, s.list.ID, "Other", "")
	for name, purgeFirst := range map[string]bool{"purge first": true, "cleanup first": false} {
		t.Run(name, func(t *testing.T) {
			item := s.newItem(t, s.list.ID, "Ship", "")
			u := s.reserve(t, s.owner, item.ID, "open.txt", 5, 201, "")
			u.send(t, "hello")
			deletion := s.discard(t, s.owner, "work_item", item.ID)
			purge := make(chan error, 1)
			start := func() {
				go func() {
					status, body, err := sendHTTP(t.Context(), a.base, "DELETE", s.path("trash/"+deletion), "", s.owner)
					if err == nil && status != 204 {
						err = fmt.Errorf("the purge = %d %s, want 204", status, body)
					}
					purge <- err
				}()
			}
			release := a.state.HoldRow(t, "work_item_attachments", u.ID)
			if purgeFirst {
				start()
				a.state.AwaitBlocked(t, 1)
			}
			a.state.BackdateReservation(t, u.ID, 2*time.Hour)
			if !purgeFirst {
				a.state.AwaitBlocked(t, 1)
				start()
			}
			a.state.AwaitBlocked(t, 2)
			release()
			if err := <-purge; err != nil {
				t.Error(err)
			}
			support.Poll(t, reclaimLimit, "the removal of the record", func() bool { return len(a.state.StoredFiles(t, s.w.ID)) == 0 })
			awaitGone(t, store, u.objectKey(t, store))
			s.requireAvailable(t, other.ID, 1048576)
		})
	}
}
