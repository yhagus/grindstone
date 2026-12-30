package data

import (
	"context"

	"grindstone/internal/biz"
)

func (w workspaceWriter) ReplaceIncoming(ctx context.Context, hook biz.IncomingWebhook) error {
	if err := w.RevokeIncoming(ctx, hook.RuleID); err != nil {
		return err
	}
	return w.tx.WithContext(ctx).Table("incoming_webhooks").Create(&hook).Error
}

func (w workspaceWriter) RevokeIncoming(ctx context.Context, ruleID string) error {
	return w.tx.WithContext(ctx).Table("incoming_webhooks").Where("rule_id = ?", ruleID).Delete(&biz.IncomingWebhook{}).Error
}

func (w workspaceWriter) AuthenticateIncoming(ctx context.Context, workspaceID, ruleID string, digest []byte) (biz.IncomingWebhook, error) {
	var hook biz.IncomingWebhook
	err := w.tx.WithContext(ctx).Table("incoming_webhooks").Select("id, workspace_id, rule_id, identity_id, item_id").Where("workspace_id = ? AND rule_id = ? AND digest = ?", workspaceID, ruleID, digest).Scan(&hook).Error
	if err == nil && hook.ID == "" {
		return hook, biz.Unauthenticated
	}
	return hook, err
}

func (w workspaceWriter) IncomingRun(ctx context.Context, ruleID, eventID string) (string, error) {
	var id string
	err := w.tx.WithContext(ctx).Table("automation_runs").Select("id").Where("rule_id = ? AND incoming_event_id = ?", ruleID, eventID).Scan(&id).Error
	return id, err
}
