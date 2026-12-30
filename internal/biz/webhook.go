package biz

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	WebhookPending       Failure = "WEBHOOK_PENDING"
	InvalidWebhookURL    Failure = "INVALID_WEBHOOK_URL"
	InvalidWebhookStatus Failure = "INVALID_WEBHOOK_STATUS"
)

// Webhook stores the receiver's origin for display. The path and signing material
// are bound to this subscription, and only delivery needs to decrypt them.
type Webhook struct {
	ID, WorkspaceID, UserID, Origin, ProjectID, StatusID string
	Groups                                               []string
	Enabled                                              bool
	Destination, SigningKey                              []byte
}

type WebhookWriter interface {
	workspaceLocker
	RotateWebhook(ctx context.Context, workspaceID, userID, id string, key []byte) error
	DisableWebhook(ctx context.Context, workspaceID, id string) error
	InsertWebhook(context.Context, Webhook) error
	RedeliverWebhook(ctx context.Context, actor Actor, workspaceID, id, eventID string) error
}

type WebhookRepo interface {
	accessReader
	WithWebhookTransaction(context.Context, func(WebhookWriter) error) error
	WebhookEvents(ctx context.Context, actor Actor, workspaceID, id string, offset, limit int) ([]WebhookHistory, int64, error)
	Webhooks(ctx context.Context, actor Actor, workspaceID string, offset, limit int) ([]Webhook, int64, error)
}

type WebhookUsecase struct {
	Repo   WebhookRepo
	Audit  *Auditor
	Outbox *Outbox
}

func (uc WebhookUsecase) Create(ctx context.Context, actor Actor, h Webhook, address string) (id, secret string, err error) {
	event := AuditEvent{Action: "webhook.create", TargetType: "webhook", Details: map[string]any{"workspace_id": h.WorkspaceID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" && u.Scheme != "http" || u.User != nil || strings.ContainsAny(address, "?#") {
		return "", "", InvalidWebhookURL
	}
	key, err := uuid.NewV7()
	if err != nil {
		return "", "", err
	}
	h.ID, h.UserID, h.Origin, h.Enabled = key.String(), actor.UserID, u.Scheme+"://"+u.Host, true
	secret, _ = NewOpaqueToken()
	h.SigningKey = uc.Outbox.seal("webhook-key:"+h.ID, []byte(secret))
	h.Destination = uc.Outbox.seal("webhook-url:"+h.ID, []byte(address))
	err = uc.Repo.WithWebhookTransaction(ctx, func(w WebhookWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, h.WorkspaceID, UpdateWorkspace); err != nil {
			return err
		}
		if h.ProjectID != "" {
			s, err := w.ActorAccess(ctx, actor, h.WorkspaceID, h.ProjectID)
			if err != nil {
				return err
			}
			if s.Scopes[h.ProjectID].Kind != ProjectScope || !s.Decide(actor.UserID, h.ProjectID).Allows(ViewFolder) {
				return NotFound
			}
		}
		if h.StatusID != "" && !slices.Contains(h.Groups, "transition") {
			return InvalidWebhookStatus
		}
		return w.InsertWebhook(ctx, h)
	})
	if err != nil {
		return "", "", err
	}
	event.TargetID = h.ID
	return h.ID, secret, nil
}

func (uc WebhookUsecase) List(ctx context.Context, actor Actor, workspaceID string, offset, limit int) ([]Webhook, int64, error) {
	return uc.Repo.Webhooks(ctx, actor, workspaceID, offset, limit)
}

func (uc WebhookUsecase) Rotate(ctx context.Context, actor Actor, workspaceID, id string) (string, error) {
	secret, _ := NewOpaqueToken()
	err := uc.Repo.WithWebhookTransaction(ctx, func(w WebhookWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, workspaceID, UpdateWorkspace); err != nil {
			return err
		}
		return w.RotateWebhook(ctx, workspaceID, actor.UserID, id, uc.Outbox.seal("webhook-key:"+id, []byte(secret)))
	})
	uc.Audit.Result(ctx, AuditEvent{Action: "webhook.rotate", TargetType: "webhook", TargetID: id, Details: map[string]any{"workspace_id": workspaceID}}, err)
	if err != nil {
		return "", err
	}
	return secret, nil
}

func (uc WebhookUsecase) Disable(ctx context.Context, actor Actor, workspaceID, id string) error {
	err := uc.Repo.WithWebhookTransaction(ctx, func(w WebhookWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, workspaceID, UpdateWorkspace); err != nil {
			return err
		}
		return w.DisableWebhook(ctx, workspaceID, id)
	})
	uc.Audit.Result(ctx, AuditEvent{Action: "webhook.disable", TargetType: "webhook", TargetID: id, Details: map[string]any{"workspace_id": workspaceID}}, err)
	return err
}

// WebhookEvent identifies a committed change. PersonID, ActivityID, ItemID and
// PageID are for access checks only. Never serialize the entire record.
type WebhookEvent struct {
	ID, WebhookID, WorkspaceID, EventGroup, ResourceID, ProjectID, StatusID, Action, State string
	PersonID, ActivityID, ItemID, PageID                                                   string
	CreatedAt                                                                              time.Time
}

