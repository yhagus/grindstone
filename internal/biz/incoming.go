package biz

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/google/uuid"
)

const IncomingPrefix = "gs_in_"

type IncomingWebhook struct {
	ID, WorkspaceID, RuleID, IdentityID, ItemID string
	Digest                                      []byte
}

type incomingWriter interface {
	runRecorder
	ReplaceIncoming(context.Context, IncomingWebhook) error
	RevokeIncoming(context.Context, string) error
	AuthenticateIncoming(ctx context.Context, workspaceID, ruleID string, digest []byte) (IncomingWebhook, error)
	IncomingRun(ctx context.Context, ruleID, eventID string) (string, error)
}

// IssueIncoming fixes both the actor and the target before the sender receives a secret.
func (uc AutomationUsecase) IssueIncoming(ctx context.Context, actor Actor, workspaceID, ruleID, itemID string) (secret string, err error) {
	event := ruleEvent("incoming.issue", workspaceID, map[string]any{"rule_id": ruleID})
	defer func() { uc.Audit.Result(ctx, event, err) }()
	raw, digest := NewOpaqueToken()
	err = uc.change(ctx, actor, workspaceID, ruleID, func(w AutomationWriter, state AccessState, _ Workspace, r AutomationRule) error {
		if !r.Enabled || r.Definition.Trigger.Kind != OnWebhook {
			return Forbidden
		}
		if err := requireDelegated(ctx, w, actor, r, r.Place, nil); err != nil {
			return err
		}
		item, err := w.WorkItem(ctx, r.WorkspaceID, itemID)
		if err != nil {
			return err
		}
		if !state.DecideOn(actor.UserID, item.resource()).Allows(ViewWorkItem) {
			return NotFound
		}
		if err := requireChangeable(ctx, w, item); err != nil {
			return err
		}
		// A condition need not hold yet, but the item must be accessible to the rule.
		r.Definition.Filter = nil
		chosen, err := r.chooses(ctx, w, nil, time.Now(), item.ID, r.actor())
		if err != nil {
			return err
		}
		if !chosen {
			return Forbidden
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		return w.ReplaceIncoming(ctx, IncomingWebhook{ID: id.String(), RuleID: r.ID, WorkspaceID: r.WorkspaceID, IdentityID: r.IdentityID, ItemID: item.ID, Digest: digest})
	})
	if err != nil {
		return "", err
	}
	return IncomingPrefix + raw, nil
}

func (uc AutomationUsecase) RevokeIncoming(ctx context.Context, actor Actor, workspaceID, ruleID string) (err error) {
	event := ruleEvent("incoming.revoke", workspaceID, map[string]any{"rule_id": ruleID})
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.change(ctx, actor, workspaceID, ruleID, func(w AutomationWriter, _ AccessState, _ Workspace, r AutomationRule) error {
		return w.RevokeIncoming(ctx, r.ID)
	})
}

// ReceiveIncoming checks the secret before taking the workspace lock and again after waiting
// for any revocation. The receipt, run and outbox message commit together.
func (uc AutomationUsecase) ReceiveIncoming(ctx context.Context, workspaceID, ruleID, eventID, secret string) (runID string, err error) {
	digest := sha256.Sum256([]byte(secret))
	err = uc.Repo.WithAutomationTransaction(ctx, func(w AutomationWriter) error {
		binding, err := w.AuthenticateIncoming(ctx, workspaceID, ruleID, digest[:])
		if err != nil {
			return err
		}
		actor := Actor{Identity: AutomationIdentity, UserID: binding.IdentityID}
		if _, err := LockForChange(ctx, w, actor, binding.WorkspaceID); err != nil {
			return err
		}
		if _, err := w.AuthenticateIncoming(ctx, workspaceID, ruleID, digest[:]); err != nil {
			return err
		}
		rule, err := findRule(ctx, w, binding.WorkspaceID, binding.RuleID)
		if err != nil {
			return err
		}
		if !rule.Enabled || rule.IdentityID != binding.IdentityID || rule.Definition.Trigger.Kind != OnWebhook {
			return Forbidden
		}
		runID, err = w.IncomingRun(ctx, rule.ID, eventID)
		if err != nil || runID != "" {
			return err
		}
		receipt, err := uuid.NewV7()
		if err != nil {
			return err
		}
		run, err := new(chainStart).run(rule, WorkItemActivity{ID: receipt.String(), WorkspaceID: rule.WorkspaceID, ItemID: binding.ItemID, At: time.Now().UTC()}, "")
		if err != nil {
			return err
		}
		run.IncomingID, run.IncomingEventID = binding.ID, eventID
		reason, err := run.obstacle(ctx, w)
		if err != nil {
			return err
		}
		if reason != "" && reason != FilterUnmet {
			return Forbidden
		}
		runID = run.ID
		return recordRuns(ctx, w, uc.Outbox, rule.WorkspaceID, []AutomationRun{run})
	})
	return runID, err
}
