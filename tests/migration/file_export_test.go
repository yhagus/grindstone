package migration_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"grindstone/tests/support"
)

type fileExport struct {
	ID, Format, State, Failure                  string
	ReportID, DashboardID, WidgetID, ScheduleID string
	SizeBytes                                   int
	CreatedAt, ExpiresAt                        time.Time
	GeneratedAt                                 *time.Time
}

type exportRoute struct{ base, path, token string }

func (r exportRoute) request(t *testing.T, body string) fileExport {
	t.Helper()
	b, _ := apiHTTP(t, r.base, "POST", r.path, body, r.token, 201, "")
	return decoded[fileExport](t, b)
}

func (r exportRoute) history(t *testing.T) []fileExport {
	t.Helper()
	b, _ := apiHTTP(t, r.base, "GET", r.path, "", r.token, 200, "")
	return decoded[[]fileExport](t, b)
}

func (r exportRoute) wait(t *testing.T, id string) (found fileExport) {
	t.Helper()
	support.Poll(t, generationLimit, "an export to settle", func() bool {
		for _, e := range r.history(t) {
			if e.ID == id {
				found = e
				return e.State != "pending"
			}
		}
		return false
	})
	return found
}

func (r exportRoute) link(t *testing.T, id string, status int, code string) download {
	t.Helper()
	b, _ := apiHTTP(t, r.base, "POST", r.path+"/"+id+"/download-link", "", r.token, status, code)
	return decoded[download](t, b)
}

func (r exportRoute) file(t *testing.T, body string) (fileExport, string) {
	t.Helper()
	e := r.wait(t, r.request(t, body).ID)
	if e.State != "ready" || e.GeneratedAt == nil {
		t.Fatalf("want a ready export, got %+v", e)
	}
	res, text := r.link(t, e.ID, 200, "").get(t)
	if res.StatusCode != 200 || len(text) != e.SizeBytes {
		t.Fatalf("download got status %d, size %d, want 200 and %d bytes", res.StatusCode, len(text), e.SizeBytes)
	}
	return e, text
}

func testFileExports(t *testing.T) {
	store := startStorage(t)
	t.Setenv("STORAGE_CLEANUP_INTERVAL", "1s")
	addr, _, _ := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("large private file", func(t *testing.T) { testLargePrivateFile(t, a) })
	t.Run("audit access", func(t *testing.T) { testAuditFiles(t, a) })
	t.Run("queue and expiry", func(t *testing.T) { testQueuedFileExports(t, a, store) })
	t.Run("work item access", func(t *testing.T) { testItemExportVisibility(t, a) })
	s := a.newWorkplace(t, "export-items", "FILE")
	s.newItem(t, s.list.ID, "Kirim 日本語", `"startDate":"2026-03-04","dueDate":"2026-03-08"`)
	route := exportRoute{s.base, s.path("work-item-exports"), s.owner}
	e, body := route.file(t, `{"format":"json"}`)
	rows := decoded[[]map[string]string](t, []byte(body))
	if len(rows) != 1 || rows[0]["key"] != "FILE-1" || rows[0]["title"] != "Kirim 日本語" || rows[0]["dueDate"] != "2026-03-08" || rows[0]["startDate"] != "2026-03-04" || rows[0]["status"] != "Pending" {
		t.Errorf("work item JSON has %s", body)
	}
	if e.Format != "json" || e.ExpiresAt.Sub(e.CreatedAt) != 7*24*time.Hour {
		t.Errorf("history has %+v", e)
	}
}

