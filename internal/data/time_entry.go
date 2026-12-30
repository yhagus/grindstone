package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// timeEntry is a row of time_entries.
type timeEntry struct {
	ID, WorkspaceID, ItemID string
	UserID                  *string
	Description             string
	Source                  biz.TimeEntrySource
	State                   biz.TimeEntryState
	CreatedAt, UpdatedAt    time.Time
}

type timeEntryInterval struct {
	EntryID   string
	StartedAt time.Time
	EndedAt   *time.Time
}

// timedItemAccess is workItemAccess with whether the actor may view the time of others: true,
// and NULL when they may not.
var timedItemAccess = RecordAccess{
	Table: workItemAccess.Table, View: workItemAccess.View, Creator: workItemAccess.Creator, Assignees: workItemAccess.Assignees,
	ViewField: biz.ViewOthersTime, Fields: map[string]string{"views_others": "true"},
}

// visibleTimeEntries selects as "entry" the time entries of the workspace that the actor may
// view now: their own and, with biz.ViewOthersTime, those of others, on work items that they may
// view. Everything that lists or adds up time starts here, so that no number tells of hidden
// hours. Only what has the state biz.TimeRecorded counts as recorded. itemID narrows them to one
// work item unless it is empty. Read one answer in one Store.WithAccessSnapshot.
func visibleTimeEntries(db *gorm.DB, actor biz.Actor, workspaceID, itemID string) *gorm.DB {
	access := timedItemAccess
	if itemID != "" {
		access.Where, access.Args = "record.id = @item", map[string]any{"item": itemID}
	}
	return db.Table("time_entries AS entry").
		Joins("JOIN (?) AS visible ON visible.id = entry.item_id", VisibleRecords(db, actor, workspaceID, access)).
		Where("entry.workspace_id = ? AND (entry.user_id = ? OR visible.views_others)", workspaceID, actor.UserID)
}

// findTimeEntries returns the entries that query selects as "entry", with their people and
// intervals.
func findTimeEntries(db, query *gorm.DB) ([]biz.TimeEntry, error) {
	var rows []struct {
		Entry      timeEntry `gorm:"embedded"`
		PersonName *string
	}
	if err := query.Joins("LEFT JOIN users AS person ON person.id = entry.user_id").Select("entry.*, person.name AS person_name").Scan(&rows).Error; err != nil {
		return nil, err
	}
	ids, places := make([]string, len(rows)), make(map[string]int, len(rows))
	entries := make([]biz.TimeEntry, len(rows))
	for n, row := range rows {
		e := row.Entry
		ids[n], places[e.ID] = e.ID, n
		entries[n] = biz.TimeEntry{ID: e.ID, WorkspaceID: e.WorkspaceID, ItemID: e.ItemID, Person: biz.NamedReference{ID: valueOf(e.UserID), Name: valueOf(row.PersonName)},
			Description: e.Description, Source: e.Source, State: e.State, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt}
	}
	var intervals []timeEntryInterval
	if err := db.Where("entry_id = ANY(?::uuid[])", anyOf(ids)).Order("started_at").Find(&intervals).Error; err != nil {
		return nil, err
	}
	for _, i := range intervals {
		e := &entries[places[i.EntryID]]
		e.Intervals = append(e.Intervals, biz.TimeInterval{Start: i.StartedAt, End: i.EndedAt})
	}
	return entries, nil
}

// Now implements biz.WorkItemSnapshot. Read it after a lock, which can take time.
func (s *Store) Now(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := s.db.WithContext(ctx).Raw("SELECT clock_timestamp()").Scan(&now).Error
	return now, err
}

// TimeEntry implements biz.WorkItemSnapshot.
func (s *Store) TimeEntry(ctx context.Context, workspaceID, itemID, id string) (biz.TimeEntry, error) {
	db := s.db.WithContext(ctx)
	found, err := findTimeEntries(db, db.Table("time_entries AS entry").Where("entry.workspace_id = ? AND entry.item_id = ? AND entry.id = ?", workspaceID, itemID, id))
	if err == nil && len(found) == 0 {
		err = biz.NotFound
	}
	if err != nil {
		return biz.TimeEntry{}, err
	}
	return found[0], nil
}

