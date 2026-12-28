package migration_test

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

// testAttachmentTransfers interrupts, repeats and cancels uploads to a real object store and
// reads the files again.
func testAttachmentTransfers(t *testing.T) {
	store := startStorage(t)
	small := append([]string{"LOG_LEVEL=debug", "STORAGE_WORKSPACE_QUOTA_MB=2"}, generousLimits...)
	addr, _, stop := startServer(t, small...)
	a := newRoleAdmin(t, addr)
	var links []string
	t.Run("an interrupted upload", func(t *testing.T) { links = append(links, testInterruptedUpload(t, a)...) })
	t.Run("a cancelled upload", func(t *testing.T) { testCancelledUpload(t, a, store) })
	t.Run("cancellation races", func(t *testing.T) { testCancellationRaces(t, a, store) })
	t.Run("lost rights", func(t *testing.T) { testUploadsWithoutRights(t, a) })
	t.Run("uploads of others", func(t *testing.T) { testUploadsOfOthers(t, a) })
	t.Run("the same bytes", func(t *testing.T) { links = append(links, testDownloadedBytes(t, a)) })
	t.Run("names of files", func(t *testing.T) { testDownloadedNames(t, a) })
	t.Run("who may download", func(t *testing.T) { testDownloadRights(t, a) })
	t.Run("the end of a reservation", testReservationEnd)
	t.Run("the end of a download link", func(t *testing.T) { links = append(links, testDownloadEnd(t, a)) })
	requireNoLinks(t, stop(), store, links)
}

// requireNoLinks requires logs without the keys of the store and without what makes links work.
func requireNoLinks(t *testing.T, logs string, store support.Storage, links []string) {
	t.Helper()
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

// relink asks for another link for an upload.
func (s team) relink(t *testing.T, token, itemID, id string, status int, code string) upload {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/attachments/"+id+"/upload-link"), "", token, status, code)
	return decoded[upload](t, b)
}

// download is a link for the bytes of a file.
type download struct {
	URL       string
	ExpiresAt time.Time
}

// downloadLink asks for a link for the bytes of a file.
func (s team) downloadLink(t *testing.T, token, itemID, id string, status int, code string) download {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "POST", s.path("work-items/"+itemID+"/attachments/"+id+"/download-link"), "", token, status, code)
	return decoded[download](t, b)
}

// get follows the link and returns the answer of the store with its body.
func (d download) get(t *testing.T) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "GET", d.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(body)
}

// requireDownload requires that the owner of token downloads body.
func (s team) requireDownload(t *testing.T, token, itemID, id, body string) {
	t.Helper()
	if res, got := s.downloadLink(t, token, itemID, id, 200, "").get(t); res.StatusCode != 200 || got != body {
		t.Errorf("the download = %d with %d bytes, want 200 with the %d that were sent", res.StatusCode, len(got), len(body))
	}
}

// cancel ends an upload.
func (s team) cancel(t *testing.T, token, itemID, id string, status int, code string) {
	t.Helper()
	apiHTTP(t, s.base, "DELETE", s.path("work-items/"+itemID+"/attachments/"+id), "", token, status, code)
}

