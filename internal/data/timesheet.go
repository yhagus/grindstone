package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// WithTimesheetSnapshot implements biz.TimesheetRepo and biz.TimesheetExportRepo.
func (s *Store) WithTimesheetSnapshot(ctx context.Context, fn func(biz.TimesheetSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// recordedIntervals selects what visibleTimeEntries does for recorded time, with its intervals
// as "worked" and its project as "projects".
func recordedIntervals(db *gorm.DB, actor biz.Actor, workspaceID string) *gorm.DB {
	return visibleTimeEntries(db, actor, workspaceID, "").Where("entry.state = ?", biz.TimeRecorded).
		Joins("JOIN time_entry_intervals AS worked ON worked.entry_id = entry.id").
		Joins("JOIN work_items ON work_items.id = entry.item_id").
		Joins("JOIN projects ON projects.id = work_items.project_id")
}

// secondsWithin returns SQL for the seconds of "worked" between two moments, which are SQL.
func secondsWithin(start, end string) string {
	return "GREATEST(extract(epoch FROM LEAST(worked.ended_at, " + end + ") - GREATEST(worked.started_at, " + start + ")), 0)"
}

// chosenTime keeps, among the rows of recordedIntervals, the project and the person that
// chosenArgs names.
const chosenTime = `(CAST(@project AS text) = '' OR work_items.project_id = CAST(NULLIF(@project, '') AS uuid))
	AND (CAST(@person AS text) = '' OR entry.user_id = CAST(NULLIF(@person, '') AS uuid))`

func chosenArgs(p biz.TimesheetPeriod) map[string]any {
	return map[string]any{"project": p.ProjectID, "person": p.PersonID}
}

// WorkedDays implements biz.TimesheetSnapshot.
func (s *Store) WorkedDays(ctx context.Context, actor biz.Actor, workspaceID string, p biz.TimesheetPeriod, days []biz.LocalDay, limit int) ([]biz.WorkedDay, error) {
	db := s.db.WithContext(ctx)
	dates, starts, ends := make([]string, len(days)), make([]string, len(days)), make([]string, len(days))
	for i, d := range days {
		dates[i], starts[i], ends[i] = d.Date, d.Start.UTC().Format(time.RFC3339), d.End.UTC().Format(time.RFC3339)
	}
	var rows []struct {
		UserID, PersonName           *string
		ProjectID, ProjectName, Date string
		Seconds                      int64
	}
	err := recordedIntervals(db, actor, workspaceID).Where(chosenTime, chosenArgs(p)).
		Where("worked.ended_at > ? AND worked.started_at < ?", days[0].Start, days[len(days)-1].End).
		Joins(`JOIN unnest(?::text[], ?::timestamptz[], ?::timestamptz[]) AS day (date, starts, ends)
			ON worked.ended_at > day.starts AND worked.started_at < day.ends`, anyOf(dates), anyOf(starts), anyOf(ends)).
		Joins("LEFT JOIN users AS person ON person.id = entry.user_id").
		Select(`entry.user_id, person.name AS person_name, projects.id AS project_id, projects.name AS project_name, day.date,
			sum(` + secondsWithin("day.starts", "day.ends") + `)::bigint AS seconds`).
		Group("entry.user_id, person.name, projects.id, projects.name, day.date").
		Having("sum(" + secondsWithin("day.starts", "day.ends") + ") > 0").
		Order("person.name NULLS LAST, entry.user_id, projects.name, projects.id, day.date").Limit(limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	worked := make([]biz.WorkedDay, len(rows))
	for i, row := range rows {
		worked[i] = biz.WorkedDay{Person: biz.NamedReference{ID: valueOf(row.UserID), Name: valueOf(row.PersonName)},
			Project: biz.NamedReference{ID: row.ProjectID, Name: row.ProjectName}, Date: row.Date, Seconds: row.Seconds}
	}
	return worked, nil
}

// WorkedItems implements biz.TimesheetSnapshot.
func (s *Store) WorkedItems(ctx context.Context, actor biz.Actor, workspaceID string, p biz.TimesheetPeriod, days []biz.LocalDay, limit int) ([]biz.WorkedItem, error) {
	db := s.db.WithContext(ctx)
	args := chosenArgs(p)
	args["start"], args["end"], args["workspace"], args["actor"] = days[0].Start, days[len(days)-1].End, workspaceID, actor.UserID
	counted := "sum(" + secondsWithin("CAST(@start AS timestamptz)", "CAST(@end AS timestamptz)") + ") FILTER (WHERE " + chosenTime + ")"
	// The first condition only spares the work items without time in the period. What the actor
	// may view is all that the sums have.
	items := recordedIntervals(db, actor, workspaceID).
		Where(`entry.item_id IN (SELECT near.item_id FROM time_entries AS near JOIN time_entry_intervals AS part ON part.entry_id = near.id
			WHERE near.workspace_id = @workspace AND part.ended_at > @start AND part.started_at < @end)`, args).
		Select("entry.item_id, "+counted+"::bigint AS seconds, sum(extract(epoch FROM worked.ended_at - worked.started_at))::bigint AS recorded, bool_or(entry.user_id IS DISTINCT FROM CAST(@actor AS uuid)) AS others", args).
		Group("entry.item_id").Having(counted+" > 0", args)
	var rows []struct {
		ItemID, Key, Title, ProjectID, ProjectName string
		Seconds, Recorded                          int64
		Others                                     bool
		Label, Amount, Kind                        *string
	}
	err := db.Table("(?) AS time", items).
		Joins("JOIN (?) AS visible ON visible.id = time.item_id", VisibleRecords(db, actor, workspaceID, estimatedItemAccess)).
		Joins("JOIN work_items ON work_items.id = time.item_id").
		Joins("JOIN projects ON projects.id = work_items.project_id").
		Joins("JOIN work_item_keys ON work_item_keys.item_id = work_items.id AND work_item_keys.is_current").
		Joins("JOIN project_identifiers ON project_identifiers.project_id = projects.id AND project_identifiers.is_current").
		Joins(joinEstimate("work_items.id")).
		Joins("LEFT JOIN estimation_scales ON estimation_scales.id = estimation_values.scale_id").
		Select(`time.*, project_identifiers.identifier || '-' || work_item_keys.number AS key, work_items.title, projects.id AS project_id, projects.name AS project_name,
			CASE WHEN visible.estimate THEN estimation_values.label END AS label, CASE WHEN visible.estimate THEN estimation_values.amount::text END AS amount,
			CASE WHEN visible.estimate THEN estimation_scales.kind END AS kind`).
		Order("projects.name, projects.id, work_item_keys.number").Limit(limit).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	worked := make([]biz.WorkedItem, len(rows))
	for i, row := range rows {
		worked[i] = biz.WorkedItem{ItemReference: biz.ItemReference{ID: row.ItemID, Key: row.Key, Title: row.Title},
			Project: biz.NamedReference{ID: row.ProjectID, Name: row.ProjectName}, Seconds: row.Seconds, Recorded: row.Recorded, Others: row.Others}
		if row.Label != nil {
			worked[i].Estimate = biz.NewItemEstimate(*row.Label, valueOf(row.Amount), biz.EstimationKind(valueOf(row.Kind)), row.Recorded)
		}
	}
	return worked, nil
}
