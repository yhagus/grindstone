package data

import (
	"context"
	"encoding/json"
	"time"

	"grindstone/internal/biz"
)

type auditEvent struct {
	ID         string
	OccurredAt time.Time
	Action     string
	Outcome    string
	Reason     *string
	ActorID    *string
	SessionID  *string
	TargetType *string
	TargetID   *string
	IP         *string
	RequestID  *string
	TraceID    *string
	Details    string
}

// AppendAudit stores e. Empty fields are stored as NULL.
func (s *Store) AppendAudit(ctx context.Context, e biz.AuditEvent) error {
	details := []byte("{}")
	if len(e.Details) > 0 {
		var err error
		if details, err = json.Marshal(e.Details); err != nil {
			return err
		}
	}
	return s.db.WithContext(ctx).Create(&auditEvent{
		ID: e.ID, OccurredAt: e.OccurredAt, Action: string(e.Action), Outcome: string(e.Outcome),
		Reason: optional(e.Reason), ActorID: optional(e.ActorID), SessionID: optional(e.SessionID),
		TargetType: optional(e.TargetType), TargetID: optional(e.TargetID), IP: optional(e.IP),
		RequestID: optional(e.RequestID), TraceID: optional(e.TraceID), Details: string(details),
	}).Error
}

// optional maps an empty string to NULL.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// AuditEventsForExport reads the installation audit stream, without session
// IDs or sign-in data. The bounds, when present, are inclusive UTC dates.
func (s *Store) AuditEventsForExport(ctx context.Context, from, to string, limit int) ([]biz.AuditEvent, error) {
	db := s.db.WithContext(ctx).Omit("session_id")
	if from != "" {
		db = db.Where("occurred_at >= ?::date::timestamp AT TIME ZONE 'UTC'", from)
	}
	if to != "" {
		db = db.Where("occurred_at < (?::date + 1)::timestamp AT TIME ZONE 'UTC'", to)
	}
	var rows []auditEvent
	if err := db.Order("occurred_at DESC,id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	events := make([]biz.AuditEvent, len(rows))
	for i, row := range rows {
		events[i] = biz.AuditEvent{ID: row.ID, OccurredAt: row.OccurredAt, Action: biz.AuditAction(row.Action), Outcome: biz.AuditOutcome(row.Outcome), Reason: valueOf(row.Reason),
			TargetType: valueOf(row.TargetType), TargetID: valueOf(row.TargetID), AuditContext: biz.AuditContext{ActorID: valueOf(row.ActorID), IP: valueOf(row.IP), RequestID: valueOf(row.RequestID), TraceID: valueOf(row.TraceID)}}
		if err := json.Unmarshal([]byte(row.Details), &events[i].Details); err != nil {
			return nil, err
		}
	}
	return events, nil
}

// RecentAuditEvents selects only the metadata shown on the health dashboard.
func (s *Store) RecentAuditEvents(ctx context.Context) ([]biz.AuditEvent, error) {
	var rows []auditEvent
	if err := s.db.WithContext(ctx).Select("occurred_at, action, outcome, actor_id, request_id").
		Order("occurred_at DESC, id DESC").Limit(25).Find(&rows).Error; err != nil {
		return nil, err
	}
	events := make([]biz.AuditEvent, len(rows))
	for i, row := range rows {
		events[i] = biz.AuditEvent{
			OccurredAt: row.OccurredAt, Action: biz.AuditAction(row.Action), Outcome: biz.AuditOutcome(row.Outcome),
			AuditContext: biz.AuditContext{ActorID: valueOf(row.ActorID), RequestID: valueOf(row.RequestID)},
		}
	}
	return events, nil
}