// begin sends the head of the upload with a body of size bytes, of which only sent arrives
// for now.
func (u upload) begin(t *testing.T, size, sent string) net.Conn {
	t.Helper()
	link, err := url.Parse(u.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", link.Host)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	head := "PUT " + link.RequestURI() + " HTTP/1.1\r\nHost: " + link.Host + "\r\nConnection: close\r\nContent-Type: text/plain\r\nContent-Length: " + size + "\r\n\r\n"
	if _, err := io.WriteString(conn, head+sent); err != nil {
		t.Fatal(err)
	}
	return conn
}

// testInterruptedUpload returns the links of its upload.
func testInterruptedUpload(t *testing.T, a identityAdmin) []string {
	s := a.newWorkplace(t, "retrying", "TRY")
	item := s.newItem(t, s.list.ID, "Ship", "")
	first := s.reserve(t, s.owner, item.ID, "notes.txt", 5, 201, "")
	first.begin(t, "5", "he").Close()
	s.confirm(t, s.owner, item.ID, first.ID, 409, "ATTACHMENT_NOT_UPLOADED")

	b, header := s.sendForHeader(t, "work-items/"+item.ID+"/attachments/"+strings.ToUpper(first.ID)+"/upload-link")
	second := decoded[upload](t, b)
	if second.ID != first.ID || !second.ExpiresAt.Equal(first.ExpiresAt) || len(second.Headers) != 1 || second.Headers["Content-Type"] != "text/plain" {
		t.Errorf("the second link belongs to %+v, want the reservation %+v", second, first)
	}
	if left := time.Until(second.LinkExpiresAt); left < 4*time.Minute || left > 5*time.Minute {
		t.Errorf("the second link ends in %s, want five minutes", left)
	}
	if got := header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	s.requireAvailable(t, item.ID, 2097147)
	if status := second.put(t, "hello"); status != 200 {
		t.Fatalf("the second upload = %d, want 200", status)
	}
	s.confirm(t, s.owner, item.ID, second.ID, 200, "")
	s.confirm(t, s.owner, item.ID, second.ID, 200, "")
	s.requireAttached(t, s.owner, item.ID, "notes.txt")
	s.requireAvailable(t, item.ID, 2097147)
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 2 {
		t.Errorf("the history has %d entries, want the creation and one file", len(entries))
	}
	s.relink(t, s.owner, item.ID, first.ID, 409, "ATTACHMENT_COMPLETE")
	return []string{first.URL, second.URL}
}

// sendForHeader sends a POST request of the owner that must answer 200, and returns the
// header of the answer too.
func (s team) sendForHeader(t *testing.T, path string) ([]byte, http.Header) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), "POST", s.base+"/api/v1/"+s.path(path), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+s.owner)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("POST %s = %d %s: %v, want 200", path, res.StatusCode, b, err)
	}
	return b, res.Header
}

