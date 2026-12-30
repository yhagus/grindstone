package migration_test

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

type tokenView struct {
	ID, Name              string
	Actions               []string
	LastUsedAt, RevokedAt *time.Time
	Activity              []struct{ Operation, Outcome string }
}

func testPersonalTokens(t *testing.T) {
	addr, _, stop := startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	s := a.newWorkplace(t, "personal-token", "PAT")
	reader := s.role(t, "Reader", all("folder.view", "work_item.view")...)
	user, session := s.member(t, "token-reader", reader)
	item := s.newItem(t, s.list.ID, "Private", `"description":"Hidden detail"`)
	path := s.path("personal-tokens")
	body := `{"name":"Build","actions":["items.read","items.update"],"expiresAt":"2099-01-01T00:00:00Z"}`
	b, _ := apiHTTP(t, s.base, "POST", path, body, session, 201, "")
	issued := decoded[struct {
		Token  tokenView
		Secret string
	}](t, b)
	if issued.Token.ID == "" || issued.Secret == "" {
		t.Fatal("missing token or secret")
	}
	view := s.readItem(t, issued.Secret, item.ID)
	if view.Title != "Private" || view.Description != nil {
		t.Fatal("unexpected work item visibility")
	}
	_, edge := s.draw(t, s.flow, "Pending", "Ready to Test")
	s.refuseSubmission(t, session, item, edge, "", 403, "AUTH_FORBIDDEN")
	s.refuseSubmission(t, issued.Secret, item, edge, "", 403, "AUTH_FORBIDDEN")
	list, _ := apiHTTP(t, s.base, "GET", path, "", session, 200, "")
	page := decoded[struct{ Items []tokenView }](t, list)
	if len(page.Items) != 1 || page.Items[0].ID != issued.Token.ID || page.Items[0].LastUsedAt == nil {
		t.Fatal("missing safe identifier or last use")
	}
	history := page.Items[0].Activity
	if len(history) != 2 || history[0].Outcome != "failure" || history[0].Operation != "/api.workspace.v1.WorkItemService/UpdateWorkItem" || history[1].Outcome != "success" || history[1].Operation != "/api.workspace.v1.WorkItemService/GetWorkItem" {
		t.Fatalf("credential history = %v", history)
	}
	denied, _ := apiHTTP(t, s.base, "GET", "auth/me", "", issued.Secret, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "POST", path, body, issued.Secret, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", s.path("projects"), "", issued.Secret, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "POST", path, strings.Replace(body, "items.read", "roles.manage", 1), session, 400, "VALIDATION_FAILED")
	apiHTTP(t, s.base, "DELETE", path+"/"+issued.Token.ID, "", s.owner, 404, "NOT_FOUND")
	elsewhere := a.newWorkspace(t, "other-token-workspace", "token-reader")
	apiHTTP(t, s.base, "GET", "workspaces/"+elsewhere.ID+"/work-items", "", session, 200, "")
	apiHTTP(t, s.base, "GET", "workspaces/"+elsewhere.ID+"/work-items", "", issued.Secret, 403, "AUTH_FORBIDDEN")
	s.replace(t, s.owner, s.w.ID, user, nil, []workspaceRole{reader}, 200, "")
	apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", issued.Secret, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", path+"/"+issued.Token.ID, "", session, 204, "")
	refused, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", issued.Secret, 401, "AUTH_UNAUTHENTICATED")
	expiry := time.Now().Add(2 * time.Second)
	short, _ := apiHTTP(t, s.base, "POST", path, strings.Replace(body, "2099-01-01T00:00:00Z", expiry.UTC().Format(time.RFC3339Nano), 1), s.owner, 201, "")
	expiring := decoded[struct{ Secret string }](t, short)
	s.readItem(t, expiring.Secret, item.ID)
	time.Sleep(time.Until(expiry))
	apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", expiring.Secret, 401, "AUTH_UNAUTHENTICATED")
	events := s.state.AuditEvents(t, time.Time{})
	var actions []string
	for _, event := range events {
		if event.Target == issued.Token.ID && event.Actor == user && event.TargetType == "personal_token" {
			actions = append(actions, event.Action)
		}
	}
	if strings.Join(actions, ",") != "personal_token.issue,personal_token.use,personal_token.use,personal_token.use,personal_token.use,personal_token.use,personal_token.use,personal_token.use,personal_token.revoke" {
		t.Fatalf("unexpected token audit history: %v", actions)
	}
	removed, departing := s.member(t, "departing-reader", reader)
	got := s.raceAs(t, [2]sent{{"DELETE", "members/" + removed, ""}, {"POST", "personal-tokens", body}}, [2]string{s.owner, departing})
	if got != [2]int{204, 404} {
		t.Errorf("removal followed by token issuance returned %v, want 204 and 404", got)
	}
	logs := stop()
	if !strings.Contains(logs, "personal_token.use") {
		t.Fatal("no credential use in server log")
	}
	for _, v := range []string{logs, jsonOf(events), string(list), string(denied), string(refused)} {
		if strings.Contains(v, issued.Secret) || strings.Contains(v, expiring.Secret) {
			t.Fatal("credential exposed after issuance")
		}
	}
}

func TestPersonalTokenUpgrade(t *testing.T) {
	const migration = "00056_personal_tokens.sql"
	state := startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollBack := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v %s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newTeam(t, "token-upgrade")
	path := s.path("personal-tokens")
	body := `{"name":"Build","actions":["items.read"],"expiresAt":"2099-01-01T00:00:00Z"}`
	b, _ := apiHTTP(t, s.base, "POST", path, body, s.owner, 201, "")
	previous := decoded[struct{ Secret string }](t, b)
	stop()
	rollBack()
	migrate("down")
	if state.HasTable(t, "personal_tokens") {
		t.Fatal("rollback retained credentials")
	}
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	session := a.signIn(t, "token-upgrade").AccessToken
	apiHTTP(t, a.base, "GET", s.path("work-items"), "", previous.Secret, 401, "AUTH_UNAUTHENTICATED")
	apiHTTP(t, a.base, "POST", path, body, session, 201, "")
}