// The same nested selection and field grants apply on every page and in every format.
func testItemExportVisibility(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "export-visibility", "ONLY")
	full := all("folder.view", "work_item.view", "work_item.export", "work_item.view_field")
	role := s.role(t, "Exporter", full...)
	_, reviewer := s.member(t, "export-reviewer", role)
	_, reader := s.member(t, "export-reader", s.roles(t)["Member"])
	cost := s.field(t, "cost", "Cost", "number", "")
	s.enable(t, "projects/"+s.project.ID, activation(cost, true, false, ""))
	s.newItem(t, s.list.ID, "Kirim 日本語", `"startDate":"2026-03-04","dueDate":"2026-03-08","customFields":{"cost":"980001"}`)
	s.newItem(t, s.list.ID, "Another", "")
	r := exportRoute{s.base, s.path("work-item-exports"), reviewer}
	apiHTTP(t, s.base, "POST", r.path, `{"format":"csv"}`, reader, 403, "AUTH_FORBIDDEN")
	const filter = `,"filter":{"all":[{"condition":{"field":"title","operator":"contains","operands":[{"text":"Kirim"}]}}]}`
	file, visible := r.file(t, `{"format":"json"`+filter+`}`)
	if !strings.Contains(visible, `"custom.cost":"980001"`) {
		t.Errorf("missing cost in %s", visible)
	}
	r.token = s.owner
	r.link(t, file.ID, 404, "NOT_FOUND")
	r.token = reviewer
	change := func(grants []roleGrant) {
		t.Helper()
		s.edit(t, s.owner, s.roles(t)["Exporter"], `"grants":`+jsonOf(grants), 200, "")
	}
	change(all("folder.view", "work_item.view", "work_item.export"))
	r.link(t, file.ID, 409, "EXPORT_OUTDATED")
	for _, format := range []string{"csv", "xlsx", "json"} {
		_, text := r.file(t, `{"format":"`+format+`"`+filter+`}`)
		if format != "json" {
			lines := sheetContents(t, format, text)
			if format == "xlsx" {
				lines = lines[1:]
			}
			if len(lines) != 2 {
				t.Fatalf("expected header and one item, got %q", lines)
			}
			text = strings.Join(lines, "\n")
		}
		for _, secret := range []string{"custom.cost", "980001", "2026-03-04", "2026-03-08", "startDate", "dueDate", "Another", "ONLY-2"} {
			if strings.Contains(text, secret) {
				t.Errorf("%s contains %q: %s", format, secret, text)
			}
		}
		if !strings.Contains(text, "Kirim 日本語") || !strings.Contains(text, "ONLY-1") {
			t.Errorf("%s lacks visible item: %s", format, text)
		}
	}
	change(full)
	r.link(t, file.ID, 200, "")
	change(all("work_item.export"))
	r.link(t, file.ID, 409, "EXPORT_OUTDATED")
	change(all("work_item.view"))
	r.link(t, file.ID, 403, "AUTH_FORBIDDEN")
}

