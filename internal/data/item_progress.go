package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// categoryEffect is SQL for the biz.CategoryEffect of "category", a row of status_categories.
const categoryEffect = `CASE WHEN category.is_started THEN 'in_progress' WHEN category.is_completed THEN 'completed'
	WHEN category.is_cancelled THEN 'cancelled' ELSE 'not_started' END`

// joinEstimate joins the estimate of the work item with itemID, which is SQL, in the present
// scale of "projects": a row of work_item_estimates and its one of estimation_values. Both are
// NULL without an estimate and while the project does not estimate.
func joinEstimate(itemID string) string {
	return `LEFT JOIN work_item_estimates ON work_item_estimates.item_id = ` + itemID + ` AND work_item_estimates.scale_id = projects.estimation_scale_id
		LEFT JOIN estimation_values ON estimation_values.id = work_item_estimates.value_id`
}

// tallyColumns are the columns of a biz.ItemTally, for live and for closed figures alike. They
// need "fact" with the effect, estimate_label and estimate_amount of a work item, and "visible",
// whose estimate is true, and NULL when the actor may not view it.
var tallyColumns = `count(*) FILTER (WHERE fact.effect = 'not_started') AS not_started,
	count(*) FILTER (WHERE fact.effect = 'in_progress') AS in_progress,
	count(*) FILTER (WHERE fact.effect = 'completed') AS completed,
	count(*) FILTER (WHERE fact.effect = 'cancelled') AS cancelled,
	count(visible.estimate) AS estimable,
	count(*) FILTER (WHERE visible.estimate AND fact.estimate_label IS NULL AND fact.effect <> 'cancelled') AS unestimated,
	` + sumEstimates("fact.effect <> 'cancelled'") + ` AS estimate_total,
	` + sumEstimates("fact.effect = 'completed'") + ` AS estimate_completed`

// sumEstimates returns SQL for the sum of the estimates that the actor may view, over the rows
// that tallyColumns describes and for which the condition holds.
func sumEstimates(condition string) string {
	return "trim_scale(COALESCE(sum(fact.estimate_amount) FILTER (WHERE visible.estimate AND " + condition + "), 0))::text"
}

// scanTallies returns the tallies by set_id. query groups by it and selects tallyColumns too.
func scanTallies(query *gorm.DB) (map[string]biz.ItemTally, error) {
	var rows []struct {
		SetID string
		Tally biz.ItemTally `gorm:"embedded"`
	}
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}
	tallies := make(map[string]biz.ItemTally, len(rows))
	for _, row := range rows {
		tallies[row.SetID] = row.Tally
	}
	return tallies, nil
}

// estimatedItemAccess is workItemAccess with whether the actor may view the estimate: true, and
// NULL when they may not.
var estimatedItemAccess = RecordAccess{
	Table: workItemAccess.Table, View: workItemAccess.View, Creator: workItemAccess.Creator, Assignees: workItemAccess.Assignees,
	ViewField: biz.ViewWorkItemField, Fields: map[string]string{biz.EstimateField: "true"},
}

// tallyItems adds up sets of work items for the actor, who counts only what they may view,
// without the archived ones. sets selects set_id and item_id, one row for each work item of a
// set. A set of which the actor views nothing is missing in the result. Read the answer in the
// same Store.WithAccessSnapshot as the rest.
func tallyItems(db *gorm.DB, actor biz.Actor, workspaceID string, sets *gorm.DB) (map[string]biz.ItemTally, error) {
	return scanTallies(db.Table("(?) AS listed", sets).
		Joins("JOIN (?) AS visible ON visible.id = listed.item_id", VisibleRecords(db, actor, workspaceID, estimatedItemAccess)).
		Joins("JOIN work_items ON work_items.id = visible.id AND work_items.archived_at IS NULL").
		Joins("JOIN workflow_statuses ON workflow_statuses.id = work_items.status_id").
		Joins("JOIN status_categories AS category ON category.id = workflow_statuses.category_id").
		Joins("JOIN projects ON projects.id = work_items.project_id").
		Joins(joinEstimate("work_items.id")).
		Joins("CROSS JOIN LATERAL (SELECT " + categoryEffect + " AS effect, estimation_values.label AS estimate_label, estimation_values.amount AS estimate_amount) AS fact").
		Select("listed.set_id, " + tallyColumns).Group("listed.set_id"))
}

// WithProgressSnapshot implements biz.ProgressRepo.
func (s *Store) WithProgressSnapshot(ctx context.Context, fn func(biz.ProgressSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// TallyProject implements biz.ProgressSnapshot.
func (s *Store) TallyProject(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (biz.ItemTally, error) {
	db := s.db.WithContext(ctx)
	items := db.Table("work_items").Select("project_id AS set_id, id AS item_id").Where("workspace_id = ? AND project_id = ?", workspaceID, projectID)
	tallies, err := tallyItems(db, actor, workspaceID, items)
	return tallies[projectID], err
}
