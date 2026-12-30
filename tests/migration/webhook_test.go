package migration_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"grindstone/tests/support"
)

func testWebhooks(t *testing.T) {
	type delivery struct{ body, signature string }
	requests := make(chan delivery, 10)
	var count, slow, redirected, restricted atomic.Int32
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/restricted":
			restricted.Add(1)
			w.WriteHeader(503)
			return
		case "/timeout":
			slow.Add(1)
			select {
			case <-r.Context().Done():
			case <-time.After(8 * time.Second):
			}
			return
		case "/redirect":
			http.Redirect(w, r, "/followed", http.StatusTemporaryRedirect)
			return
		case "/followed":
			redirected.Add(1)
			return
		}
		requests <- delivery{string(data), r.Header.Get("X-Grindstone-Signature")}
		if count.Add(1) == 1 {
			http.Error(w, "sensitive reply", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(204)
	}))
	t.Cleanup(receiver.Close)
	addr, _, stop := startTaggedServer(t, "webhookfixture", append([]string{"WEBHOOK_FIXTURE=" + receiver.URL}, generousLimits...)...)
	a := newRoleAdmin(t, addr)
	t.Run("event groups", func(t *testing.T) { testWebhookGroups(t, a) })
	t.Run("resource changes", func(t *testing.T) { testWebhookChanges(t, a) })
	h := a.newDesk(t, "webhook-team", "ATL")
	path := h.path("webhooks")
	body := `{"url":"` + receiver.URL + `/receive","groups":["transition"],"projectId":"` + h.project.ID + `","statusId":"` + h.edge.ToStatusID + `"}`
	apiHTTP(t, h.base, "POST", path, body, h.developer, 403, "AUTH_FORBIDDEN")
	raw, _ := apiHTTP(t, h.base, "POST", path, body, h.owner, 201, "")
	hook := decoded[struct{ ID, Secret string }](t, raw)
	if hook.ID == "" || len(hook.Secret) < 32 {
		t.Fatal("receiver needs a stable ID and a signing key")
	}
	list, _ := apiHTTP(t, h.base, "GET", path, "", h.owner, 200, "")
	if !strings.Contains(string(list), hook.ID) || strings.Contains(string(list), hook.Secret) {
		t.Fatal("receiver list should contain the ID alone")
	}
	events := path + "/" + hook.ID + "/events"
	apiHTTP(t, h.base, "GET", events, "", h.developer, 403, "AUTH_FORBIDDEN")
	other, _ := h.team.project(t, h.owner, "OTHER", selects(h.flow.ID), 201, "")
	outside := h.newItem(t, h.team.list(t, other, "Outside", "").ID, "Elsewhere", "")
	h.submit(t, h.owner, outside, h.edge, "", 200, "")
	unrelated := a.newDesk(t, "other-hook-team", "OTH")
	unrelated.submit(t, unrelated.owner, unrelated.newBug(t, "No match"), unrelated.edge, "", 200, "")
	h.newHandoffRule(t)
	bug := h.newBug(t, "Never send this title")
	repair := a.state.FailRows(t, "INSERT", "automation_runs")
	h.submit(t, h.developer, bug, h.edge, "", 500, "INTERNAL_ERROR")
	repair()
	empty, _ := apiHTTP(t, h.base, "GET", events, "", h.owner, 200, "")
	if !strings.Contains(string(empty), `"total":0`) {
		t.Fatal("rollback or unrelated change reached the receiver")
	}
	h.submit(t, h.developer, bug, h.edge, "", 200, "")
	raw, _ = apiHTTP(t, h.base, "GET", events, "", h.owner, 200, "")
	type attempt struct {
		ID, Outcome string
		StatusCode  int
		Manual      bool
		StartedAt   time.Time
	}
	type event struct {
		ID, ResourceID, ProjectID, StatusID, Group, State string
		Attempts                                          []attempt
	}
	type history struct {
		Items []event
		Total int
	}
	page := decoded[history](t, raw)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID == "" || page.Items[0].Group != "transition" || page.Items[0].State != "pending" || page.Items[0].ProjectID != h.project.ID || page.Items[0].StatusID != h.edge.ToStatusID || page.Items[0].ResourceID != bug.ID || strings.Contains(string(raw), "Never send") {
		t.Fatal("expected one pending transition without content")
	}
	verify := func(secret string) {
		t.Helper()
		select {
		case req := <-requests:
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write([]byte(req.body))
			if req.signature != "sha256="+hex.EncodeToString(mac.Sum(nil)) {
				t.Fatal("invalid webhook signature")
			}
			received := decoded[event](t, []byte(req.body))
			if received.ID != page.Items[0].ID || received.Group != "transition" || received.ResourceID != bug.ID || received.StatusID != h.edge.ToStatusID || strings.Contains(req.body, "Never send") {
				t.Fatal("unexpected webhook content")
			}
		case <-time.After(20 * time.Second):
			t.Fatal("missing delivery")
		}
	}
	verify(hook.Secret)
	verify(hook.Secret)
	support.Poll(t, 5*time.Second, "completed retry", func() bool {
		data, _ := apiHTTP(t, h.base, "GET", events, "", h.owner, 200, "")
		return decoded[history](t, data).Items[0].State == "delivered"
	})
	redeliver := events + "/" + page.Items[0].ID + "/redeliver"
	apiHTTP(t, h.base, "POST", redeliver, "", h.developer, 403, "AUTH_FORBIDDEN")
	rotate := path + "/" + hook.ID + "/rotate"
	apiHTTP(t, h.base, "POST", rotate, "", h.developer, 403, "AUTH_FORBIDDEN")
	next, _ := apiHTTP(t, h.base, "POST", rotate, "", h.owner, 200, "")
	replacement := decoded[struct{ Secret string }](t, next)
	if replacement.Secret == hook.Secret || len(replacement.Secret) < 32 {
		t.Fatal("rotation did not replace the signing material")
	}
	apiHTTP(t, h.base, "POST", redeliver, "", h.owner, 204, "")
	apiHTTP(t, h.base, "POST", redeliver, "", h.owner, 409, "WEBHOOK_PENDING")
	verify(replacement.Secret)
	support.Poll(t, 5*time.Second, "manual delivery", func() bool {
		data, _ := apiHTTP(t, h.base, "GET", events, "", h.owner, 200, "")
		return decoded[history](t, data).Items[0].State == "delivered"
	})
	apiHTTP(t, h.base, "DELETE", path+"/"+hook.ID, "", h.owner, 204, "")
	apiHTTP(t, h.base, "POST", redeliver, "", h.owner, 404, "NOT_FOUND")
	h.submit(t, h.owner, h.newBug(t, "After disabling"), h.edge, "", 200, "")
	raw, _ = apiHTTP(t, h.base, "GET", events, "", h.owner, 200, "")
	disabled := decoded[history](t, raw)
	if disabled.Total != 1 || disabled.Items[0].State != "delivered" || disabled.Items[0].ID != page.Items[0].ID {
		t.Fatal("disabling the receiver changed past deliveries")
	}
	attempts := disabled.Items[0].Attempts
	if len(attempts) != 3 || attempts[0].Outcome != "rejected" || attempts[0].StatusCode != 503 || attempts[1].Outcome != "delivered" || attempts[1].StatusCode != 204 || attempts[2].Outcome != "delivered" || attempts[2].StatusCode != 204 || attempts[0].Manual || attempts[1].Manual || !attempts[2].Manual || attempts[0].ID == attempts[1].ID || attempts[1].ID == attempts[2].ID || attempts[2].StartedAt.IsZero() {
		t.Fatal("expected distinct failed, retried and manual attempts")
	}
	// Let the last transition finish its automated edits before subscribing to new items.
	h.settle(t)
	// A refused destination and a redirect are terminal. A timeout is retryable.
	manager := h.role(t, "Receiver manager", all("workspace.update", "folder.view", "work_item.view")...)
	id, limited := h.member(t, "retry-manager", manager)
	denied := h.role(t, "No items", all("folder.view")...)
	subscribe := func(url, token string) string {
		raw, _ := apiHTTP(t, h.base, "POST", path, `{"url":"`+url+`","groups":["work_item"]}`, token, 201, "")
		return path + "/" + decoded[struct{ ID string }](t, raw).ID
	}
	restrictedHook := subscribe(receiver.URL+"/restricted", limited)
	timeout := subscribe(receiver.URL+"/timeout", h.owner)
	redirect := subscribe(receiver.URL+"/redirect", h.owner)
	private := subscribe("https://[::ffff:127.0.0.1]/secret", h.owner)
	h.newBug(t, "Destination checks")
	outcome := func(hookPath, state, result string, code int) {
		t.Helper()
		var last history
		defer func() {
			if t.Failed() {
				t.Logf("latest delivery state: %+v", last)
			}
		}()
		support.Poll(t, 15*time.Second, result, func() bool {
			data, _ := apiHTTP(t, h.base, "GET", hookPath+"/events", "", h.owner, 200, "")
			events := decoded[history](t, data)
			last = events
			if len(events.Items) != 1 {
				return false
			}
			e := events.Items[0]
			return e.State == state && len(e.Attempts) == 1 && e.Attempts[0].Outcome == result && e.Attempts[0].StatusCode == code
		})
	}
	outcome(restrictedHook, "pending", "rejected", 503)
	h.assign(t, h.project.ID, id, denied)
	outcome(timeout, "pending", "timeout", 0)
	apiHTTP(t, h.base, "DELETE", timeout, "", h.owner, 204, "")
	outcome(timeout, "disabled", "timeout", 0)
	outcome(private, "failed", "blocked", 0)
	outcome(redirect, "failed", "rejected", 307)
	h.settle(t)
	h.replace(t, h.owner, h.project.ID, id, nil, []workspaceRole{denied}, 200, "")
	outcome(restrictedHook, "withheld", "rejected", 503)
	if restricted.Load() != 1 || count.Load() != 3 || slow.Load() != 1 || redirected.Load() != 0 {
		t.Fatal("disabled retry, redirect or unexpected event reached receiver")
	}
	list, _ = apiHTTP(t, h.base, "GET", path, "", h.owner, 200, "")
	for _, response := range []string{string(list), string(raw), stop()} {
		if strings.Contains(response, "sensitive reply") || strings.Contains(response, hook.Secret) || strings.Contains(response, replacement.Secret) || strings.Contains(response, receiver.URL+"/receive") {
			t.Fatal("signing key in logs")
		}
	}
}