type WebhookReader interface {
	AutomationSnapshot
	PageAccessReader
	ActivityVisible(ctx context.Context, id string, view ActivityView) (bool, error)
}

// Visible checks both the authority to configure receivers and the current
// resource. Use the same check before recording, displaying and sending.
func (e WebhookEvent) Visible(ctx context.Context, r WebhookReader, userID string) (bool, error) {
	err := e.requireVisible(ctx, r, Actor{UserID: userID, Identity: StaffIdentity})
	if errors.Is(err, NotFound) || errors.Is(err, Forbidden) {
		return false, nil
	}
	return err == nil, err
}

func (e WebhookEvent) requireVisible(ctx context.Context, r WebhookReader, actor Actor) error {
	if err := requirePermission(ctx, r, actor, e.WorkspaceID, e.WorkspaceID, UpdateWorkspace); err != nil {
		return err
	}
	if e.PageID != "" {
		page, _, err := RequirePage(ctx, r, actor, e.WorkspaceID, e.PageID)
		if err != nil {
			return err
		}
		if page.ProjectID != e.ProjectID {
			return NotFound
		}
		return nil
	}
	if e.ItemID == "" {
		if e.EventGroup == "membership" {
			return nil
		}
		return requirePermission(ctx, r, actor, e.WorkspaceID, e.ProjectID, ViewFolder)
	}
	item, err := r.WorkItem(ctx, e.WorkspaceID, e.ItemID)
	if err != nil {
		return err
	}
	if item.ProjectID != e.ProjectID {
		return NotFound
	}
	i, err := reachWorkItem(ctx, r, actor, item)
	if err != nil {
		return err
	}
	switch e.EventGroup {
	case "transition", "approval":
		if !i.Views(StatusItemField) {
			return Forbidden
		}
	case "time_entry":
		if e.PersonID != actor.UserID && !i.rights.Allows(ViewOthersTime) {
			return Forbidden
		}
	case "work_item":
		if e.Action == string(ItemUpdated) {
			defined, err := r.CustomFields(ctx, e.WorkspaceID)
			if err != nil {
				return err
			}
			visible, err := r.ActivityVisible(ctx, e.ActivityID, i.rights.activityView(defined))
			if err != nil {
				return err
			}
			if !visible {
				return Forbidden
			}
		}
	case "automation":
		workspace, err := r.MemberWorkspace(ctx, e.WorkspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, e.WorkspaceID)
		if err != nil {
			return err
		}
		runs, err := VisibleWebhookRuns(ctx, r, state, actor, workspace, []string{e.ResourceID})
		if err != nil {
			return err
		}
		if len(runs) != 1 {
			return Forbidden
		}
	}
	return nil
}

type WebhookHistory struct {
	WebhookEvent
	Attempts []WebhookAttempt
}

type WebhookAttempt struct {
	ID, EventID, Outcome string
	StartedAt            time.Time
	Manual               bool
	StatusCode           int
}

func (uc WebhookUsecase) Redeliver(ctx context.Context, actor Actor, workspaceID, id, eventID string) error {
	err := uc.Repo.WithWebhookTransaction(ctx, func(w WebhookWriter) error {
		if _, err := lockWorkspaceFor(ctx, w, actor, workspaceID, UpdateWorkspace); err != nil {
			return err
		}
		return w.RedeliverWebhook(ctx, actor, workspaceID, id, eventID)
	})
	uc.Audit.Result(ctx, AuditEvent{Action: "webhook.redeliver", TargetType: "webhook", TargetID: id, Details: map[string]any{"workspace_id": workspaceID, "event_id": eventID}}, err)
	return err
}

// VisibleWebhookRuns applies the same rule, reference, filter and outcome
// visibility as run history to a bounded set of candidate deliveries.
func VisibleWebhookRuns(ctx context.Context, r AutomationSnapshot, state AccessState, actor Actor, workspace Workspace, ids []string) ([]string, error) {
	runs, _, err := reachedRuns(ctx, r, state, actor, workspace, RunQuery{RunIDs: ids, Limit: len(ids)})
	if err != nil {
		return nil, err
	}
	var visible []string
	for _, run := range runs {
		if !run.Rule.Hidden && run.State != RunWithheld {
			visible = append(visible, run.ID)
		}
	}
	return visible, nil
}

// WebhookItemAccess describes the work item events visible in a scope for
// each combination of the two conditional grants.
type WebhookItemAccess struct {
	ScopeID                               string
	Created, Assigned, Status, OthersTime bool
	ActivityView
}

func (s AccessState) WebhookItems(userID string, defined []CustomField) []WebhookItemAccess {
	access := []WebhookItemAccess{}
	for id := range s.Scopes {
		for _, created := range []bool{false, true} {
			for _, assigned := range []bool{false, true} {
				item := Resource{Kind: WorkItemResource, ScopeID: id}
				if created {
					item.CreatorID = userID
				}
				if assigned {
					item.AssigneeIDs = []string{userID}
				}
				d := s.DecideOn(userID, item)
				if d.Allows(ViewWorkItem) {
					access = append(access, WebhookItemAccess{ScopeID: id, Created: created, Assigned: assigned, Status: d.viewsItemField(StatusItemField), OthersTime: d.Allows(ViewOthersTime), ActivityView: d.activityView(defined)})
				}
			}
		}
	}
	return access
}
