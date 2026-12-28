package migration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"grindstone/tests/support"
)

// attachment is a completed file of a work item as a reader sees it.
type attachment struct {
	ID, Name, ContentType string
	SizeBytes             int64
	CreatedBy             *person
	CreatedAt             time.Time
}

// attachments are the files of a work item and what one reader can add.
type attachments struct {
	Items  []attachment
	CanAdd bool
	Limits *struct {
		MaxFileBytes   int64
		AllowedTypes   []string
		AvailableBytes int64
	}
}

// upload is the reservation for one file with the link to send it to.
type upload struct {
	ID, URL                  string
	Headers                  map[string]string
	LinkExpiresAt, ExpiresAt time.Time
}

// startStorage starts an object store with its bucket and points the servers of t at it.
func startStorage(t *testing.T) support.Storage {
	t.Helper()
	store := support.StartStorage(t)
	for key, value := range store.Env {
		t.Setenv(key, value)
	}
	if out, err := exec.CommandContext(t.Context(), "make", "storage-init").CombinedOutput(); err != nil {
		t.Fatalf("storage-init: %v\n%s", err, out)
	}
	return store
}

// testAttachments sends files to a real object store. The first server has small limits.
func testAttachments(t *testing.T) {
	store := startStorage(t)
	small := append([]string{"LOG_LEVEL=debug", "STORAGE_MAX_FILE_MB=1", "STORAGE_WORKSPACE_QUOTA_MB=2", "STORAGE_ALLOWED_TYPES=text/plain, IMAGE/PNG,text/plain"}, generousLimits...)
	addr, _, stop := startServer(t, small...)
	a := newRoleAdmin(t, addr)
	var links []string
	t.Run("one file", func(t *testing.T) { links = append(links, testAttachedFile(t, a, store)) })
	t.Run("refused bytes", func(t *testing.T) { testRefusedBytes(t, a, store) })
	t.Run("foreign uploads", func(t *testing.T) { testForeignUploads(t, a) })
	t.Run("races", func(t *testing.T) { testAttachmentRaces(t, a, store) })
	t.Run("limits", func(t *testing.T) { testAttachmentLimits(t, a) })
	t.Run("rights", func(t *testing.T) { testAttachmentRights(t, a) })
	t.Run("work that is set aside", func(t *testing.T) { testArchivedAttachments(t, a) })
	t.Run("failures midway", func(t *testing.T) { testFailedConfirmation(t, a) })
	t.Run("expiry", func(t *testing.T) { testExpiredUpload(t) })
	t.Run("without object storage", func(t *testing.T) { testWithoutStorage(t) })
	// The last one, because the store does not answer meanwhile.
	t.Run("an outage", func(t *testing.T) { links = append(links, testStorageOutage(t, a, store)) })

	logs := stop()
	if !strings.Contains(logs, "object storage failed") {
		t.Error("the log does not tell the cause of the outage")
	}
	for _, link := range links {
		signed, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		signature := signed.Query().Get("X-Amz-Signature")
		if signature == "" {
			t.Fatalf("the link %s has no signature", link)
		}
		for _, secret := range []string{store.SecretKey, store.Env["STORAGE_ACCESS_KEY"], signature, "X-Amz-"} {
			if strings.Contains(logs, secret) {
				t.Errorf("the log contains %s", secret)
			}
		}
		if strings.Contains(link, store.SecretKey) {
			t.Error("the link contains the secret key")
		}
	}
}

// attachmentBody writes the request for an upload.
func attachmentBody(name, contentType string, size int) string {
	return fmt.Sprintf(`{"name":%s,"contentType":%q,"sizeBytes":%d}`, jsonOf(name), contentType, size)
}

// reserve asks for an upload of a text file as the owner of token.
func (s team) reserve(t *testing.T, token, itemID, name string, size, status int, code string) upload {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/attachments"), attachmentBody(name, "text/plain", size), token, status, code)
	return decoded[upload](t, b)
}