func testWebhookGroups(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "receiver-groups", "RCV")
	path := h.path("webhooks")
	subscribe := func(token, groups string) string {
		t.Helper()
		raw, _ := apiHTTP(t, h.base, "POST", path, `{"url":"https://127.0.0.1/hooks","groups":[`+groups+`]}`, token, 201, "")
		return path + "/" + decoded[struct{ ID string }](t, raw).ID + "/events"
	}
	manager := h.role(t, "Limited manager", all("workspace.update", "folder.view", "work_item.view")...)
	id, limited := h.member(t, "receiver-manager", manager)
	restricted := subscribe(limited, `"work_item","page","time_entry"`)
	events := subscribe(h.owner, `"work_item","approval","comment","project","cycle","page","membership","time_entry","automation"`)
	leaver, _ := h.member(t, "receiver-member", h.roles(t)["Member"])
	apiHTTP(t, h.base, "DELETE", h.path("members/"+leaver), "", h.owner, 204, "")
	h.project, _ = h.patch(t, h.owner, h.project, `"timeTracking":true`, 200, "")
	h.newCycle(t, h.project.ID, "Opening", "2031-01-01", "2031-01-08")
	h.newPage(t, h.owner, "Private notes", inProject(h.project))
	item := h.newBug(t, "Visible")
	h.said(t, h.owner, item.ID, "", "Confidential")
	h.startTimer(t, h.owner, item.ID, `{"description":"Confidential"}`, 201, "")
	h.requestApproval(t, h.owner, item.ID, requesting(h.edge, reviewStep(1, h.qaID)), 201, "")
	h.editItem(t, h.owner, h.readItem(t, h.owner, item.ID), `"description":"Confidential"`, 200, "")
	restrictedRole := h.role(t, "Private", all("folder.view")...)
	h.assign(t, h.project.ID, id, restrictedRole)
	h.newBug(t, "Private item")
	hidden, _ := apiHTTP(t, h.base, "GET", restricted, "", limited, 200, "")
	if decoded[struct{ Total int }](t, hidden).Total != 0 {
		t.Fatal("lost access still shows events")
	}
	subscriberHidden, _ := apiHTTP(t, h.base, "GET", restricted, "", h.owner, 200, "")
	if decoded[struct{ Total int }](t, subscriberHidden).Total != 0 {
		t.Fatal("manager could see an event hidden from its subscriber")
	}
	// The manager can only see the cycle, project and membership changes.
	data, _ := apiHTTP(t, h.base, "GET", events+"?page=2&limit=1", "", limited, 200, "")
	second := decoded[struct {
		Items []struct{ Group, ResourceID string }
		Total int
	}](t, data)
	if second.Total != 3 || len(second.Items) != 1 || second.Items[0].Group != "project" || second.Items[0].ResourceID != h.project.ID {
		t.Errorf("hidden events affected manager page: %+v", second)
	}
	h.replace(t, h.owner, h.project.ID, id, nil, []workspaceRole{restrictedRole}, 200, "")
	visible, _ := apiHTTP(t, h.base, "GET", restricted, "", limited, 200, "")
	if decoded[struct{ Total int }](t, visible).Total != 1 || !strings.Contains(string(visible), item.ID) {
		t.Fatal("a hidden field, item or time entry generated an event")
	}
	h.newHandoffRule(t)
	h.submit(t, h.owner, h.newBug(t, "Ready"), h.edge, "", 200, "")
	h.settle(t)
	allEvents, _ := apiHTTP(t, h.base, "GET", events+"?limit=100", "", h.owner, 200, "")
	page := decoded[struct{ Items []struct{ Group string } }](t, allEvents)
	seen := map[string]bool{}
	for _, event := range page.Items {
		seen[event.Group] = true
	}
	for _, group := range []string{"work_item", "approval", "comment", "project", "cycle", "page", "membership", "time_entry", "automation"} {
		if !seen[group] {
			t.Errorf("no %s event", group)
		}
	}
	if strings.Contains(string(allEvents), "Confidential") || seen["transition"] {
		t.Fatal("unselected group or sensitive content in history")
	}
}