// VisibleTimeEntries implements biz.WorkItemSnapshot.
func (s *Store) VisibleTimeEntries(ctx context.Context, actor biz.Actor, workspaceID, itemID string, after *biz.TimeEntryPosition, limit int) ([]biz.TimeEntry, error) {
	db := s.db.WithContext(ctx)
	query := visibleTimeEntries(db, actor, workspaceID, itemID)
	if after != nil {
		query = query.Where("(entry.created_at, entry.id) < (?::timestamptz, ?::uuid)", after.At, after.ID)
	}
	return findTimeEntries(db, query.Order("entry.created_at DESC, entry.id DESC").Limit(limit))
}

// RecordedTime implements biz.WorkItemSnapshot.
func (s *Store) RecordedTime(ctx context.Context, actor biz.Actor, workspaceID, itemID string) (biz.RecordedTime, error) {
	var recorded biz.RecordedTime
	err := visibleTimeEntries(s.db.WithContext(ctx), actor, workspaceID, itemID).Where("entry.state = ?", biz.TimeRecorded).
		Joins("JOIN time_entry_intervals AS worked ON worked.entry_id = entry.id").
		Select(`COALESCE(sum(extract(epoch FROM worked.ended_at - worked.started_at)), 0)::bigint AS total,
			COALESCE(sum(extract(epoch FROM worked.ended_at - worked.started_at)) FILTER (WHERE entry.user_id = ?), 0)::bigint AS own`, actor.UserID).
		Scan(&recorded).Error
	return recorded, err
}

// OpenTimers implements biz.WorkItemSnapshot.
func (s *Store) OpenTimers(ctx context.Context, workspaceID, userID string) ([]biz.TimeEntry, error) {
	db := s.db.WithContext(ctx)
	return findTimeEntries(db, db.Table("time_entries AS entry").Where("entry.workspace_id = ? AND entry.user_id = ? AND entry.state <> ?", workspaceID, userID, biz.TimeRecorded).
		Order("entry.state = 'running' DESC, entry.created_at DESC, entry.id DESC"))
}

func (w workspaceWriter) Now(ctx context.Context) (time.Time, error) {
	return (&Store{db: w.tx}).Now(ctx)
}

// TimeEntry locks the entry until the transaction ends. The end of an account or of its Staff
// identity pauses timers without the lock of the workspace, and a change that read the entry
// before would run it again.
func (w workspaceWriter) TimeEntry(ctx context.Context, workspaceID, itemID, id string) (biz.TimeEntry, error) {
	if err := w.tx.WithContext(ctx).Exec("SELECT FROM time_entries WHERE workspace_id = ? AND id = ? FOR UPDATE", workspaceID, id).Error; err != nil {
		return biz.TimeEntry{}, err
	}
	// A query of its own sees what the lock waited for.
	return (&Store{db: w.tx}).TimeEntry(ctx, workspaceID, itemID, id)
}

func (w workspaceWriter) VisibleTimeEntries(ctx context.Context, actor biz.Actor, workspaceID, itemID string, after *biz.TimeEntryPosition, limit int) ([]biz.TimeEntry, error) {
	return (&Store{db: w.tx}).VisibleTimeEntries(ctx, actor, workspaceID, itemID, after, limit)
}

func (w workspaceWriter) RecordedTime(ctx context.Context, actor biz.Actor, workspaceID, itemID string) (biz.RecordedTime, error) {
	return (&Store{db: w.tx}).RecordedTime(ctx, actor, workspaceID, itemID)
}

func (w workspaceWriter) OpenTimers(ctx context.Context, workspaceID, userID string) ([]biz.TimeEntry, error) {
	return (&Store{db: w.tx}).OpenTimers(ctx, workspaceID, userID)
}

