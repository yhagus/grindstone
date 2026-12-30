package migration_test

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func testServiceAccounts(t *testing.T) {
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newWorkplace(t, "machine-team", "MCH")
	other, _ := s.team.project(t, s.owner, "BOT", selects(s.flow.ID), 201, "")
	reader := s.role(t, "Machine reader", all("folder.view", "work_item.view")...)
	limited := s.role(t, "Folders only", all("folder.view")...)
	_, session := s.member(t, "machine-reader", reader)
	item := s.newItem(t, s.list.ID, "Source", `"description":"Hidden"`)
	hidden := s.newItem(t, s.team.list(t, other, "Other", "").ID, "Elsewhere", "")
	path := s.path("service-accounts")
	body := `{"name":"Sync","actions":["items.read","items.update"],"expiresAt":"2099-01-01T00:00:00Z","assignments":[{"scopeId":"` + s.project.ID + `","roleIds":["` + reader.ID + `"]},{"scopeId":"` + other.ID + `","roleIds":["` + limited.ID + `"]}]}`
	apiHTTP(t, s.base, "POST", path, body, session, 403, "AUTH_FORBIDDEN")
	_, manager := s.member(t, "machine-manager", s.role(t, "Manager", all("membership.invite", "membership.assign_roles", "folder.view")...))
	apiHTTP(t, s.base, "POST", path, body, manager, 403, "DELEGATION_EXCEEDED")
	raw, _ := apiHTTP(t, s.base, "POST", path, body, s.owner, 201, "")
	issued := decoded[struct {
		Token  tokenView
		Secret string
	}](t, raw)
	if issued.Token.ID == "" || !strings.HasPrefix(issued.Secret, "gs_svc_") {
		t.Fatal("missing id or credential")
	}
	email := issued.Token.ID + "@service.invalid"
	apiHTTP(t, s.base, "POST", "auth/login", `{"email":"`+email+`","password":"wrong-password"}`, "", 401, "AUTH_INVALID_CREDENTIALS")
	allowMail := s.state.RefuseMail(t)
	apiHTTP(t, s.base, "POST", "auth/password/forgot", `{"email":"`+email+`"}`, "", 202, "")
	allowMail()
	apiHTTP(t, s.base, "PATCH", "users/"+issued.Token.ID, `{"password":"another-valid-password"}`, s.token, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "POST", s.path("transfer-ownership"), `{"successorId":"`+issued.Token.ID+`"}`, s.owner, 409, "WORKSPACE_SUCCESSOR_INELIGIBLE")
	apiHTTP(t, s.base, "GET", path, "", session, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "POST", path, body, issued.Secret, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", strings.Replace(issued.Secret, "gs_svc_", "gs_pat_", 1), 401, "AUTH_UNAUTHENTICATED")
	if view := s.readItem(t, issued.Secret, item.ID); view.Title != "Source" || view.Description != nil {
		t.Fatal("unexpected fields")
	}
	apiHTTP(t, s.base, "GET", s.path("work-items/"+hidden.ID), "", issued.Secret, 404, "NOT_FOUND")
	_, edge := s.draw(t, s.flow, "Pending", "Ready to Test")
	s.refuseSubmission(t, session, item, edge, "", 403, "AUTH_FORBIDDEN")
	denied := s.refuseSubmission(t, issued.Secret, item, edge, "", 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", "auth/me", "", issued.Secret, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "GET", s.path("projects"), "", issued.Secret, 403, "AUTH_FORBIDDEN")
	list, _ := apiHTTP(t, s.base, "GET", path, "", s.owner, 200, "")
	page := decoded[struct{ Items []tokenView }](t, list)
	if len(page.Items) != 1 || page.Items[0].LastUsedAt == nil || len(page.Items[0].Activity) != 5 || page.Items[0].Activity[2].Outcome != "failure" || page.Items[0].Activity[4].Outcome != "success" {
		t.Fatal("missing last use or history")
	}
	s.replace(t, s.owner, s.project.ID, issued.Token.ID, nil, []workspaceRole{reader}, 200, "")
	apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", issued.Secret, 404, "NOT_FOUND")
	apiHTTP(t, s.base, "DELETE", path+"/"+issued.Token.ID, "", session, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, s.base, "DELETE", path+"/"+issued.Token.ID, "", s.owner, 204, "")
	refused, _ := apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", issued.Secret, 401, "AUTH_UNAUTHENTICATED")
	expiry := time.Now().Add(2 * time.Second)
	short, _ := apiHTTP(t, s.base, "POST", path, strings.Replace(body, "2099-01-01T00:00:00Z", expiry.UTC().Format(time.RFC3339Nano), 1), s.owner, 201, "")
	expiring := decoded[struct{ Secret string }](t, short)
	s.readItem(t, expiring.Secret, item.ID)
	time.Sleep(time.Until(expiry))
	apiHTTP(t, s.base, "GET", s.path("work-items/"+item.ID), "", expiring.Secret, 401, "AUTH_UNAUTHENTICATED")
	for _, v := range []string{stop(), jsonOf(s.state.AuditEvents(t, time.Time{})), string(list), string(denied), string(refused)} {
		if strings.Contains(v, issued.Secret) || strings.Contains(v, expiring.Secret) {
			t.Fatal("credential exposed")
		}
	}
}

func TestServiceAccountUpgrade(t *testing.T) {
	const migration = "00057_service_accounts.sql"
	startUpgrade(t, "admin@example.test", adminPassword)
	migrate := olderMigrations(t, migration)
	rollback := migrateAll(t, migration)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v %s", err, out)
	}
	addr, _, stop := startServer(t, generousLimits...)
	s := newRoleAdmin(t, addr).newTeam(t, "service-upgrade")
	path := s.path("service-accounts")
	body := `{"name":"Sync","actions":["projects.read"],"expiresAt":"2099-01-01T00:00:00Z","assignments":[{"scopeId":"` + s.w.ID + `","roleIds":["` + s.roles(t)["Member"].ID + `"]}]}`
	raw, _ := apiHTTP(t, s.base, "POST", path, body, s.owner, 201, "")
	previous := decoded[struct{ Secret string }](t, raw)
	stop()
	rollback()
	migrate("down")
	migrate("up")
	migrateAll(t, migration)
	addr, _, _ = startServer(t, generousLimits...)
	a := newRoleAdmin(t, addr)
	session := a.signIn(t, "service-upgrade").AccessToken
	apiHTTP(t, a.base, "GET", s.path("projects"), "", previous.Secret, 401, "AUTH_UNAUTHENTICATED")
	apiHTTP(t, a.base, "POST", path, body, session, 201, "")
}