// testReservationEnd uses links of a few seconds, because they end with the reservation.
func testReservationEnd(t *testing.T) {
	addr, _, _ := startServer(t, append([]string{"STORAGE_UPLOAD_EXPIRY=3s"}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "retrying-late", "LAST")
	item := s.newItem(t, s.list.ID, "Ship", "")
	u := s.reserve(t, s.owner, item.ID, "late.txt", 5, 201, "")
	slow := u.begin(t, "5", "he")

	// Links are there until less than a second is left, which none can express.
	path := s.path("work-items/" + item.ID + "/attachments/" + u.ID + "/upload-link")
	given := 0
	for {
		status, answer, err := sendHTTP(t.Context(), s.base, "POST", path, "", s.owner)
		if err != nil {
			t.Fatal(err)
		}
		if status != 200 {
			var failure struct{ ErrorCode string }
			if err := json.Unmarshal(answer, &failure); err != nil || status != 409 || failure.ErrorCode != "ATTACHMENT_EXPIRED" {
				t.Errorf("the first refusal = %d %s, want 409 ATTACHMENT_EXPIRED", status, answer)
			}
			break
		}
		given++
		if again := decoded[upload](t, answer); again.LinkExpiresAt.After(u.ExpiresAt) || !again.ExpiresAt.Equal(u.ExpiresAt) {
			t.Fatalf("a link until %s for a reservation until %s, want neither after %s", again.LinkExpiresAt, again.ExpiresAt, u.ExpiresAt)
		}
	}
	if given == 0 {
		t.Error("the reservation gave no second link")
	}

	// The link works for a transfer that began in time, and for no other.
	time.Sleep(time.Until(u.ExpiresAt.Add(time.Second)))
	if status := u.put(t, "hello"); status != 403 {
		t.Errorf("an upload after the end of the link = %d, want 403", status)
	}
	if _, err := io.WriteString(slow, "llo"); err != nil {
		t.Fatal(err)
	}
	if answer, err := io.ReadAll(slow); err != nil || !strings.HasPrefix(string(answer), "HTTP/1.1 200 ") {
		t.Errorf("the slow upload = %q: %v, want 200", answer, err)
	}
	s.relink(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")
	s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")
}

func testCancelledUpload(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "cancelling", "STOP")
	item := s.newItem(t, s.list.ID, "Ship", "")
	kept := s.attach(t, s.owner, item.ID, "kept.txt", "hello")
	u := s.reserve(t, s.owner, item.ID, "big.txt", 2097147, 201, "")
	s.requireAvailable(t, item.ID, 0)
	s.cancel(t, s.owner, item.ID, strings.ToUpper(u.ID), 204, "")
	s.requireAvailable(t, item.ID, 2097147)
	s.cancel(t, s.owner, item.ID, u.ID, 204, "")
	s.relink(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")
	u.place(t, store, "text/plain", strings.Repeat("x", 2097147))
	s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_EXPIRED")

	// Its room is free, and a complete file is not an upload any more.
	next := s.reserve(t, s.owner, item.ID, "next.txt", 2097147, 201, "")
	s.cancel(t, s.owner, item.ID, kept.ID, 409, "ATTACHMENT_COMPLETE")
	s.cancel(t, s.owner, item.ID, next.ID, 204, "")
	s.requireAttached(t, s.owner, item.ID, "kept.txt")
	if files := storedKeys(t, store, "files/"+s.w.ID+"/"); len(files) != 1 {
		t.Errorf("the storage holds the files %q, want one", files)
	}
	if entries, _ := s.history(t, s.owner, item.ID, "limit=100"); len(entries) != 2 {
		t.Errorf("the history has %d entries, want the creation and one file", len(entries))
	}
}

// testCancellationRaces confirms and cancels one upload at the same time, in both orders.
func testCancellationRaces(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "cancel-racing", "BOTH")
	item := s.newItem(t, s.list.ID, "Ship", "")
	uploaded := func(name string) (confirming, cancelling sent) {
		u := s.reserve(t, s.owner, item.ID, name, 5, 201, "")
		if status := u.put(t, "hello"); status != 200 {
			t.Fatalf("the upload = %d, want 200", status)
		}
		path := "work-items/" + item.ID + "/attachments/" + u.ID
		return sent{"POST", path + "/confirmation", ""}, sent{"DELETE", path, ""}
	}
	confirming, cancelling := uploaded("confirmed.txt")
	if got := s.race(t, [2]sent{confirming, cancelling}); got != [2]int{200, 409} {
		t.Errorf("a confirmation before a cancellation = %v, want 200 and 409", got)
	}
	s.requireAvailable(t, item.ID, 2097147)
	confirming, cancelling = uploaded("cancelled.txt")
	if got := s.race(t, [2]sent{cancelling, confirming}); got != [2]int{204, 409} {
		t.Errorf("a cancellation before a confirmation = %v, want 204 and 409", got)
	}
	s.requireAttached(t, s.owner, item.ID, "confirmed.txt")
	s.requireAvailable(t, item.ID, 2097147)
	// The copy that the slower confirmation made is gone.
	if files := storedKeys(t, store, "files/"+s.w.ID+"/"); len(files) != 1 {
		t.Errorf("the storage holds the files %q, want one", files)
	}
}

func testUploadsWithoutRights(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "retry-rights", "MAY")
	roles := s.roles(t)
	id, token := s.member(t, "retry-author", roles["Member"])
	item := s.newItem(t, s.list.ID, "Ship", "")
	first, second := s.reserve(t, token, item.ID, "first.txt", 5, 201, ""), s.reserve(t, token, item.ID, "second.txt", 5, 201, "")
	s.requireAvailable(t, item.ID, 2097142)

	// Whoever may only read gets no link, but gives the room back.
	reader := s.role(t, "Reader", all("folder.view", "work_item.view")...)
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{reader}, []workspaceRole{roles["Member"]}, 200, "")
	seen := a.audited(t)
	s.relink(t, token, item.ID, first.ID, 403, "AUTH_FORBIDDEN")
	requireAudit(t, a, seen, "work_item.attach", "failure AUTH_FORBIDDEN "+s.w.ID+` {"item_id": "`+item.ID+`", "attachment_id": "`+first.ID+`"}`)
	s.cancel(t, token, item.ID, first.ID, 204, "")
	s.requireAvailable(t, item.ID, 2097147)

	// Without a view there is no work item, whatever else the member may do.
	blind := s.role(t, "Blind", all("folder.view", "attachment.create")...)
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{blind}, []workspaceRole{reader}, 200, "")
	s.relink(t, token, item.ID, second.ID, 404, "NOT_FOUND")
	s.cancel(t, token, item.ID, second.ID, 404, "NOT_FOUND")
	s.requireAvailable(t, item.ID, 2097147)

	// Work that is set aside takes no file, but lets go of one.
	s.replace(t, s.owner, s.w.ID, id, []workspaceRole{roles["Member"]}, []workspaceRole{blind}, 200, "")
	shelved, _ := s.shelve(t, s.owner, item, true, 200, "")
	s.relink(t, token, item.ID, second.ID, 409, "WORK_ITEM_ARCHIVED")
	s.cancel(t, token, item.ID, second.ID, 204, "")
	s.shelve(t, s.owner, shelved, false, 200, "")
	s.requireAvailable(t, item.ID, 2097152)
	third := s.reserve(t, token, item.ID, "third.txt", 5, 201, "")
	aside := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.relink(t, token, item.ID, third.ID, 409, "PROJECT_ARCHIVED")
	s.cancel(t, token, item.ID, third.ID, 204, "")
	s.archive(t, s.owner, aside, false, 200, "")
	s.requireAvailable(t, item.ID, 2097152)

	fourth := s.reserve(t, token, item.ID, "fourth.txt", 5, 201, "")
	s.discard(t, s.owner, "work_item", item.ID)
	s.relink(t, token, item.ID, fourth.ID, 404, "NOT_FOUND")
	s.cancel(t, token, item.ID, fourth.ID, 404, "NOT_FOUND")
}