func TestWebhookUpgrade(t *testing.T) {
	const migration = "00058_webhooks.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollback := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v %s", err, out)
	}
	addr, _, stop := startServer(t, append([]string{"OUTBOX_DISPATCH_INTERVAL=1h"}, generousLimits...)...)
	s := newRoleAdmin(t, addr).newTeam(t, "receiver-upgrade")
	path := s.path("webhooks")
	body := `{"url":"https://127.0.0.1/notify","groups":["project"]}`
	hook, _ := apiHTTP(t, s.base, "POST", path, body, s.owner, 201, "")
	events := path + "/" + decoded[struct{ ID string }](t, hook).ID + "/events"
	s.project(t, s.owner, "UPG", "", 201, "")
	stop()
	rollback()
	// Upgrade a subscription with an event left by the earlier schema.
	rollback = migrateAll(t, migration)
	addr, _, stop = startServer(t, generousLimits...)
	manager := newRoleAdmin(t, addr)
	token := manager.signIn(t, "receiver-upgrade").AccessToken
	support.Poll(t, 15*time.Second, "upgraded delivery", func() bool {
		raw, _ := apiHTTP(t, manager.base, "GET", events, "", token, 200, "")
		page := decoded[struct {
			Items []struct {
				State    string
				Attempts []struct{ Outcome string }
			}
		}](t, raw)
		return len(page.Items) == 1 && page.Items[0].State == "failed" && len(page.Items[0].Attempts) == 1 && page.Items[0].Attempts[0].Outcome == "blocked"
	})
	other := manager.newTeam(t, "other-receiver")
	stop()
	// Roll back only the workspace constraints, keeping the existing attempt.
	migrateAll(t, "00060_incoming_webhooks.sql")()
	migrateAll(t, "00060_incoming_webhooks.sql")
	state.CheckWebhookWorkspace(t, other.w.ID)
	rollback()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	owner := a.signIn(t, "receiver-upgrade").AccessToken
	empty, _ := apiHTTP(t, a.base, "GET", path, "", owner, 200, "")
	if decoded[struct{ Total int }](t, empty).Total != 0 {
		t.Fatal("unexpected receiver after upgrade")
	}
	apiHTTP(t, a.base, "POST", path, body, owner, 201, "")
}