// confirm reports an upload as finished.
func (s team) confirm(t *testing.T, token, itemID, id string, status int, code string) attachment {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/attachments/"+id+"/confirmation"), "", token, status, code)
	return decoded[attachment](t, b)
}

// attached returns the files of a work item that the owner of token sees.
func (s team) attached(t *testing.T, token, itemID string) attachments {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+itemID+"/attachments"), "", token, 200, "")
	return decoded[attachments](t, b)
}

// put sends body to the link of u with its headers and returns the status of the store.
func (u upload) put(t *testing.T, body string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "PUT", u.URL, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range u.Headers {
		req.Header.Set(name, value)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if _, err := io.Copy(io.Discard, res.Body); err != nil {
		t.Fatal(err)
	}
	return res.StatusCode
}

// storedKeys lists the keys in the bucket that contain part.
func storedKeys(t *testing.T, store support.Storage, part string) []string {
	t.Helper()
	listed, err := store.Operator.ListObjectsV2(t.Context(), &s3.ListObjectsV2Input{Bucket: &store.Bucket})
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, object := range listed.Contents {
		if strings.Contains(*object.Key, part) {
			keys = append(keys, *object.Key)
		}
	}
	return keys
}

// objectKey returns the key that the link of u writes.
func (u upload) objectKey(t *testing.T, store support.Storage) string {
	t.Helper()
	link, err := url.Parse(u.URL)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(link.Path, "/"+store.Bucket+"/")
}

// place stores body under the key of u with the permanent keys, which nothing checks.
func (u upload) place(t *testing.T, store support.Storage, contentType, body string) {
	t.Helper()
	key := u.objectKey(t, store)
	if _, err := store.Operator.PutObject(t.Context(), &s3.PutObjectInput{Bucket: &store.Bucket, Key: &key, ContentType: &contentType, Body: strings.NewReader(body)}); err != nil {
		t.Fatal(err)
	}
}

// attach sends a text file of the owner of token and returns it.
func (s team) attach(t *testing.T, token, itemID, name, body string) attachment {
	t.Helper()
	u := s.reserve(t, token, itemID, name, len(body), 201, "")
	if status := u.put(t, body); status != 200 {
		t.Fatalf("the upload of %s = %d, want 200", name, status)
	}
	return s.confirm(t, token, itemID, u.ID, 200, "")
}

// requireAttached requires files with these names, the newest first.
func (s team) requireAttached(t *testing.T, token, itemID string, want ...string) {
	t.Helper()
	names := []string{}
	for _, a := range s.attached(t, token, itemID).Items {
		names = append(names, a.Name)
	}
	if !slices.Equal(names, append([]string{}, want...)) {
		t.Errorf("the files are %q, want %q", names, want)
	}
}

// requireAvailable requires what is left of the quota.
func (s team) requireAvailable(t *testing.T, itemID string, want int64) {
	t.Helper()
	got := s.attached(t, s.owner, itemID)
	if got.Limits == nil || got.Limits.AvailableBytes != want {
		t.Errorf("the limits are %+v, want %d bytes available", got.Limits, want)
	}
}

// testAttachedFile returns the link of its upload.
func testAttachedFile(t *testing.T, a identityAdmin, store support.Storage) string {
	s := a.newWorkplace(t, "attaching", "FILE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	events := a.state.CountEvents(t, "work_item.changed")
	reserved := s.reserve(t, s.owner, item.ID, " notes.txt ", 5, 201, "")
	if got := s.attached(t, s.owner, item.ID); len(got.Items) != 0 {
		t.Errorf("a pending file is listed: %+v", got.Items)
	}
	if status := reserved.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	if got := s.attached(t, s.owner, item.ID); len(got.Items) != 0 {
		t.Errorf("an unconfirmed file is listed: %+v", got.Items)
	}
	confirmed := s.confirm(t, s.owner, item.ID, reserved.ID, 200, "")
	listed := s.attached(t, s.owner, item.ID).Items
	if len(listed) != 1 {
		t.Fatalf("%d files are listed, want one", len(listed))
	}
	for _, got := range []attachment{confirmed, listed[0]} {
		if got.ID != reserved.ID || got.Name != "notes.txt" || got.ContentType != "text/plain" || got.SizeBytes != 5 ||
			got.CreatedBy == nil || *got.CreatedBy != (person{s.w.OwnerID, "attaching"}) || time.Since(got.CreatedAt).Abs() > time.Minute {
			t.Errorf("the file is %+v, want notes.txt with 5 bytes from its owner now", got)
		}
	}

	// A second confirmation adds nothing.
	if again := s.confirm(t, s.owner, item.ID, strings.ToUpper(reserved.ID), 200, ""); again.ID != confirmed.ID || !again.CreatedAt.Equal(confirmed.CreatedAt) {
		t.Errorf("the second confirmation answers %+v, want %+v", again, confirmed)
	}
	entries, _ := s.history(t, s.owner, item.ID, "limit=100")
	if len(entries) != 2 {
		t.Fatalf("the history has %d entries, want the creation and one file", len(entries))
	}
	if got, want := entries[0].describe(), `attached by attaching: attachments null to {"id":"`+reserved.ID+`","name":"notes.txt"}`; got != want || time.Since(entries[0].At).Abs() > time.Minute {
		t.Errorf("the entry reads %s at %s, want %s now", got, entries[0].At, want)
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+1 {
		t.Errorf("the file left %d events, want one", n-events)
	}
	if got := s.readItem(t, s.owner, item.ID); !got.UpdatedAt.Equal(item.UpdatedAt) {
		t.Errorf("the file changed the update of the work item to %s", got.UpdatedAt)
	}

	// The link still works, but it does not lead to the confirmed bytes.
	if status := reserved.put(t, "HELLO"); status != 200 {
		t.Fatalf("the second upload = %d, want 200", status)
	}
	s.confirm(t, s.owner, item.ID, reserved.ID, 200, "")
	kept := storedKeys(t, store, "files/"+s.w.ID+"/")
	if len(kept) != 1 {
		t.Fatalf("the storage holds %q, want one file", kept)
	}
	object, err := store.Operator.GetObject(t.Context(), &s3.GetObjectInput{Bucket: &store.Bucket, Key: &kept[0]})
	if err != nil {
		t.Fatal(err)
	}
	defer object.Body.Close()
	if body, err := io.ReadAll(object.Body); err != nil || string(body) != "hello" || *object.ContentType != "text/plain" {
		t.Errorf("the file holds %q of the type %s: %v, want hello as text", body, *object.ContentType, err)
	}

	// The newest comes first, and the name of its creator goes with the account.
	id, token := s.member(t, "attaching-leaver", s.roles(t)["Member"])
	s.attach(t, token, item.ID, "later.txt", "later")
	s.requireAttached(t, s.owner, item.ID, "later.txt", "notes.txt")
	apiHTTP(t, a.base, "DELETE", "users/"+id, "", a.token, 204, "")
	if got := s.attached(t, s.owner, item.ID).Items[0]; got.Name != "later.txt" || got.CreatedBy != nil {
		t.Errorf("without the account the file is %+v, want it without a creator", got)
	}
	return reserved.URL
}

func testRefusedBytes(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "attach-checking", "BYTE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	late := s.reserve(t, s.owner, item.ID, "late.txt", 5, 201, "")
	s.confirm(t, s.owner, item.ID, late.ID, 409, "ATTACHMENT_NOT_UPLOADED")

	// The store refuses what the link does not name.
	if status := late.put(t, "longer than five"); status != 403 {
		t.Errorf("an upload of another size = %d, want 403", status)
	}
	other := late
	other.Headers = map[string]string{"Content-Type": "text/html"}
	if status := other.put(t, "hello"); status != 403 {
		t.Errorf("an upload of another type = %d, want 403", status)
	}
	s.confirm(t, s.owner, item.ID, late.ID, 409, "ATTACHMENT_NOT_UPLOADED")
	s.requireAvailable(t, item.ID, 2097147)
	if status := late.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	s.confirm(t, s.owner, item.ID, late.ID, 200, "")

	// The confirmation does not rely on that.
	for name, sent := range map[string]struct{ contentType, body string }{
		"short.txt": {"text/plain", "hell"}, "long.txt": {"text/plain", "hello!"}, "page.txt": {"text/html", "hello"},
	} {
		u := s.reserve(t, s.owner, item.ID, name, 5, 201, "")
		s.requireAvailable(t, item.ID, 2097142)
		u.place(t, store, sent.contentType, sent.body)
		s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_MISMATCH")
		s.requireAvailable(t, item.ID, 2097147)
		u.place(t, store, "text/plain", "hello")
		s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")
	}
	s.requireAttached(t, s.owner, item.ID, "late.txt")
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 2 {
		t.Errorf("the history has %d entries, want the creation and one file", len(entries))
	}
}

func testForeignUploads(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "attach-binding", "HERE"), a.newWorkplace(t, "attach-binding-elsewhere", "ELSE")
	a.state.AddMember(t, foreign.w.ID, s.w.OwnerID)
	foreign.assign(t, foreign.w.ID, s.w.OwnerID, foreign.roles(t)["Admin"])
	item, other, outside := s.newItem(t, s.list.ID, "Here", ""), s.newItem(t, s.list.ID, "There", ""), foreign.newItem(t, foreign.list.ID, "Outside", "")
	_, member := s.member(t, "attach-binding-member", s.roles(t)["Admin"])
	u := s.reserve(t, s.owner, item.ID, "mine.txt", 5, 201, "")
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	s.confirm(t, member, item.ID, u.ID, 404, "NOT_FOUND")
	s.confirm(t, s.owner, other.ID, u.ID, 404, "NOT_FOUND")
	s.confirm(t, s.owner, item.ID, unknownID, 404, "NOT_FOUND")
	foreign.confirm(t, s.owner, item.ID, u.ID, 404, "NOT_FOUND")
	foreign.confirm(t, s.owner, outside.ID, u.ID, 404, "NOT_FOUND")
	foreign.reserve(t, s.owner, item.ID, "mine.txt", 5, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", foreign.path("work-items/"+item.ID+"/attachments"), "", s.owner, 404, "NOT_FOUND")
	s.confirm(t, s.owner, item.ID, u.ID, 200, "")
	s.confirm(t, member, item.ID, u.ID, 404, "NOT_FOUND")
	s.requireAttached(t, member, item.ID, "mine.txt")
	s.requireAttached(t, s.owner, other.ID)
	foreign.requireAttached(t, s.owner, outside.ID)
}

func testAttachmentRaces(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "attach-racing", "RACE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	path := "work-items/" + item.ID + "/attachments"
	u := s.reserve(t, s.owner, item.ID, "once.txt", 5, 201, "")
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	events := a.state.CountEvents(t, "work_item.changed")
	confirming := sent{"POST", path + "/" + u.ID + "/confirmation", ""}
	if got := s.race(t, [2]sent{confirming, confirming}); got != [2]int{200, 200} {
		t.Errorf("two confirmations = %v, want 200 twice", got)
	}
	s.requireAttached(t, s.owner, item.ID, "once.txt")
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 2 {
		t.Errorf("the history has %d entries, want the creation and one file", len(entries))
	}
	if n := a.state.CountEvents(t, "work_item.changed"); n != events+1 {
		t.Errorf("the confirmations left %d events, want one", n-events)
	}
	// Neither the upload nor the copy of the slower one stays.
	if kept := storedKeys(t, store, "files/"+s.w.ID+"/"); len(kept) != 1 {
		t.Errorf("the storage holds the files %q, want one", kept)
	}
	if left := storedKeys(t, store, u.objectKey(t, store)); len(left) != 0 {
		t.Errorf("the storage still holds the upload %q", left)
	}

	// 2 MB less 5 bytes leave room for one of these.
	taking := sent{"POST", path, attachmentBody("big.txt", "text/plain", 1048576)}
	if got := s.race(t, [2]sent{taking, taking}); got != [2]int{201, 409} {
		t.Errorf("two uploads with room for one = %v, want 201 and 409", got)
	}
	s.requireAvailable(t, item.ID, 1048571)
	s.reserve(t, s.owner, item.ID, "big.txt", 1048572, 409, "ATTACHMENT_QUOTA_EXCEEDED")
	s.reserve(t, s.owner, item.ID, "rest.txt", 1048571, 201, "")
	s.requireAvailable(t, item.ID, 0)
	s.reserve(t, s.owner, item.ID, "byte.txt", 1, 409, "ATTACHMENT_QUOTA_EXCEEDED")
	next := a.newWorkplace(t, "attach-racing-elsewhere", "NEXT")
	next.requireAvailable(t, next.newItem(t, next.list.ID, "Free", "").ID, 2097152)
}

func testAttachmentLimits(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "attach-limiting", "MOST")
	item := s.newItem(t, s.list.ID, "Ship", "")
	got := s.attached(t, s.owner, item.ID)
	if !got.CanAdd || got.Limits == nil || got.Limits.MaxFileBytes != 1048576 || got.Limits.AvailableBytes != 2097152 || !slices.Equal(got.Limits.AllowedTypes, []string{"text/plain", "image/png"}) {
		t.Errorf("the limits are %+v, want text and PNG up to 1 MB with 2 MB available", got)
	}
	s.reserve(t, s.owner, item.ID, "big.txt", 1048577, 400, "ATTACHMENT_TOO_LARGE")
	ask := func(body string, status int, code string) []byte {
		t.Helper()
		b, _ := apiHTTP(t, a.base, "POST", s.path("work-items/"+item.ID+"/attachments"), body, s.owner, status, code)
		return b
	}
	for _, contentType := range []string{"text/html", "text/*", "text/plain; charset=utf-8", "text"} {
		ask(attachmentBody("page", contentType, 5), 400, "ATTACHMENT_TYPE_NOT_ALLOWED")
	}
	requireFields(t, ask(attachmentBody("  ", "", 0), 400, "VALIDATION_FAILED"), "contentType", "name", "sizeBytes")
	requireFields(t, ask(attachmentBody("a\x00b", "text/plain", 5), 400, "VALIDATION_FAILED"), "name")
	requireFields(t, ask(attachmentBody(strings.Repeat("é", 256), "text/plain", 5), 400, "VALIDATION_FAILED"), "name")
	s.requireAvailable(t, item.ID, 2097152)

	image := decoded[upload](t, ask(attachmentBody(strings.Repeat("é", 255), "Image/PNG", 5), 201, ""))
	if len(image.Headers) != 1 || image.Headers["Content-Type"] != "image/png" {
		t.Errorf("the headers are %v, want the type alone", image.Headers)
	}
	if left := time.Until(image.ExpiresAt); left < 59*time.Minute || left > time.Hour {
		t.Errorf("the reservation ends in %s, want an hour", left)
	}
	if left := time.Until(image.LinkExpiresAt); left < 4*time.Minute || left > 5*time.Minute {
		t.Errorf("the link ends in %s, want five minutes", left)
	}
	for i := range 199 {
		s.reserve(t, s.owner, item.ID, fmt.Sprintf("%d.txt", i), 1, 201, "")
	}
	s.reserve(t, s.owner, item.ID, "more.txt", 1, 409, "ATTACHMENT_LIMIT")
	other := s.newItem(t, s.list.ID, "Other", "")
	s.requireAvailable(t, other.ID, 2096948)

	// The bytes of a purged work item count as long as they are there.
	s.attach(t, s.owner, other.ID, "purged.txt", "hello")
	s.purge(t, s.owner, s.discard(t, s.owner, "work_item", other.ID), 204, "")
	s.requireAvailable(t, item.ID, 2096943)
}

func testAttachmentRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "attach-rights", "RITE")
	roles := s.roles(t)
	id, token := s.member(t, "attach-author", s.role(t, "Author", append(all("folder.view", "work_item.view", "work_item.create"),
		roleGrant{Permission: "attachment.create", Condition: "CREATED_BY_ME"})...))
	other := s.newItem(t, s.list.ID, "Other", "")
	own, _ := s.addItem(t, token, s.list.ID, "Own", "", 201, "")
	s.attach(t, s.owner, other.ID, "theirs.txt", "hello")
	if got := s.attached(t, token, other.ID); got.CanAdd || got.Limits != nil || len(got.Items) != 1 {
		t.Errorf("a reader sees %+v, want one file and no limits", got)
	}
	seen := a.audited(t)
	s.reserve(t, token, other.ID, "no.txt", 5, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.attach", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+other.ID+`"}`)
	apiHTTP(t, a.base, "GET", s.path("work-items/"+other.ID+"/attachments"), "", a.token, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+other.ID+"/attachments"), "", "", 401, "AUTH_UNAUTHENTICATED")

	// The right counts at the confirmation too, and again for a complete file.
	u := s.reserve(t, token, own.ID, "mine.txt", 5, 201, "")
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	author := s.roles(t)["Author"]
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{roles["Guest"]}, []workspaceRole{author}, 200, "")
	seen = a.audited(t)
	s.confirm(t, token, own.ID, u.ID, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.attach", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+own.ID+`", "attachment_id": "`+u.ID+`"}`)
	s.requireAttached(t, s.owner, own.ID)

	// Without a view there is no work item, whatever else the member may do.
	blind := s.role(t, "Blind", all("folder.view", "attachment.create")...)
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{blind}, []workspaceRole{roles["Guest"]}, 200, "")
	s.confirm(t, token, own.ID, u.ID, 404, "NOT_FOUND")
	s.reserve(t, token, own.ID, "no.txt", 5, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+own.ID+"/attachments"), "", token, 404, "NOT_FOUND")
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{author}, []workspaceRole{blind}, 200, "")
	s.confirm(t, token, own.ID, u.ID, 200, "")
	s.requireAttached(t, token, own.ID, "mine.txt")

	// A reader of the work item alone still learns from the history which file came.
	_, reader := s.member(t, "attach-reader", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	entries, _ := s.history(t, reader, own.ID, "limit=1")
	if got, want := entries[0].describe(), `attached by attach-author: attachments null to {"id":"`+u.ID+`","name":"mine.txt"}`; got != want {
		t.Errorf("the entry reads %s, want %s", got, want)
	}
}

