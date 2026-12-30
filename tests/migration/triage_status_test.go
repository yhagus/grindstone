package migration_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// triageStatus is a status as every member of its workspace sees it.
type triageStatus struct {
	ID, Kind, Name, Color string
	UpdatedAt             time.Time
}

// seededTriage are the statuses of a new workspace, as "kind Name color".
var seededTriage = []string{"submitted Submitted #0091ff", "under_review Under Review #3451b2", "needs_information Needs Information #ffc53d", "snoozed Snoozed #646464",
	"duplicate Duplicate #8e4ec6", "rejected Rejected #c62a2f", "accepted Accepted #299764"}

func (s team) triageStatuses(t *testing.T, token string) []triageStatus {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "GET", s.path("triage-statuses"), "", token, 200, "")
	return decoded[[]triageStatus](t, b)
}

func (s team) requireTriageStatuses(t *testing.T, want ...string) {
	t.Helper()
	got := []string{}
	for _, status := range s.triageStatuses(t, s.owner) {
		got = append(got, status.Kind+" "+status.Name+" "+status.Color)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the triage statuses are\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// restyle asks for changes, written as JSON members, of the status as the owner of token last saw it.
func (s team) restyle(t *testing.T, token string, from triageStatus, changes string, status int, code string) (triageStatus, []byte) {
	t.Helper()
	b, _ := apiHTTP(t, s.base, "PATCH", s.path("triage-statuses/"+from.ID), `{"updatedAt":"`+written(from.UpdatedAt)+`",`+changes+`}`, token, status, code)
	return decoded[triageStatus](t, b), b
}

func triageIDs(statuses []triageStatus) []string {
	ids := []string{}
	for _, status := range statuses {
		ids = append(ids, status.ID)
	}
	return ids
}

// testTriageStatuses customizes the statuses of a workspace and seeds again.
func testTriageStatuses(t *testing.T, a identityAdmin) {
	s := a.newTeam(t, "triage-naming")
	s.requireTriageStatuses(t, seededTriage...)
	statuses := s.triageStatuses(t, s.owner)
	for _, status := range statuses {
		if parsed, err := uuid.Parse(status.ID); err != nil || parsed.Version() != 7 || status.UpdatedAt.IsZero() {
			t.Errorf("the status is %+v, want a UUIDv7 and a date", status)
		}
	}
	seen := a.audited(t)
	renamed, _ := s.restyle(t, s.owner, statuses[1], `"name":" Being read ","color":"#ffffff"`, 200, "")
	if renamed.ID != statuses[1].ID || renamed.Kind != "under_review" || renamed.Name != "Being read" || renamed.Color != "#ffffff" || !renamed.UpdatedAt.After(statuses[1].UpdatedAt) {
		t.Errorf("renamed to %+v, want the same kind with another name and color", renamed)
	}
	s.restyle(t, s.owner, statuses[1], `"name":"Late"`, 409, "TRIAGE_STATUS_CHANGED")
	s.restyle(t, s.owner, renamed, `"name":"Accepted"`, 409, "TRIAGE_STATUS_NAME_TAKEN")
	_, b := s.restyle(t, s.owner, renamed, `"name":" ","color":"red"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "color", "name")
	// The kind is no field of an edit, and there is nothing to add or delete.
	_, b = s.restyle(t, s.owner, renamed, `"kind":"accepted"`, 400, "VALIDATION_FAILED")
	requireFields(t, b, "kind")

	before := triageIDs(statuses)
	after := slices.Clone(before)
	slices.Reverse(after)
	order := s.path("triage-statuses/order")
	b, _ = apiHTTP(t, a.base, "PUT", order, orderBody(after[1:], before), s.owner, 400, "VALIDATION_FAILED")
	requireFields(t, b, "ids")
	apiHTTP(t, a.base, "PUT", order, orderBody(after, before), s.owner, 200, "")
	apiHTTP(t, a.base, "PUT", order, orderBody(before, before), s.owner, 409, "TRIAGE_STATUS_CHANGED")
	customized := []string{"accepted Accepted #299764", "rejected Rejected #c62a2f", "duplicate Duplicate #8e4ec6", "snoozed Snoozed #646464",
		"needs_information Needs Information #ffc53d", "under_review Being read #ffffff", "submitted Submitted #0091ff"}
	s.requireTriageStatuses(t, customized...)
	if out, err := exec.CommandContext(t.Context(), "make", "db-seed").CombinedOutput(); err != nil {
		t.Fatalf("seed: %v\n%s", err, out)
	}
	s.requireTriageStatuses(t, customized...)
	requireAudit(t, a, seen, "triage_status.update",
		"success "+s.w.ID+` {"name": "Being read", "color": "#ffffff", "status_id": "`+renamed.ID+`"}`,
		"failure TRIAGE_STATUS_CHANGED "+s.w.ID+` {"name": "Late", "status_id": "`+renamed.ID+`"}`,
		"failure TRIAGE_STATUS_NAME_TAKEN "+s.w.ID+` {"name": "Accepted", "status_id": "`+renamed.ID+`"}`)

	_, member := s.member(t, "triage-naming-ada", s.roles(t)["Member"])
	_, stranger := a.newTeam(t, "triage-naming-elsewhere").member(t, "triage-naming-bob")
	if got := s.triageStatuses(t, member); len(got) != 7 {
		t.Errorf("a member finds %d statuses, want 7", len(got))
	}
	s.restyle(t, member, renamed, `"name":"Mine"`, 403, "AUTH_FORBIDDEN")
	apiHTTP(t, a.base, "PUT", order, orderBody(before, after), member, 403, "AUTH_FORBIDDEN")
	s.restyle(t, stranger, renamed, `"name":"Mine"`, 404, "NOT_FOUND")
	apiHTTP(t, a.base, "GET", s.path("triage-statuses"), "", stranger, 404, "NOT_FOUND")
}
