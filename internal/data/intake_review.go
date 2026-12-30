package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// intakeEventRow is a row of intake_request_events with the name of its actor.
type intakeEventRow struct {
	ID           string
	Kind         biz.IntakeEventKind
	StatusBefore biz.TriageKind
	StatusAfter  biz.TriageKind
	ActorID      *string
	ActorName    *string
	Message      string
	SnoozedUntil *time.Time
	CreatedAt    time.Time
}

// intakeMessageRow is a row of intake_request_messages with the name of its author.
type intakeMessageRow struct {
	ID         string
	AuthorID   *string
	AuthorName *string
	Body       string
	IsQuestion bool
	CreatedAt  time.Time
}

// WithIntakeReviewReader implements biz.IntakeReviewRepo.
func (s *Store) WithIntakeReviewReader(ctx context.Context, fn func(biz.IntakeReviewReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithIntakeReviewTransaction runs fn in a transaction covering the review of intake requests and the work items
// that they become.
func (s *Store) WithIntakeReviewTransaction(ctx context.Context, fn func(biz.IntakeReviewWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// IntakeMessages implements biz.IntakeReviewReader.
func (s *Store) IntakeMessages(ctx context.Context, workspaceID, requestID string, offset, limit int) ([]biz.IntakeMessage, int, error) {
	about := func() *gorm.DB {
		return s.db.WithContext(ctx).Table("intake_request_messages AS message").Where("message.workspace_id = ? AND message.request_id = ?", workspaceID, requestID)
	}
	var total int64
	if err := about().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []intakeMessageRow
	err := about().Select("message.*, users.name AS author_name").Joins("LEFT JOIN users ON users.id = message.author_id").
		Order("message.created_at, message.id").Offset(offset).Limit(limit).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	messages := make([]biz.IntakeMessage, len(rows))
	for i, row := range rows {
		messages[i] = biz.IntakeMessage{ID: row.ID, Author: biz.NamedReference{ID: valueOf(row.AuthorID), Name: valueOf(row.AuthorName)}, Body: row.Body, Question: row.IsQuestion, CreatedAt: row.CreatedAt}
	}
	return messages, int(total), nil
}

// IntakeEvents implements biz.IntakeReviewReader.
func (s *Store) IntakeEvents(ctx context.Context, workspaceID, requestID string, limit int) ([]biz.IntakeEvent, error) {
	var rows []intakeEventRow
	err := s.db.WithContext(ctx).Table("intake_request_events AS event").Select("event.*, users.name AS actor_name").
		Joins("LEFT JOIN users ON users.id = event.actor_id").Where("event.workspace_id = ? AND event.request_id = ?", workspaceID, requestID).
		Order("event.created_at DESC, event.id DESC").Limit(limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	events := make([]biz.IntakeEvent, len(rows))
	for i, row := range rows {
		events[i] = biz.IntakeEvent{ID: row.ID, Kind: row.Kind, Before: row.StatusBefore, After: row.StatusAfter, Actor: biz.NamedReference{ID: valueOf(row.ActorID), Name: valueOf(row.ActorName)},
			Message: row.Message, SnoozedUntil: row.SnoozedUntil, CreatedAt: row.CreatedAt}
	}
	return events, nil
}

// DueIntakeSnoozes implements biz.IntakeReviewRepo.
func (s *Store) DueIntakeSnoozes(ctx context.Context, after string, limit int) ([]string, error) {
	query := s.db.WithContext(ctx).Table("intake_requests AS request").
		Joins("JOIN projects ON projects.id = request.project_id AND projects.deletion_id IS NULL AND projects.archived_at IS NULL").
		Where("request.status = ? AND request.snoozed_until <= CURRENT_TIMESTAMP", biz.TriageSnoozed)
	if after != "" {
		query = query.Where("request.id > ?", after)
	}
	var ids []string
	err := query.Order("request.id").Limit(limit).Pluck("request.id", &ids).Error
	return ids, err
}

// AcceptedIntakeRequest implements biz.WorkItemSnapshot.
func (s *Store) AcceptedIntakeRequest(ctx context.Context, workspaceID, itemID string) (string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Table("intake_requests").Where("workspace_id = ? AND work_item_id = ?", workspaceID, itemID).Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return "", err
	}
	return ids[0], nil
}

// IntakeReviewers implements biz.NotificationReader.
func (s *Store) IntakeReviewers(ctx context.Context, workspaceID, requestID string) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Raw(`SELECT taking_part.id FROM (
			SELECT actor_id AS id FROM intake_request_events WHERE workspace_id = @workspace AND request_id = @request
			UNION SELECT author_id FROM intake_request_messages WHERE workspace_id = @workspace AND request_id = @request
		) AS taking_part WHERE taking_part.id IS NOT NULL ORDER BY taking_part.id`, map[string]any{"workspace": workspaceID, "request": requestID}).Scan(&ids).Error
	return ids, err
}

func (w workspaceWriter) AcceptedIntakeRequest(ctx context.Context, workspaceID, itemID string) (string, error) {
	return (&Store{db: w.tx}).AcceptedIntakeRequest(ctx, workspaceID, itemID)
}

func (w workspaceWriter) IntakeRequestWorkspace(ctx context.Context, id string) (string, error) {
	var row intakeRequest
	err := w.tx.WithContext(ctx).Select("workspace_id").Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", biz.NotFound
	}
	return row.WorkspaceID, err
}

func (w workspaceWriter) RepeatedIntakeRequests(ctx context.Context, workspaceID, id string) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Raw(`WITH RECURSIVE chain AS (
			SELECT id, duplicate_request_id FROM intake_requests WHERE workspace_id = @workspace AND id = @id
			UNION SELECT repeated.id, repeated.duplicate_request_id FROM intake_requests AS repeated
			JOIN chain ON repeated.id = chain.duplicate_request_id WHERE repeated.workspace_id = @workspace
		) SELECT id FROM chain`, map[string]any{"workspace": workspaceID, "id": id}).Scan(&ids).Error
	return ids, err
}

func (w workspaceWriter) SaveIntakeReview(ctx context.Context, q biz.IntakeRequest) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteWide(q.WorkspaceID)
	return tx.Model(&intakeRequest{}).Where("workspace_id = ? AND id = ?", q.WorkspaceID, q.ID).UpdateColumns(map[string]any{"status": q.Status.Kind, "snoozed_until": q.SnoozedUntil,
		"duplicate_request_id": nullable(q.DuplicateRequestID), "duplicate_item_id": nullable(q.DuplicateItemID), "work_item_id": nullable(q.WorkItemID), "updated_at": nextUpdate()}).Error
}

func (w workspaceWriter) InsertIntakeEvent(ctx context.Context, q biz.IntakeRequest, e biz.IntakeEvent) error {
	return w.tx.WithContext(ctx).Table("intake_request_events").Create(map[string]any{"id": e.ID, "workspace_id": q.WorkspaceID, "request_id": q.ID, "kind": e.Kind,
		"status_before": e.Before, "status_after": e.After, "actor_id": nullable(e.Actor.ID), "message": e.Message, "snoozed_until": e.SnoozedUntil, "created_at": e.CreatedAt}).Error
}

func (w workspaceWriter) InsertIntakeMessage(ctx context.Context, q biz.IntakeRequest, m biz.IntakeMessage) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteWide(q.WorkspaceID)
	return tx.Table("intake_request_messages").Create(map[string]any{"id": m.ID, "workspace_id": q.WorkspaceID, "request_id": q.ID, "author_id": nullable(m.Author.ID),
		"body": m.Body, "is_question": m.Question, "created_at": m.CreatedAt}).Error
}