func testWebhookChanges(t *testing.T, a identityAdmin) {
	s := a.newWorkplace(t, "hook-changes", "CHG")
	s.project, _ = s.patch(t, s.owner, s.project, `"timeTracking":true`, 200, "")
	item := s.newItem(t, s.list.ID, "Change", "")
	root := s.said(t, s.owner, item.ID, "", "Root")
	reply := s.said(t, s.owner, item.ID, root.ID, "Reply")
	timer := s.startTimer(t, s.owner, item.ID, "{}", 201, "")
	other := s.release(t, "Another workflow")
	dest, _ := s.change(t, s.owner, s.team.list(t, s.project, "Destination", ""), selects(other.ID), 200, "")
	target := other.status(t, "Pending")
	path := s.path("webhooks")
	raw, _ := apiHTTP(t, s.base, "POST", path, `{"url":"https://127.0.0.1/changes","groups":["work_item","transition","project","time_entry","comment"]}`, s.owner, 201, "")
	history := path + "/" + decoded[struct{ ID string }](t, raw).ID + "/events"
	s.unsay(t, s.owner, item.ID, root.ID, 204, "")
	s.unsay(t, s.owner, item.ID, reply.ID, 204, "")
	s.patch(t, s.owner, s.project, `"timeTracking":false`, 200, "")
	s.allowParallel(t, s.owner, s.project.ID, true, 200, "")
	s.chooseScale(t, s.project.ID, s.scales(t)[0].ID)
	s.relocate(t, s.owner, dest.ID, mapped(replacing(item.StatusID, target)), 200, "", s.readItem(t, s.owner, item.ID))
	raw, _ = apiHTTP(t, s.base, "GET", history, "", s.owner, 200, "")
	type change struct{ Group, Action, ResourceID, StatusID string }
	page := decoded[struct {
		Items []change
		Total int
	}](t, raw)
	counts := map[change]int{}
	for _, e := range page.Items {
		counts[e]++
	}
	if page.Total != 8 || counts[change{"comment", "deleted", root.ID, ""}] != 1 || counts[change{"comment", "deleted", reply.ID, ""}] != 1 ||
		counts[change{"project", "updated", s.project.ID, ""}] != 3 || counts[change{"time_entry", "updated", timer.ID, ""}] != 1 ||
		counts[change{"work_item", "moved", item.ID, ""}] != 1 || counts[change{"transition", "status_replaced", item.ID, target}] != 1 {
		t.Errorf("expected two comment deletions, three project updates, timer pause, move and status replacement, got %+v", page)
	}
}