// testUploadsOfOthers names one upload in every way that does not lead to it.
func testUploadsOfOthers(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "retry-binding", "HERS"), a.newWorkplace(t, "retry-binding-elsewhere", "ELSW")
	a.state.AddMember(t, foreign.w.ID, s.w.OwnerID)
	foreign.assign(t, foreign.w.ID, s.w.OwnerID, foreign.roles(t)["Admin"])
	item, other, outside := s.newItem(t, s.list.ID, "Here", ""), s.newItem(t, s.list.ID, "There", ""), foreign.newItem(t, foreign.list.ID, "Outside", "")
	_, member := s.member(t, "retry-binding-member", s.roles(t)["Admin"])
	u := s.reserve(t, s.owner, item.ID, "mine.txt", 5, 201, "")
	for name, attempt := range map[string]struct {
		in              team
		token, item, id string
	}{
		"another user":                   {s.team, member, item.ID, u.ID},
		"another work item":              {s.team, s.owner, other.ID, u.ID},
		"an unknown upload":              {s.team, s.owner, item.ID, unknownID},
		"another workspace":              {foreign.team, s.owner, item.ID, u.ID},
		"a work item of that workspace":  {foreign.team, s.owner, outside.ID, u.ID},
		"somebody outside the workspace": {s.team, foreign.owner, item.ID, u.ID},
	} {
		t.Run(name, func(t *testing.T) {
			attempt.in.relink(t, attempt.token, attempt.item, attempt.id, 404, "NOT_FOUND")
			attempt.in.cancel(t, attempt.token, attempt.item, attempt.id, 404, "NOT_FOUND")
		})
	}
	s.requireAvailable(t, item.ID, 2097147)
	if status := u.put(t, "hello"); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	s.confirm(t, s.owner, item.ID, u.ID, 200, "")
}

// everyByte holds each value of a byte, so that a conversion to text is noticed.
func everyByte() string {
	b := make([]byte, 100_000)
	for i := range b {
		b[i] = byte(i)
	}
	return string(b)
}

