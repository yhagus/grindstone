package biz

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

const WebhookJob = "webhook.send"

type WebhookResult struct {
	Outcome    string
	StatusCode int
	Retry      bool
}

type WebhookDeliveryRepo interface {
	QueueWebhooks(context.Context, *Outbox, int) error
	BeginWebhook(context.Context, OutboxEvent) (WebhookEvent, Webhook, string, error)
	FinishWebhook(ctx context.Context, jobID, attemptID, state string, result WebhookResult) error
}

type WebhookDelivery struct {
	Repo     WebhookDeliveryRepo
	Outbox   *Outbox
	Send     func(context.Context, string, []byte, []byte) WebhookResult
	Interval time.Duration
	Logger   *slog.Logger
}

// Run recovers pending events, including ones committed by an older API.
func (d WebhookDelivery) Run(ctx context.Context) error {
	repeat(ctx, d.Interval, d.Logger, "webhook dispatch failed", func(ctx context.Context) error {
		return d.Repo.QueueWebhooks(ctx, d.Outbox, dispatchBatch)
	})
	return nil
}

func (d WebhookDelivery) Deliver(ctx context.Context, job OutboxEvent) error {
	event, hook, attempt, err := d.Repo.BeginWebhook(ctx, job)
	if err != nil {
		return err
	}
	if attempt == "" {
		return ErrStale
	}
	result := d.send(ctx, event, hook)
	state := "failed"
	if result.Outcome == "delivered" {
		state = "delivered"
	} else if result.Retry {
		state = "pending"
	}
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := d.Repo.FinishWebhook(finish, job.ID, attempt, state, result); err != nil {
		return err
	}
	if result.Retry {
		return errors.New("webhook delivery failed")
	}
	if state == "failed" {
		return ErrUndeliverable
	}
	return nil
}

func (d WebhookDelivery) GiveUp(ctx context.Context, job OutboxEvent) error {
	return d.Repo.FinishWebhook(ctx, job.ID, "", "failed", WebhookResult{Outcome: "interrupted"})
}

// Keep the wire format independent of mutable delivery state and private access facts.
type webhookPayload struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspaceId"`
	Group       string    `json:"group"`
	ResourceID  string    `json:"resourceId"`
	ProjectID   string    `json:"projectId,omitempty"`
	StatusID    string    `json:"statusId,omitempty"`
	Action      string    `json:"action"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (d WebhookDelivery) send(ctx context.Context, e WebhookEvent, h Webhook) WebhookResult {
	bad := WebhookResult{Outcome: "unreadable"}
	address, err := d.Outbox.open("webhook-url:"+h.ID, h.Destination)
	if err != nil {
		return bad
	}
	defer clear(address)
	key, err := d.Outbox.open("webhook-key:"+h.ID, h.SigningKey)
	if err != nil {
		return bad
	}
	defer clear(key)
	body, err := json.Marshal(webhookPayload{e.ID, e.WorkspaceID, e.EventGroup, e.ResourceID, e.ProjectID, e.StatusID, e.Action, e.CreatedAt.UTC()})
	if err != nil {
		return bad
	}
	return d.Send(ctx, string(address), key, body)
}