func testAuditFiles(t *testing.T, a identityAdmin) {
	const defaults = `{"emailNotifications":true,"pushNotifications":true,"trashDays":30,"versionDays":90}`
	defer apiHTTP(t, a.base, "PUT", "settings/general", defaults, a.token, 200, "")
	apiHTTP(t, a.base, "PUT", "settings/general", `{"emailNotifications":false,"pushNotifications":true,"trashDays":30,"versionDays":90}`, a.token, 200, "")
	s := a.newTeam(t, "audit-files")
	s.role(t, "Operator 日本語", all("work_item.view")...)
	apiHTTP(t, s.base, "POST", "audit-exports", `{"format":"json"}`, s.owner, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", "audit-exports", "", s.owner, 403, "AUTH_FORBIDDEN")
	b, _ := apiHTTP(t, a.base, "POST", "roles", `{"name":"audit-operator","permissions":["audit:export","users:read"]}`, a.token, 201, "")
	role := decoded[account](t, b).ID
	a.create(t, "audit-operator", role)
	token := a.signIn(t, "audit-operator").AccessToken
	r := exportRoute{a.base, "audit-exports", token}
	apiHTTP(t, a.base, "POST", "audit-exports", `{"format":"xlsx"}`, token, 400, "VALIDATION_FAILED")
	apiHTTP(t, a.base, "POST", "audit-exports", `{"format":"csv","from":"2026-02-30"}`, token, 400, "VALIDATION_FAILED")
	_, empty := r.file(t, `{"format":"json","from":"2000-01-01","to":"2000-01-01"}`)
	if empty != "[]" {
		t.Errorf("empty date range has %s", empty)
	}
	for _, format := range []string{"csv", "json"} {
		file, text := r.file(t, `{"format":"`+format+`"}`)
		if !strings.Contains(text, "settings.general_update") || !strings.Contains(text, "email_notifications") {
			t.Errorf("%s lacks notification policy audit details", format)
		}
		for _, key := range []string{"DB_PASSWORD", "JWT_SECRET", "OUTBOX_ENCRYPTION_KEY", "STORAGE_SECRET_KEY"} {
			if secret := os.Getenv(key); secret == "" || strings.Contains(text, secret) {
				t.Fatalf("missing %s fixture or unsafe audit export", key)
			}
		}
		if strings.Contains(text, token) || strings.Contains(text, managedPassword) {
			t.Fatal("audit file disclosed credentials")
		}
		if format == "csv" {
			rows := sheetContents(t, format, text)
			var selected []string
			for _, row := range rows {
				if strings.Contains(row, s.w.ID) && strings.Contains(row, "|workspace.role_create|") {
					selected = append(selected, row)
				}
			}
			if len(selected) != 1 || !strings.Contains(selected[0], "Operator 日本語") || !strings.Contains(selected[0], "|success|") {
				t.Errorf("CSV role creation rows %q", selected)
			}
		} else {
			var selected int
			for _, event := range decoded[[]struct {
				Action, Outcome, TargetID string
				OccurredAt                time.Time
				Details                   struct{ Name string }
			}](t, []byte(text)) {
				if event.Action == "workspace.role_create" && event.TargetID == s.w.ID {
					selected++
					if event.Outcome != "success" || event.Details.Name != "Operator 日本語" || event.OccurredAt.IsZero() || event.OccurredAt.After(*file.GeneratedAt) {
						t.Errorf("role event %+v", event)
					}
				}
			}
			if selected != 1 {
				t.Errorf("JSON had %d creation events, want 1", selected)
			}
			r.token = a.token
			r.link(t, file.ID, 404, "NOT_FOUND")
			r.token = token
			apiHTTP(t, a.base, "PATCH", "roles/"+role, `{"permissions":["users:read"]}`, a.token, 200, "")
			r.link(t, file.ID, 403, "AUTH_FORBIDDEN")
		}
	}
}

// The first file is waiting to commit, so the second cannot have started. The
// same permission change must close the first and change the second's rows.
func testQueuedFileExports(t *testing.T, a identityAdmin, store support.Storage) {
	s := a.newWorkplace(t, "export-queued", "WAIT")
	s.newItem(t, s.list.ID, "Before revocation", "")
	role := s.role(t, "Queue", all("folder.view", "work_item.view", "work_item.export")...)
	_, viewer := s.member(t, "queue-reporter", role)
	r := exportRoute{s.base, s.path("work-item-exports"), viewer}
	release := s.state.HoldTable(t, "file_export_contents")
	first := r.request(t, `{"format":"json"}`)
	s.state.AwaitBlocked(t, 1)
	r.link(t, first.ID, 409, "EXPORT_NOT_READY")
	second := r.request(t, `{"format":"json"}`)
	s.edit(t, s.owner, s.roles(t)["Queue"], `"grants":`+jsonOf(all("work_item.export")), 200, "")
	release()
	if e := r.wait(t, second.ID); e.State != "ready" {
		t.Fatalf("second export %+v", e)
	}
	r.link(t, first.ID, 409, "EXPORT_OUTDATED")
	before := time.Now()
	link := r.link(t, second.ID, 200, "")
	if link.ExpiresAt.Before(before.Add(58*time.Second)) || link.ExpiresAt.After(time.Now().Add(time.Minute)) || !strings.Contains(link.URL, "X-Amz-Expires=60") {
		t.Errorf("link expires at %s, want 60 seconds from %s", link.ExpiresAt, before)
	}
	if res, body := link.get(t); res.StatusCode != 200 || body != "[]" {
		t.Fatalf("queued export after losing access returned status %d, body %s", res.StatusCode, body)
	}
	keys := storedKeys(t, store, "exports/"+s.w.ID+"/"+second.ID+"/")
	if len(keys) != 1 {
		t.Fatalf("expected one object for the second file, got %d", len(keys))
	}
	s.state.ExpireFileExport(t, second.ID)
	r.link(t, second.ID, 404, "NOT_FOUND")
	if history := r.history(t); len(history) != 1 || history[0].ID != first.ID {
		t.Fatalf("expired file still in history: %+v", history)
	}
	awaitGone(t, store, keys[0])
}

func testLargePrivateFile(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "large-export", "BULK")
	parent := s.newItem(t, s.list.ID, "=1+1", `"startDate":"2026-03-04","dueDate":"2026-03-08"`)
	s.state.InsertSubItems(t, parent.ID, 1000, false)
	r := exportRoute{s.base, s.path("work-item-exports"), s.owner}
	for _, format := range []string{"csv", "xlsx", "json"} {
		e, body := r.file(t, `{"format":"`+format+`"}`)
		d := r.link(t, e.ID, 200, "")
		d.URL, _, _ = strings.Cut(d.URL, "?")
		if res, _ := d.get(t); res.StatusCode != 403 {
			t.Errorf("unsigned download status %d, want 403", res.StatusCode)
		}
		if format == "json" {
			rows := decoded[[]map[string]string](t, []byte(body))
			if len(rows) != 1001 || rows[0]["key"] != "BULK-1001" || rows[1000]["title"] != "=1+1" {
				t.Errorf("unexpected JSON data (%d rows)", len(rows))
			}
			continue
		}
		rows := sheetContents(t, format, body)
		title := "BULK-1|'=1+1|Pending|"
		if format == "xlsx" {
			rows = rows[1:]
			title = "BULK-1|=1+1|Pending|"
		}
		if len(rows) != 1002 || !strings.HasPrefix(rows[1], "BULK-1001|Copy 1001|") || !strings.HasPrefix(rows[1001], title) || !strings.Contains(rows[1001], "2026-03-08") || !strings.Contains(rows[1001], "2026-03-04") {
			t.Errorf("unexpected %s data (%d rows)", format, len(rows))
		}
	}
}