// testDownloadedBytes returns one of its links.
func testDownloadedBytes(t *testing.T, a identityAdmin) string {
	s := a.newWorkplace(t, "downloading", "BACK")
	item := s.newItem(t, s.list.ID, "Ship", "")
	body := everyByte()
	u := s.reserve(t, s.owner, item.ID, "bytes.txt", len(body), 201, "")
	s.downloadLink(t, s.owner, item.ID, u.ID, 404, "NOT_FOUND")
	u.begin(t, "100000", body[:50_000]).Close()
	s.confirm(t, s.owner, item.ID, u.ID, 409, "ATTACHMENT_NOT_UPLOADED")
	if status := s.relink(t, s.owner, item.ID, u.ID, 200, "").put(t, body); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	// Bytes without a confirmation are not a file yet.
	s.downloadLink(t, s.owner, item.ID, u.ID, 404, "NOT_FOUND")
	s.confirm(t, s.owner, item.ID, u.ID, 200, "")
	// The link of the upload still works, but changes nothing.
	if status := u.put(t, strings.Repeat("x", 100_000)); status != 200 {
		t.Fatalf("the late upload = %d, want 200", status)
	}
	s.confirm(t, s.owner, item.ID, u.ID, 200, "")
	s.requireDownload(t, s.owner, item.ID, strings.ToUpper(u.ID), body)

	issued := time.Now()
	b, header := s.sendForHeader(t, "work-items/"+item.ID+"/attachments/"+u.ID+"/download-link")
	if got := header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control of the link = %q, want no-store", got)
	}
	link := decoded[download](t, b)
	if left := link.ExpiresAt.Sub(issued); left < 55*time.Second || left > 61*time.Second {
		t.Errorf("the link ends %s after the request, want 60 seconds", left)
	}
	signed, err := url.Parse(link.URL)
	if err != nil {
		t.Fatal(err)
	}
	if got := signed.Query().Get("X-Amz-Expires"); got != "60" {
		t.Errorf("X-Amz-Expires = %q, want 60", got)
	}
	res, got := link.get(t)
	if res.StatusCode != 200 || got != body {
		t.Errorf("the download = %d with %d bytes, want 200 with the 100000 that were sent", res.StatusCode, len(got))
	}
	for name, want := range map[string]string{"Content-Type": "text/plain", "Cache-Control": "private, no-store",
		"Content-Disposition": `attachment; filename="bytes.txt"; filename*=UTF-8''bytes.txt`} {
		if value := res.Header.Get(name); value != want {
			t.Errorf("%s of the file = %q, want %q", name, value, want)
		}
	}

	// The link opens this file alone, and nothing opens without one.
	for name, address := range map[string]string{
		"without a signature": strings.Split(link.URL, "?")[0],
		"with another key":    strings.Replace(link.URL, "?", "x?", 1),
		"with another name":   strings.Replace(link.URL, "bytes.txt", "other.txt", 1),
	} {
		if res, _ := (download{URL: address}).get(t); res.StatusCode != 403 {
			t.Errorf("a download %s = %d, want 403", name, res.StatusCode)
		}
	}
	return link.URL
}

func testDownloadedNames(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "download-names", "NAME")
	item := s.newItem(t, s.list.ID, "Ship", "")
	for name, want := range map[string]string{
		`a "b" \c.txt`:      `attachment; filename="a _b_ _c.txt"; filename*=UTF-8''a%20%22b%22%20%5Cc.txt`,
		"100%20 sure.txt":   `attachment; filename="100_20 sure.txt"; filename*=UTF-8''100%2520%20sure.txt`,
		"Übersicht 日本.txt":  `attachment; filename="_bersicht __.txt"; filename*=UTF-8''%C3%9Cbersicht%20%E6%97%A5%E6%9C%AC.txt`,
		"it's; x=1, (2).md": `attachment; filename="it's; x=1, (2).md"; filename*=UTF-8''it%27s%3B%20x%3D1%2C%20%282%29.md`,
		// The longest that a link has to carry.
		strings.Repeat("😀", 255): `attachment; filename="` + strings.Repeat("_", 255) + `"; filename*=UTF-8''` + strings.Repeat("%F0%9F%98%80", 255),
	} {
		file := s.attach(t, s.owner, item.ID, name, "hello")
		res, body := s.downloadLink(t, s.owner, item.ID, file.ID, 200, "").get(t)
		if got := res.Header.Get("Content-Disposition"); res.StatusCode != 200 || body != "hello" || got != want {
			t.Errorf("the download of %s = %d %q as %s, want hello as %s", name, res.StatusCode, body, got, want)
		}
	}
}

