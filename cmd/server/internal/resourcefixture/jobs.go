package resourcefixture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"google.golang.org/protobuf/encoding/protojson"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
	"grindstone/internal/service"
)

// The kinds of the outbox events of this package.
const (
	// itemChanged is recorded by every change of an item.
	itemChanged = "fixture_item_changed"
	// changeRequested asks a worker to change an item.
	changeRequested = "fixture_item_change"
)

// queuedChange is a change that a worker makes for the actor.
type queuedChange struct {
	Actor biz.Actor
	// Request is a ChangeItemRequest.
	Request json.RawMessage
}

// QueueChange hands the change to a worker.
func (s *Service) QueueChange(ctx context.Context, in *ChangeItemRequest) (*QueueChangeResponse, error) {
	request, err := protojson.Marshal(in)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(queuedChange{Actor: service.CurrentActor(ctx), Request: request})
	if err != nil {
		return nil, err
	}
	out := &QueueChangeResponse{}
	err = s.Store.WithAccessTransaction(ctx, func(_ *gorm.DB, w biz.AccessWriter) (err error) {
		out.EventId, err = s.Outbox.Record(ctx, w, biz.OutboxMessage{Kind: changeRequested, Payload: payload})
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Handlers returns the consumers of the events of this package.
func (s *Service) Handlers() map[string]biz.OutboxHandler {
	return map[string]biz.OutboxHandler{
		changeRequested: s.runChange,
		// Tests only count these events.
		itemChanged: func(context.Context, biz.OutboxEvent) error { return nil },
	}
}

// runChange makes a queued change if the actor may make it now.
func (s *Service) runChange(ctx context.Context, e biz.OutboxEvent) error {
	var queued queuedChange
	if err := json.Unmarshal(e.Payload, &queued); err != nil {
		return fmt.Errorf("%w: unreadable change", biz.ErrUndeliverable)
	}
	in := &ChangeItemRequest{}
	if err := protojson.Unmarshal(queued.Request, in); err != nil {
		return fmt.Errorf("%w: unreadable change", biz.ErrUndeliverable)
	}
	err := s.Store.WithAccessTransaction(ctx, func(tx *gorm.DB, w biz.AccessWriter) error {
		first := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&finishedJob{ID: e.ID})
		if first.Error != nil || first.RowsAffected == 0 {
			return first.Error
		}
		return s.change(ctx, tx, w, queued.Actor, in)
	})
	var refused biz.Failure
	if errors.As(err, &refused) {
		// Another attempt could only succeed with rights that the actor gets later.
		return fmt.Errorf("%w: %w", biz.ErrUndeliverable, refused)
	}
	return err
}
