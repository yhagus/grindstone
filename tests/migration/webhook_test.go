package migration_test

import (
	"os/exec"
	"strings"
	"testing"
)

func testWebhooks(t *testing.T) {
	addr, _, stop := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	t.Run("event groups", func(t *testing.T) { testWebhookGroups(t, a) })
	h := a.newDesk(t, "webhook-team", "ATL")
	path := h.path("webhooks")
	body := `{"url":"http://127.0.0.1:9512/receive","groups":["transition"],"projectId":"` + h.project.ID + `","statusId":"` + h.edge.ToStatusID + `"}`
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
	type event struct{ ID, ResourceID, ProjectID, StatusID, Group, State string }
	type history struct {
		Items []event
		Total int
	}
	page := decoded[history](t, raw)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID == "" || page.Items[0].Group != "transition" || page.Items[0].State != "pending" || page.Items[0].ProjectID != h.project.ID || page.Items[0].StatusID != h.edge.ToStatusID || page.Items[0].ResourceID != bug.ID || strings.Contains(string(raw), "Never send") {
		t.Fatal("expected one pending transition without content")
	}
	rotate := path + "/" + hook.ID + "/rotate"
	apiHTTP(t, h.base, "POST", rotate, "", h.developer, 403, "AUTH_FORBIDDEN")
	next, _ := apiHTTP(t, h.base, "POST", rotate, "", h.owner, 200, "")
	replacement := decoded[struct{ Secret string }](t, next)
	if replacement.Secret == hook.Secret || len(replacement.Secret) < 32 {
		t.Fatal("rotation did not replace the signing material")
	}
	apiHTTP(t, h.base, "DELETE", path+"/"+hook.ID, "", h.owner, 204, "")
	h.submit(t, h.owner, h.newBug(t, "After disabling"), h.edge, "", 200, "")
	raw, _ = apiHTTP(t, h.base, "GET", events, "", h.owner, 200, "")
	disabled := decoded[history](t, raw)
	if disabled.Total != 1 || disabled.Items[0].State != "disabled" || disabled.Items[0].ID != page.Items[0].ID {
		t.Fatal("pending delivery was not cancelled")
	}
	list, _ = apiHTTP(t, h.base, "GET", path, "", h.owner, 200, "")
	for _, response := range []string{string(list), string(raw), stop()} {
		if strings.Contains(response, hook.Secret) || strings.Contains(response, replacement.Secret) || strings.Contains(response, "9512/receive") {
			t.Fatal("signing key in logs")
		}
	}
}

func testWebhookGroups(t *testing.T, a identityAdmin) {
	h := a.newDesk(t, "receiver-groups", "RCV")
	path := h.path("webhooks")
	subscribe := func(token, groups string) string {
		t.Helper()
		raw, _ := apiHTTP(t, h.base, "POST", path, `{"url":"https://receiver.example.test/hooks","groups":[`+groups+`]}`, token, 201, "")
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
	startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollback := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v %s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newTeam(t, "receiver-upgrade")
	path := s.path("webhooks")
	body := `{"url":"https://receiver.example.test/notify","groups":["project"]}`
	apiHTTP(t, s.base, "POST", path, body, s.owner, 201, "")
	stop()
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