func testDownloadRights(t *testing.T, a identityAdmin) {
	s, foreign := a.newWorkplace(t, "download-rights", "READ"), a.newWorkplace(t, "download-rights-elsewhere", "FAR")
	a.state.AddMember(t, foreign.w.ID, s.w.OwnerID)
	foreign.assign(t, foreign.w.ID, s.w.OwnerID, foreign.roles(t)["Admin"])
	item, other, outside := s.newItem(t, s.list.ID, "Here", ""), s.newItem(t, s.list.ID, "There", ""), foreign.newItem(t, foreign.list.ID, "Outside", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	_, reader := s.member(t, "download-reader", s.role(t, "Reader", all("folder.view", "work_item.view")...))
	s.requireDownload(t, reader, item.ID, file.ID, "hello")

	s.downloadLink(t, s.owner, other.ID, file.ID, 404, "NOT_FOUND")
	s.downloadLink(t, s.owner, item.ID, unknownID, 404, "NOT_FOUND")
	foreign.downloadLink(t, s.owner, item.ID, file.ID, 404, "NOT_FOUND")
	foreign.downloadLink(t, s.owner, outside.ID, file.ID, 404, "NOT_FOUND")
	s.downloadLink(t, foreign.owner, item.ID, file.ID, 404, "NOT_FOUND")
	s.downloadLink(t, a.token, item.ID, file.ID, 403, "AUTH_FORBIDDEN")
	s.downloadLink(t, "", item.ID, file.ID, 401, "AUTH_UNAUTHENTICATED")

	// Work that is set aside keeps its files readable, but not in the Trash.
	s.shelve(t, s.owner, item, true, 200, "")
	s.requireDownload(t, reader, item.ID, file.ID, "hello")
	aside := s.archive(t, s.owner, s.refreshed(t, s.project), true, 200, "")
	s.requireDownload(t, reader, item.ID, file.ID, "hello")
	s.archive(t, s.owner, aside, false, 200, "")
	deletion := s.discard(t, s.owner, "work_item", item.ID)
	s.downloadLink(t, s.owner, item.ID, file.ID, 404, "NOT_FOUND")
	s.restore(t, s.owner, deletion, "", 204, "")
	s.requireDownload(t, reader, item.ID, file.ID, "hello")
}

// testDownloadEnd takes a right away while a link works, and returns that link. An upload
// waits for its confirmation meanwhile.
func testDownloadEnd(t *testing.T, a identityAdmin) string {
	s := a.newWorkplace(t, "revoking", "GONE")
	item := s.newItem(t, s.list.ID, "Ship", "")
	file := s.attach(t, s.owner, item.ID, "notes.txt", "hello")
	delayed := s.reserve(t, s.owner, item.ID, "delayed.txt", 100_000, 201, "")
	if status := delayed.put(t, everyByte()); status != 200 {
		t.Fatalf("the upload = %d, want 200", status)
	}
	reader := s.role(t, "Reader", all("folder.view", "work_item.view")...)
	id, token := s.member(t, "revoked-reader", reader)

	link := s.downloadLink(t, token, item.ID, file.ID, 200, "")
	issued := time.Now()
	if res, body := link.get(t); res.StatusCode != 200 || body != "hello" {
		t.Fatalf("the download = %d %q, want 200 hello", res.StatusCode, body)
	}
	s.replace(t, s.owner, s.w.ID, id, nil, []workspaceRole{reader}, 200, "")
	s.downloadLink(t, token, item.ID, file.ID, 404, "NOT_FOUND")

	time.Sleep(time.Until(issued.Add(60 * time.Second)))
	if res, _ := link.get(t); res.StatusCode != 403 {
		t.Errorf("the link after 60 seconds = %d, want 403", res.StatusCode)
	}
	s.requireDownload(t, s.owner, item.ID, file.ID, "hello")
	s.confirm(t, s.owner, item.ID, delayed.ID, 200, "")
	s.requireDownload(t, s.owner, item.ID, delayed.ID, everyByte())
	return link.URL
}
