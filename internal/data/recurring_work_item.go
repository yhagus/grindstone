package data

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// recurringWorkItem is a row of recurring_work_items. Dates and times are texts, as biz has them.
type recurringWorkItem struct {
	ID, WorkspaceID, ListID, Name string
	Recurrence                    recurrenceDocument `gorm:"serializer:json"`
	TimeZone, StartDate           string
	EndDate                       *string
	TimeOfDay                     string
	ItemValues                    savedValuesDocument `gorm:"serializer:json"`
	Paused                        bool
	NextOccurrenceAt              *time.Time
	ResponsibleID                 *string
	CreatedAt, UpdatedAt          time.Time
}

// recurrenceDocument is a biz.Recurrence as the database stores it. What the pattern does not
// use is not there.
type recurrenceDocument struct {
	Pattern      biz.RecurrencePattern `json:"pattern"`
	Weekdays     []string              `json:"weekdays,omitempty"`
	Day          int                   `json:"day,omitempty"`
	QuarterMonth int                   `json:"quarterMonth,omitempty"`
	Interval     int                   `json:"interval,omitempty"`
	Unit         biz.DateUnit          `json:"unit,omitempty"`
}

// findRecurringWorkItems returns the schedules for which the condition on "schedule" holds, by
// name.
func findRecurringWorkItems(db *gorm.DB, condition string, args ...any) ([]biz.RecurringWorkItem, error) {
	var rows []struct {
		Schedule            recurringWorkItem `gorm:"embedded"`
		ListName, ProjectID string
		ParentID            *string
		ListIsTrashed       bool
		ResponsibleName     *string
		FailedOccurrences   int
	}
	err := db.Table("recurring_work_items AS schedule").Where(condition, args...).
		Joins("JOIN project_nodes AS list ON list.id = schedule.list_id").
		Joins("LEFT JOIN users AS responsible ON responsible.id = schedule.responsible_id").
		Select(`schedule.*, to_char(schedule.start_date, 'YYYY-MM-DD') AS start_date, to_char(schedule.end_date, 'YYYY-MM-DD') AS end_date,
			to_char(schedule.time_of_day, 'HH24:MI') AS time_of_day, responsible.name AS responsible_name,
			(SELECT count(*) FROM recurring_work_item_occurrences WHERE schedule_id = schedule.id AND failure IS NOT NULL) AS failed_occurrences,
			list.name AS list_name, list.project_id, list.parent_id, list.deletion_id IS NOT NULL AS list_is_trashed`).
		Order("schedule.name, schedule.id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	found := make([]biz.RecurringWorkItem, len(rows))
	for i, row := range rows {
		s := row.Schedule
		found[i] = biz.RecurringWorkItem{ID: s.ID, WorkspaceID: s.WorkspaceID, Name: s.Name,
			List:          biz.Node{ID: s.ListID, WorkspaceID: s.WorkspaceID, ProjectID: row.ProjectID, Kind: biz.ListNode, ParentID: valueOf(row.ParentID), Name: row.ListName},
			ListIsTrashed: row.ListIsTrashed,
			RecurrenceSchedule: biz.RecurrenceSchedule{Recurrence: biz.Recurrence(s.Recurrence), TimeZone: s.TimeZone, StartDate: s.StartDate, EndDate: valueOf(s.EndDate),
				TimeOfDay: s.TimeOfDay},
			Values: s.ItemValues.entity(), Paused: s.Paused, NextAt: s.NextOccurrenceAt,
			Responsible: biz.NamedReference{ID: valueOf(s.ResponsibleID), Name: valueOf(row.ResponsibleName)}, FailedOccurrences: row.FailedOccurrences, CreatedAt: s.CreatedAt, UpdatedAt: s.UpdatedAt}
	}
	return found, nil
}

// WithRecurringItemSnapshot implements biz.RecurringItemRepo.
func (s *Store) WithRecurringItemSnapshot(ctx context.Context, fn func(biz.RecurringItemSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithRecurringItemTransaction runs fn in a transaction covering the schedules of a workspace.
func (s *Store) WithRecurringItemTransaction(ctx context.Context, fn func(biz.RecurringItemWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// RecurringWorkItem implements biz.RecurringItemSnapshot.
func (s *Store) RecurringWorkItem(ctx context.Context, workspaceID, id string) (biz.RecurringWorkItem, error) {
	found, err := findRecurringWorkItems(s.db.WithContext(ctx), "schedule.workspace_id = ? AND schedule.id = ?", workspaceID, id)
	if err == nil && len(found) == 0 {
		err = biz.NotFound
	}
	if err != nil {
		return biz.RecurringWorkItem{}, err
	}
	return found[0], nil
}

// RecurringWorkItems implements biz.RecurringItemSnapshot.
func (s *Store) RecurringWorkItems(ctx context.Context, workspaceID, listID string) ([]biz.RecurringWorkItem, error) {
	if listID == "" {
		return findRecurringWorkItems(s.db.WithContext(ctx), "schedule.workspace_id = ?", workspaceID)
	}
	return findRecurringWorkItems(s.db.WithContext(ctx), "schedule.workspace_id = ? AND schedule.list_id = ?", workspaceID, listID)
}

func (w workspaceWriter) RecurringWorkItem(ctx context.Context, workspaceID, id string) (biz.RecurringWorkItem, error) {
	return (&Store{db: w.tx}).RecurringWorkItem(ctx, workspaceID, id)
}

func (w workspaceWriter) RecurringWorkItems(ctx context.Context, workspaceID, listID string) ([]biz.RecurringWorkItem, error) {
	return (&Store{db: w.tx}).RecurringWorkItems(ctx, workspaceID, listID)
}

func (w workspaceWriter) CountRecurringWorkItems(ctx context.Context, workspaceID, listID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&recurringWorkItem{}).Where("workspace_id = ? AND list_id = ?", workspaceID, listID).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) InsertRecurringWorkItem(ctx context.Context, i biz.RecurringWorkItem) error {
	return w.tx.WithContext(ctx).Create(&recurringWorkItem{ID: i.ID, WorkspaceID: i.WorkspaceID, ListID: i.List.ID, Name: i.Name, Recurrence: recurrenceDocument(i.Recurrence),
		TimeZone: i.TimeZone, StartDate: i.StartDate, EndDate: nullable(i.EndDate), TimeOfDay: i.TimeOfDay, ItemValues: newSavedValuesDocument(i.Values),
		Paused: i.Paused, NextOccurrenceAt: i.NextAt, ResponsibleID: nullable(i.Responsible.ID)}).Error
}

func (w workspaceWriter) UpdateRecurringWorkItem(ctx context.Context, i biz.RecurringWorkItem) error {
	values, err := storedSavedValues(i.Values)
	if err != nil {
		return err
	}
	recurrence, err := json.Marshal(recurrenceDocument(i.Recurrence))
	if err != nil {
		return err
	}
	changes := map[string]any{"list_id": i.List.ID, "name": i.Name, "recurrence": string(recurrence), "time_zone": i.TimeZone, "start_date": i.StartDate,
		"end_date": nullable(i.EndDate), "time_of_day": i.TimeOfDay, "item_values": values, "paused": i.Paused, "next_occurrence_at": i.NextAt,
		"responsible_id": nullable(i.Responsible.ID), "updated_at": nextUpdate()}
	return w.tx.WithContext(ctx).Model(&recurringWorkItem{}).Where("workspace_id = ? AND id = ?", i.WorkspaceID, i.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteRecurringWorkItem(ctx context.Context, i biz.RecurringWorkItem) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", i.WorkspaceID, i.ID).Delete(&recurringWorkItem{}).Error
}
