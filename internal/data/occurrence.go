package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// occurrence is a row of recurring_work_item_occurrences.
type occurrence struct {
	ID, WorkspaceID, ScheduleID string
	ScheduledAt                 time.Time
	TimeZone                    string
	ItemID, Failure             *string
	RefusedFields               []biz.RefusedField `gorm:"serializer:json"`
	AttemptedAt                 time.Time
}

func (occurrence) TableName() string { return "recurring_work_item_occurrences" }

func newOccurrence(o biz.Occurrence) occurrence {
	row := occurrence{ID: o.ID, WorkspaceID: o.WorkspaceID, ScheduleID: o.ScheduleID, ScheduledAt: o.At, TimeZone: o.TimeZone, ItemID: nullable(o.ItemID),
		Failure: nullable(string(o.Failure)), RefusedFields: o.Refused, AttemptedAt: o.AttemptedAt}
	if row.RefusedFields == nil {
		row.RefusedFields = []biz.RefusedField{}
	}
	return row
}

func (row occurrence) entity() biz.Occurrence {
	return biz.Occurrence{ID: row.ID, WorkspaceID: row.WorkspaceID, ScheduleID: row.ScheduleID, At: row.ScheduledAt, TimeZone: row.TimeZone, ItemID: valueOf(row.ItemID),
		Failure: biz.OccurrenceFailure(valueOf(row.Failure)), Refused: row.RefusedFields, AttemptedAt: row.AttemptedAt}
}

// workItemSchedule is a row of work_item_schedules.
type workItemSchedule struct {
	ItemID, WorkspaceID string
	ScheduleID          *string
	ScheduleName        string
	ScheduledAt         time.Time
	TimeZone            string
}

// WithOccurrenceSnapshot implements biz.OccurrenceRepo.
func (s *Store) WithOccurrenceSnapshot(ctx context.Context, fn func(biz.OccurrenceSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithOccurrenceTransaction implements biz.OccurrenceRepo.
func (s *Store) WithOccurrenceTransaction(ctx context.Context, fn func(biz.OccurrenceWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// DueSchedules implements biz.OccurrenceRepo.
func (s *Store) DueSchedules(ctx context.Context, after *biz.DueSchedule, limit int) ([]biz.DueSchedule, error) {
	query := s.db.WithContext(ctx).Model(&recurringWorkItem{}).Select("id, workspace_id, next_occurrence_at AS at").Where("next_occurrence_at <= clock_timestamp()")
	if after != nil {
		query = query.Where("(next_occurrence_at, id) > (?::timestamptz, ?::uuid)", after.At, after.ID)
	}
	var due []biz.DueSchedule
	err := query.Order("next_occurrence_at, id").Limit(limit).Scan(&due).Error
	return due, err
}

// Occurrences implements biz.OccurrenceSnapshot.
func (s *Store) Occurrences(ctx context.Context, workspaceID, scheduleID string, after *biz.OccurrencePosition, limit int) ([]biz.Occurrence, error) {
	query := s.db.WithContext(ctx).Where("workspace_id = ? AND schedule_id = ?", workspaceID, scheduleID)
	if after != nil {
		query = query.Where("(scheduled_at, id) < (?::timestamptz, ?::uuid)", after.At, after.ID)
	}
	var rows []occurrence
	if err := query.Order("scheduled_at DESC, id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	found := make([]biz.Occurrence, len(rows))
	for n, row := range rows {
		found[n] = row.entity()
	}
	return found, nil
}

// ScheduleSource implements biz.WorkItemSnapshot.
func (s *Store) ScheduleSource(ctx context.Context, workspaceID, id string) (*biz.SourceSchedule, error) {
	var row struct {
		Source   workItemSchedule `gorm:"embedded"`
		ParentID *string
		// ProjectID is that of the present list of the schedule.
		ProjectID *string
	}
	err := s.db.WithContext(ctx).Table("work_item_schedules AS source").Select("source.*, list.parent_id, list.project_id").
		Joins("LEFT JOIN recurring_work_items AS schedule ON schedule.id = source.schedule_id").
		Joins("LEFT JOIN project_nodes AS list ON list.id = schedule.list_id").
		Where("source.workspace_id = ? AND source.item_id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	zone, err := time.LoadLocation(row.Source.TimeZone)
	if err != nil {
		return nil, err
	}
	list := biz.Node{Kind: biz.ListNode, ProjectID: valueOf(row.ProjectID), ParentID: valueOf(row.ParentID)}
	return &biz.SourceSchedule{ID: valueOf(row.Source.ScheduleID), ScopeID: list.ScopeID(), Name: row.Source.ScheduleName, At: row.Source.ScheduledAt.In(zone)}, nil
}

func (w workspaceWriter) ScheduleSource(ctx context.Context, workspaceID, id string) (*biz.SourceSchedule, error) {
	return (&Store{db: w.tx}).ScheduleSource(ctx, workspaceID, id)
}

func (w workspaceWriter) Occurrence(ctx context.Context, workspaceID, scheduleID, id string) (biz.Occurrence, error) {
	var row occurrence
	err := w.tx.WithContext(ctx).Where("workspace_id = ? AND schedule_id = ? AND id = ?", workspaceID, scheduleID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = biz.NotFound
	}
	if err != nil {
		return biz.Occurrence{}, err
	}
	return row.entity(), nil
}

func (w workspaceWriter) HasOccurrence(ctx context.Context, i biz.RecurringWorkItem, at time.Time) (bool, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&occurrence{}).Where("schedule_id = ? AND scheduled_at = ?", i.ID, at).Count(&count).Error
	return count > 0, err
}

func (w workspaceWriter) SaveOccurrence(ctx context.Context, o biz.Occurrence) error {
	return w.tx.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"item_id", "failure", "refused_fields", "attempted_at"})}).Create(new(newOccurrence(o))).Error
}

func (w workspaceWriter) InsertScheduleSource(ctx context.Context, i biz.RecurringWorkItem, o biz.Occurrence) error {
	return w.tx.WithContext(ctx).Create(&workItemSchedule{ItemID: o.ItemID, WorkspaceID: o.WorkspaceID, ScheduleID: &i.ID, ScheduleName: i.Name,
		ScheduledAt: o.At, TimeZone: o.TimeZone}).Error
}

func (w workspaceWriter) PlanNextOccurrence(ctx context.Context, i biz.RecurringWorkItem) error {
	return w.tx.WithContext(ctx).Model(&recurringWorkItem{}).Where("workspace_id = ? AND id = ?", i.WorkspaceID, i.ID).UpdateColumn("next_occurrence_at", i.NextAt).Error
}