func testArchivedAttachments(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "attach-shelving", "ASIDE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	s.attach(t, s.owner, item.ID, "kept.txt", "hello")
	u := s.reserve(t, s.owner, item.ID, "open.txt", 5, 201, "")
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	requireReadOnly := func(code string) {
		t.Helper()
		s.reserve(t, s.owner, item.ID, "no.txt", 5, 409, code)
		s.confirm(t, s.owner, item.ID, u.ID, 409, code)
		if got := s.attached(t, s.owner, item.ID); got.CanAdd || got.Limits != nil || len(got.Items) != 1 {
			t.Errorf("with %s the files are %+v, want one and no way to add", code, got)
		}
	}
	shelved, _ := s.shelve(t, s.owner, item, true, 200, "")
	requireReadOnly("WORK_ITEM_ARCHIVED")
	s.shelve(t, s.owner, shelved, false, 200, "")
	aside := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	requireReadOnly("PROJECT_ARCHIVED")
	s.archive(t, s.owner, aside, false, 200, "")

	deletion := s.discard(t, s.owner, "work_item", item.ID)
	s.confirm(t, s.owner, item.ID, u.ID, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("work-items/"+item.ID+"/attachments"), "", s.owner, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireAttached(t, s.owner, item.ID, "kept.txt")
	s.confirm(t, s.owner, item.ID, u.ID, 200, "")
	s.requireAttached(t, s.owner, item.ID, "open.txt", "kept.txt")
}

// testFailedConfirmation lets the database fail a confirmation after its first statements.
func testFailedConfirmation(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "attach-failing", "FAIL")
	item := s.newItem(t, s.list.ID, "Ship", "")
	u := s.reserve(t, s.owner, item.ID, "again.txt", 5, 201, "")
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	before := s.itemState(t, item.ID)
	for _, table := range []string{"work_item_activities", "outbox_events"} {
		repair := a.state.FailRows(t, "INSERT", table)
		s.confirm(t, s.owner, item.ID, u.ID, 500, "INTERNAL_ERROR")
		repair()
		s.requireAttached(t, s.owner, item.ID)
	}
	if s.itemState(t, item.ID) != before {
		t.Error("the failures changed the history")
	}
	s.confirm(t, s.owner, item.ID, u.ID, 200, "")
	s.requireAttached(t, s.owner, item.ID, "again.txt")

	repair := a.state.FailRows(t, "INSERT", "work_item_attachments")
	s.reserve(t, s.owner, item.ID, "lost.txt", 100, 500, "INTERNAL_ERROR")
	repair()
	s.requireAvailable(t, item.ID, 2097147)
}

