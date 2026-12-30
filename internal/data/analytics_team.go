package data

import (
	"context"
	"time"

	"grindstone/internal/biz"
)

// EffortItems clips the caller's recorded intervals to the requested local days.
// An item without visible time can tell us the project's settings, never
// whether the item has an estimate or somebody else recorded time on it.
func (s *Store) EffortItems(ctx context.Context, actor biz.Actor, workspaceID string, query biz.ResolvedQuery, from, before time.Time) ([]biz.EffortItem, error) {
	db := s.db.WithContext(ctx)
	visible, err := analyticsItems(db, actor, workspaceID, query)
	if err != nil {
		return nil, err
	}
	worked := recordedIntervals(db, actor, workspaceID).
		Where("worked.ended_at > ? AND worked.started_at < ?", from, before).
		Select("entry.item_id, sum("+secondsWithin("?::timestamptz", "?::timestamptz")+")::bigint AS seconds", before, from).
		Group("entry.item_id")
	var rows []struct {
		ID, Key, Title, Project string
		Tracking, ShowsEstimate bool
		Scale                   biz.EstimationKind
		Seconds                 int64
		Label, Amount           *string
	}
	err = visible.Joins("JOIN work_items ON work_items.id = item.id").
		Joins("JOIN projects ON projects.id = work_items.project_id").
		Joins("JOIN project_identifiers AS p ON p.project_id = projects.id AND p.is_current").
		Joins("JOIN (?) AS rights ON rights.id = item.id", VisibleRecords(db, actor, workspaceID, estimatedItemAccess)).
		Joins("LEFT JOIN (?) AS recorded ON recorded.item_id = item.id AND recorded.seconds > 0", worked).
		Joins("LEFT JOIN work_item_keys AS wk ON wk.item_id = recorded.item_id AND wk.is_current").
		Joins(joinEstimate("recorded.item_id")).
		Joins("LEFT JOIN estimation_scales AS scale ON scale.id = projects.estimation_scale_id").
		Select(`DISTINCT p.identifier AS project, projects.time_tracking AS tracking, rights.estimate IS TRUE AS shows_estimate,
			CASE WHEN rights.estimate THEN scale.kind END AS scale, recorded.item_id AS id, recorded.seconds,
			p.identifier || '-' || wk.number AS key, CASE WHEN recorded.item_id IS NOT NULL THEN work_items.title END AS title,
			CASE WHEN rights.estimate THEN estimation_values.label END AS label, CASE WHEN rights.estimate THEN estimation_values.amount::text END AS amount`).
		Order("project, id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]biz.EffortItem, len(rows))
	for i, row := range rows {
		items[i] = biz.EffortItem{ItemReference: biz.ItemReference{ID: row.ID, Key: row.Key, Title: row.Title}, Project: row.Project,
			Tracking: row.Tracking, ShowsEstimate: row.ShowsEstimate, Scale: row.Scale, Seconds: row.Seconds}
		if row.Label != nil {
			items[i].Estimate = biz.NewItemEstimate(*row.Label, valueOf(row.Amount), row.Scale, row.Seconds)
		}
	}
	return items, nil
}

// DecidedSteps returns closed steps ordered by position and outcome. Group the
// parallel decisions before taking the preceding step’s end. Date filtering
// follows that calculation so a prior step can end outside the chosen window.
func (s *Store) DecidedSteps(ctx context.Context, actor biz.Actor, workspaceID string, query biz.ResolvedQuery, from, before time.Time) ([]biz.DecidedStep, error) {
	db := s.db.WithContext(ctx)
	visible, err := analyticsItems(db, actor, workspaceID, query)
	if err != nil {
		return nil, err
	}
	steps := visible.Joins("JOIN approval_requests AS request ON request.item_id = item.id AND request.workspace_id = ?", workspaceID).
		Joins("JOIN approval_submissions AS submission ON submission.request_id = request.id").
		Joins("JOIN approval_decisions AS d ON d.request_id = request.id AND d.submission = submission.number").
		Select(`item.id AS item_id, d.step AS position, bool_or(d.outcome = 'rejected') AS rejected, max(d.decided_at) AS ended_at,
			lag(max(d.decided_at), 1, submission.submitted_at) OVER (PARTITION BY d.request_id, d.submission ORDER BY d.step) AS started_at`).
		Group("item.id, d.request_id, d.submission, submission.submitted_at, d.step").
		Having("bool_or(d.outcome = 'rejected') OR count(*) >= max((submission.steps -> d.step ->> 'threshold')::int)")
	var rows []biz.DecidedStep
	err = db.Table("(?) AS decided", steps).
		Joins("JOIN work_items AS i ON i.id = decided.item_id").
		Joins("JOIN work_item_keys AS wk ON wk.item_id = i.id AND wk.is_current").
		Joins("JOIN project_identifiers AS p ON p.project_id = i.project_id AND p.is_current").
		Select("i.id, p.identifier || '-' || wk.number AS key, i.title, decided.position, decided.rejected, decided.started_at, decided.ended_at").
		Where("decided.ended_at >= ? AND decided.ended_at < ?", from, before).
		Order("decided.position, decided.rejected, decided.ended_at, i.id").Scan(&rows).Error
	return rows, err
}