func (w workspaceWriter) InsertTimeEntry(ctx context.Context, e biz.TimeEntry) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: e.WorkspaceID, EventGroup: "time_entry", ResourceID: e.ID, Action: "created", ItemID: e.ItemID, PersonID: e.Person.ID})
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteTime(e.ItemID, e.Person.ID)
	row := timeEntry{ID: e.ID, WorkspaceID: e.WorkspaceID, ItemID: e.ItemID, UserID: nullable(e.Person.ID), Description: e.Description,
		Source: e.Source, State: e.State, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return insertIntervals(tx, e)
}

func insertIntervals(tx *gorm.DB, e biz.TimeEntry) error {
	if len(e.Intervals) == 0 {
		return nil
	}
	rows := make([]timeEntryInterval, len(e.Intervals))
	for n, i := range e.Intervals {
		rows[n] = timeEntryInterval{EntryID: e.ID, StartedAt: i.Start, EndedAt: i.End}
	}
	return tx.Create(&rows).Error
}

func (w workspaceWriter) UpdateTimeEntry(ctx context.Context, e biz.TimeEntry) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: e.WorkspaceID, EventGroup: "time_entry", ResourceID: e.ID, Action: "updated", ItemID: e.ItemID, PersonID: e.Person.ID})
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteTime(e.ItemID, e.Person.ID)
	if err := tx.Model(&timeEntry{}).Where("workspace_id = ? AND id = ?", e.WorkspaceID, e.ID).
		UpdateColumns(map[string]any{"description": e.Description, "state": e.State, "updated_at": nextUpdate()}).Error; err != nil {
		return err
	}
	if err := tx.Where("entry_id = ?", e.ID).Delete(&timeEntryInterval{}).Error; err != nil {
		return err
	}
	return insertIntervals(tx, e)
}

func (w workspaceWriter) DeleteTimeEntry(ctx context.Context, e biz.TimeEntry) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: e.WorkspaceID, EventGroup: "time_entry", ResourceID: e.ID, Action: "deleted", ItemID: e.ItemID, PersonID: e.Person.ID})
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteTime(e.ItemID, e.Person.ID)
	return tx.Where("workspace_id = ? AND id = ?", e.WorkspaceID, e.ID).Delete(&timeEntry{}).Error
}

// onItems is a condition of pauseTimers for the work items with @ids.
const onItems = "entry.item_id = ANY(CAST(@ids AS uuid[]))"

// pauseTimers pauses the running timers for which the condition on "entry" holds, now by the
// clock of the database. args are the parameters that the condition names. Call it in every
// change after which their person could not pause them or the project tracks no time:
//   - UpdateProject, when a project does not track time or is archived
//   - SetArchived, when work items are archived
//   - TrashWorkItems and Trash, when work items or the places around them go to the Trash
//   - MoveWorkItems, into a project that does not track time
//   - RemoveMember, when their person leaves the workspace or is removed
//   - setIdentity, when the Staff identity of their person is disabled, in all workspaces
//   - DeleteUser, in all workspaces
//
// The callers for a person have locked the user, and the others the workspace.
func pauseTimers(tx *gorm.DB, condition string, args map[string]any) error {
	var paused []struct{ ID, WorkspaceID, ItemID, UserID string }
	err := tx.Raw(`WITH paused AS (
			UPDATE time_entries AS entry SET state = 'paused', updated_at = GREATEST(clock_timestamp(), entry.updated_at + interval '1 microsecond')
			WHERE entry.state = 'running' AND `+condition+`
			RETURNING entry.id, entry.workspace_id, entry.item_id, entry.user_id
		), ended AS (
			UPDATE time_entry_intervals SET ended_at = GREATEST(date_trunc('second', clock_timestamp()), started_at)
			FROM paused WHERE entry_id = paused.id AND ended_at IS NULL
		)
		SELECT id, workspace_id, item_id, user_id FROM paused WHERE user_id IS NOT NULL`, args).Scan(&paused).Error
	for _, p := range paused {
		recordOf(tx).noteTime(p.ItemID, p.UserID)
		noteWebhook(tx, biz.WebhookEvent{WorkspaceID: p.WorkspaceID, EventGroup: "time_entry", ResourceID: p.ID, Action: "updated", ItemID: p.ItemID, PersonID: p.UserID})
	}
	return err
}