func testExpiredUpload(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"STORAGE_WORKSPACE_QUOTA_MB=1", "STORAGE_UPLOAD_EXPIRY=2s"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "attach-expiring", "LATE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	size := 1048576
	u := s.reserve(t, s.owner, item.ID, "late.txt", size, 201, "")
	if u.LinkExpiresAt.After(u.ExpiresAt) {
		t.Errorf("the link ends at %s, after the reservation at %s", u.LinkExpiresAt, u.ExpiresAt)
	}
	if status := u.put(t, strings.Repeat("x", size)); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	time.Sleep(time.Until(u.ExpiresAt))
	s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")
	s.requireAttached(t, s.owner, item.ID)
	s.requireAvailable(t, item.ID, 1048576)
	// Its room is free for the next one, which counts for good.
	next := s.reserve(t, s.owner, item.ID, "next.txt", size, 201, "")
	if status := next.put(t, strings.Repeat("y", size)); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	s.confirm(t, s.owner, item.ID, next.ID, 200, "")
	time.Sleep(time.Until(next.ExpiresAt))
	s.requireAvailable(t, item.ID, 0)
	s.confirm(t, s.owner, item.ID, next.ID, 200, "")
}

func testWithoutStorage(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"STORAGE_ACCESS_KEY=", "STORAGE_SECRET_KEY="}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "attach-nowhere", "NONE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	if got := s.attached(t, s.owner, item.ID); len(got.Items) != 0 || got.Limits != nil {
		t.Errorf("the files are %+v, want none and no limits", got)
	}
	s.reserve(t, s.owner, item.ID, "no.txt", 5, 503, "SERVICE_UNAVAILABLE")
	s.confirm(t, s.owner, item.ID, unknownID, 503, "SERVICE_UNAVAILABLE")
}

// testStorageOutage returns the link of its upload.
func testStorageOutage(t *testing.T, a identityAdmin, store support.Storage) string {
	s := a.newWorkplace(t, "attach-outage", "DOWN")
	item := s.newItem(t, s.list.ID, "Ship", "")
	u := s.reserve(t, s.owner, item.ID, "wait.txt", 5, 201, "")
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	if err := store.Container.Stop(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	s.confirm(t, s.owner, item.ID, u.ID, 503, "SERVICE_UNAVAILABLE")
	s.requireAttached(t, s.owner, item.ID)
	s.requireAvailable(t, item.ID, 2097147)
	return u.URL
}
