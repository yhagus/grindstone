package migration_test

import (
	"strings"
	"testing"
)

func testIncoming(t *testing.T, a identityAdmin) {
	h := a.newWorkplace(t, "incoming", "INCOMING")
	item := h.newItem(t, h.list.ID, "Release", "")
	rule := h.newRule(t, "Deploy", `"enabled":true`, acting(`{"kind":"webhook.received"}`, "", remark), granting(remarking()...))
	path := h.path("automation-rules/" + rule.ID + "/incoming")
	_, member := h.member(t, "incoming-member", h.roles(t)["Member"])
	apiHTTP(t, h.base, "POST", path, `{"itemId":"`+item.ID+`"}`, member, 403, "AUTH_FORBIDDEN")
	b, _ := apiHTTP(t, h.base, "POST", path, `{"itemId":"`+item.ID+`"}`, h.owner, 201, "")
	apiHTTP(t, h.base, "DELETE", path, "", member, 403, "AUTH_FORBIDDEN")
	credential := decoded[struct{ Secret string }](t, b)
	const event = `{"eventId":"bed7dc67-49b0-467a-8be2-cf60d944bb01"}`
	deliver := func() string {
		b, _ := apiHTTP(t, h.base, "POST", path+"/events", event, credential.Secret, 200, "")
		return decoded[struct{ RunID string }](t, b).RunID
	}
	id := deliver()
	h.settle(t)
	if id == "" || deliver() != id {
		t.Fatal("retry did not identify the same run")
	}
	h.settle(t)
	h.requireThreads(t, h.owner, item.ID, "Ready")
	run, trace := h.readRun(t, h.owner, id, 200, "")
	run.require(t, "Deploy on INCOMING-1: done", "1 done", "finished")

	if strings.Contains(trace, credential.Secret) || !strings.Contains(trace, "bed7dc67-49b0-467a-8be2-cf60d944bb01") || run.Run.Initiator != nil || run.Run.IdentityID == "" {
		t.Fatal("expected a redacted receipt under the rule identity")
	}
	const second = `{"eventId":"9ffb0416-d3f4-4120-8520-35a7e4094291"}`
	send := func(body, token string, status int, code string) string {
		t.Helper()
		b, _ := apiHTTP(t, h.base, "POST", path+"/events", body, token, status, code)
		return decoded[struct{ RunID string }](t, b).RunID
	}
	for _, token := range []string{"", h.owner, "gs_in_forged"} {
		send(second, token, 401, "AUTH_UNAUTHENTICATED")
	}
	for _, field := range []string{"workspaceId", "ruleId", "identityId", "itemId", "actions", "eventId"} {
		send(strings.TrimSuffix(second, "}")+`,"`+field+`":"private"}`, credential.Secret, 400, "BAD_REQUEST")
	}
	send(`{"eventId":"wrong"}`, credential.Secret, 400, "VALIDATION_FAILED")
	other := h.newRule(t, "Other", `"enabled":true`, acting(`{"kind":"webhook.received"}`, "", remark), granting(remarking()...))
	apiHTTP(t, h.base, "POST", h.path("automation-rules/"+other.ID+"/incoming/events"), second, credential.Secret, 401, "AUTH_UNAUTHENTICATED")
	rule, _ = h.editRule(t, h.owner, rule, `"enabled":false`, 200, "")
	send(second, credential.Secret, 403, "AUTH_FORBIDDEN")
	rule, _ = h.editRule(t, h.owner, rule, `"enabled":true`, 200, "")
	h.requireRuns(t, h.owner, "work-items/"+item.ID, "Deploy on INCOMING-1: done")
	t.Run("grant withdrawn before execution", func(t *testing.T) {
		a.state.DelayEvents(t, "automation.run")
		id := send(second, credential.Secret, 200, "")
		rule, _ = h.editRule(t, h.owner, rule, granting(all("work_item.view")...), 200, "")
		a.state.MakeAllDue(t, "automation.run")
		h.settle(t)
		run, _ := h.readRun(t, h.owner, id, 200, "")
		run.require(t, "Deploy on INCOMING-1: skipped missing_grant", "skipped", "finished")
		h.requireThreads(t, h.owner, item.ID, "Ready")
	})
	apiHTTP(t, h.base, "DELETE", path, "", h.owner, 204, "")
	send(second, credential.Secret, 401, "AUTH_UNAUTHENTICATED")
	h.newRule(t, "Internal", `"enabled":true`, acting(onCreation, "", remark), granting(remarking()...))
	internal := h.newItem(t, h.list.ID, "Ordinary work", "")
	h.settle(t)
	h.requireThreads(t, h.owner, internal.ID, "Ready")
	rule, _ = h.editRule(t, h.owner, rule, granting(remarking()...), 200, "")
	b, _ = apiHTTP(t, h.base, "POST", path, `{"itemId":"`+item.ID+`"}`, h.owner, 201, "")
	renewed := decoded[struct{ Secret string }](t, b)
	if send(event, renewed.Secret, 200, "") != id {
		t.Fatal("a replacement credential forgot a prior delivery")
	}
	rule, _ = h.editRule(t, h.owner, rule, acting(onCreation, "", remark), 200, "")
	h.editRule(t, h.owner, rule, acting(`{"kind":"webhook.received"}`, "", remark), 200, "")
	send(second, renewed.Secret, 401, "AUTH_UNAUTHENTICATED")
}
