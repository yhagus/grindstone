package data

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// factColumns are what a report about a cycle knows of a work item, in a row of
// cycle_snapshot_items and in presentFacts alike.
const factColumns = `cycle_id, item_id, item_key, title, status_name, status_color, category_name, effect, estimate_label, estimate_amount, assignees,
	was_at_start, was_at_end`

// presentFacts selects factColumns with workspace_id and archived_at of the work items that
// the open cycle has or had since its start, as they are now, without those in the Trash. An
// estimate counts in the scale of the project of the cycle.
func presentFacts(db *gorm.DB, cycleID string) *gorm.DB {
	return db.Raw(`SELECT member.cycle_id, work_items.id AS item_id, project_identifiers.identifier || '-' || work_item_keys.number AS item_key, work_items.title,
			workflow_statuses.name AS status_name, workflow_statuses.color AS status_color, category.name AS category_name,
			CASE WHEN category.is_started THEN 'in_progress' WHEN category.is_completed THEN 'completed' WHEN category.is_cancelled THEN 'cancelled' ELSE 'not_started' END AS effect,
			estimation_values.label AS estimate_label, estimation_values.amount AS estimate_amount,
			(SELECT COALESCE(jsonb_agg(jsonb_build_object('id', users.id, 'name', users.name) ORDER BY users.name, users.id), '[]')
				FROM work_item_assignees JOIN users ON users.id = work_item_assignees.user_id WHERE work_item_assignees.item_id = work_items.id) AS assignees,
			member.was_at_start, member.was_at_end, work_items.workspace_id, work_items.archived_at
		FROM (
			SELECT cycles.id AS cycle_id, cycles.project_id, item_id, bool_or(removed_at IS NULL) AS was_at_end,
				COALESCE(bool_or(added_at <= cycles.started_at), false) AS was_at_start
			FROM cycle_memberships JOIN cycles ON cycles.id = cycle_id
			WHERE cycles.id = ? AND (removed_at IS NULL OR removed_at > cycles.started_at)
			GROUP BY cycles.id, item_id
		) AS member
		JOIN projects ON projects.id = member.project_id
		JOIN work_items ON work_items.id = member.item_id AND work_items.deletion_id IS NULL
		JOIN work_item_keys ON work_item_keys.item_id = work_items.id AND work_item_keys.is_current
		JOIN project_identifiers ON project_identifiers.project_id = work_items.project_id AND project_identifiers.is_current
		JOIN workflow_statuses ON workflow_statuses.id = work_items.status_id
		JOIN status_categories AS category ON category.id = workflow_statuses.category_id
		LEFT JOIN work_item_estimates ON work_item_estimates.item_id = work_items.id AND work_item_estimates.scale_id = projects.estimation_scale_id
		LEFT JOIN estimation_values ON estimation_values.id = work_item_estimates.value_id`, cycleID)
}

// recordedFacts selects factColumns with is_transferred from the snapshots of closed cycles.
func recordedFacts(db *gorm.DB) *gorm.DB {
	return db.Table("cycle_snapshot_items").Select(factColumns + ", is_transferred")
}

// factAccess tells what decides who may view the facts about a work item, wherever it is now.
// A field is true, and NULL for an actor who may not view it.
var factAccess = RecordAccess{
	Table: "(" + placedWorkItems + ")", View: workItemAccess.View, Creator: workItemAccess.Creator, Assignees: workItemAccess.Assignees,
	ViewField: biz.ViewWorkItemField, Fields: map[string]string{biz.CyclesField: "true", biz.EstimateField: "true", biz.AssigneesField: "true"},
	InTrash: true,
}

// visibleFacts selects those of facts, as "fact", of whose work items the actor may view the
// cycles. The columns estimate and assignees of "visible" say whether they may view these.
func visibleFacts(db *gorm.DB, actor biz.Actor, workspaceID string, facts *gorm.DB) *gorm.DB {
	return db.Table("(?) AS fact", facts).
		Joins("JOIN (?) AS visible ON visible.id = fact.item_id AND visible.cycles", VisibleRecords(db, actor, workspaceID, factAccess))
}

// cycleFacts is visibleFacts for the cycle: the recorded ones when it is closed, and
// otherwise the present ones without the archived work items.
func cycleFacts(db *gorm.DB, actor biz.Actor, c biz.Cycle) *gorm.DB {
	if c.State == biz.CycleEnded {
		return visibleFacts(db, actor, c.WorkspaceID, recordedFacts(db).Where("cycle_id = ?", c.ID))
	}
	return visibleFacts(db, actor, c.WorkspaceID, presentFacts(db, c.ID)).Where("fact.archived_at IS NULL")
}

// tallyFacts are the columns of a biz.ItemTally about visibleFacts. They count as tallyItems
// does.
const tallyFacts = `count(*) FILTER (WHERE fact.effect = 'not_started') AS not_started,
	count(*) FILTER (WHERE fact.effect = 'in_progress') AS in_progress,
	count(*) FILTER (WHERE fact.effect = 'completed') AS completed,
	count(*) FILTER (WHERE fact.effect = 'cancelled') AS cancelled,
	count(visible.estimate) AS estimable,
	count(*) FILTER (WHERE visible.estimate AND fact.estimate_label IS NULL AND fact.effect <> 'cancelled') AS unestimated,
	trim_scale(COALESCE(sum(fact.estimate_amount) FILTER (WHERE visible.estimate AND fact.effect <> 'cancelled'), 0))::text AS estimate_total,
	trim_scale(COALESCE(sum(fact.estimate_amount) FILTER (WHERE visible.estimate AND fact.effect = 'completed'), 0))::text AS estimate_completed`

// TallySnapshots implements biz.CycleReader.
func (s *Store) TallySnapshots(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (map[string]biz.ItemTally, error) {
	db := s.db.WithContext(ctx)
	var rows []struct {
		CycleID string
		Tally   biz.ItemTally `gorm:"embedded"`
	}
	facts := recordedFacts(db).Where("was_at_end AND cycle_id IN (SELECT id FROM cycles WHERE workspace_id = ? AND project_id = ?)", workspaceID, projectID)
	if err := visibleFacts(db, actor, workspaceID, facts).Select("fact.cycle_id, " + tallyFacts).Group("fact.cycle_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	tallies := make(map[string]biz.ItemTally, len(rows))
	for _, row := range rows {
		tallies[row.CycleID] = row.Tally
	}
	return tallies, nil
}

func (w workspaceWriter) TallySnapshots(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (map[string]biz.ItemTally, error) {
	return (&Store{db: w.tx}).TallySnapshots(ctx, actor, workspaceID, projectID)
}

// CycleWorkload implements biz.CycleReader.
func (s *Store) CycleWorkload(ctx context.Context, actor biz.Actor, c biz.Cycle) ([]biz.WorkloadTally, error) {
	var rows []struct {
		PersonID, PersonName *string
		Tally                biz.ItemTally `gorm:"embedded"`
	}
	err := cycleFacts(s.db.WithContext(ctx), actor, c).
		Joins("LEFT JOIN LATERAL jsonb_to_recordset(fact.assignees) AS person (id text, name text) ON true").
		Where("fact.was_at_end AND visible.assignees").Select("person.id AS person_id, person.name AS person_name, " + tallyFacts).
		Group("person.id, person.name").Order("person.name, person.id").Scan(&rows).Error
	tallies := make([]biz.WorkloadTally, len(rows))
	for n, row := range rows {
		tallies[n] = biz.WorkloadTally{Person: biz.NamedReference{ID: valueOf(row.PersonID), Name: valueOf(row.PersonName)}, Tally: row.Tally}
	}
	return tallies, err
}

// CycleScope implements biz.CycleReader.
func (s *Store) CycleScope(ctx context.Context, actor biz.Actor, c biz.Cycle, limit int) (biz.CycleScope, error) {
	const initial, added, removed = "fact.was_at_start", "NOT fact.was_at_start", "NOT fact.was_at_end"
	db := s.db.WithContext(ctx)
	count := func(part string) string { return "count(*) FILTER (WHERE " + part + ")" }
	sum := func(part string) string {
		return "trim_scale(COALESCE(sum(fact.estimate_amount) FILTER (WHERE visible.estimate AND " + part + "), 0))::text"
	}
	var row struct {
		Initial, Added, Removed, Estimable              int
		InitialEstimate, AddedEstimate, RemovedEstimate string
	}
	err := cycleFacts(db, actor, c).Select("count(visible.estimate) AS estimable, " +
		count(initial) + " AS initial, " + count(added) + " AS added, " + count(removed) + " AS removed, " +
		sum(initial) + " AS initial_estimate, " + sum(added) + " AS added_estimate, " + sum(removed) + " AS removed_estimate").Scan(&row).Error
	if err != nil {
		return biz.CycleScope{}, err
	}
	scope := biz.CycleScope{Initial: biz.ScopeShare{Count: row.Initial}, Added: biz.ScopeShare{Count: row.Added}, Removed: biz.ScopeShare{Count: row.Removed}}
	if row.Estimable > 0 {
		scope.Initial.Estimate, scope.Added.Estimate, scope.Removed.Estimate = row.InitialEstimate, row.AddedEstimate, row.RemovedEstimate
	}
	for part, items := range map[string]*[]biz.ScopeItem{added: &scope.Added.Items, removed: &scope.Removed.Items} {
		// IDs are UUIDv7, so they sort in the order of creation.
		err := cycleFacts(db, actor, c).Joins("JOIN work_items ON work_items.id = fact.item_id").Where(part).
			Select("fact.item_id AS id, fact.item_key AS key, fact.title, work_items.deletion_id IS NOT NULL AS trashed").Order("fact.item_id").Limit(limit).Scan(items).Error
		if err != nil {
			return biz.CycleScope{}, err
		}
	}
	return scope, nil
}

// CycleResults implements biz.CycleReader.
func (s *Store) CycleResults(ctx context.Context, actor biz.Actor, c biz.Cycle, offset, limit int) ([]biz.CycleResult, int, error) {
	results := cycleFacts(s.db.WithContext(ctx), actor, c).Where("fact.was_at_end").Session(&gorm.Session{})
	var count int64
	if err := results.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var rows []struct {
		ItemID, ItemKey, Title, StatusName, StatusColor, CategoryName string
		Effect                                                        biz.CategoryEffect
		EstimateLabel                                                 *string
		ShowsEstimate, ShowsAssignees                                 bool
		// Assignees is a list of referenceDocument as JSON.
		Assignees                          string
		WasAtStart, IsTransferred, Trashed bool
	}
	err := results.Joins("JOIN work_items ON work_items.id = fact.item_id").
		Select(`fact.item_id, fact.item_key, fact.title, fact.status_name, fact.status_color, fact.category_name, fact.effect, fact.estimate_label, fact.assignees,
			fact.was_at_start, fact.is_transferred, visible.estimate IS NOT NULL AS shows_estimate, visible.assignees IS NOT NULL AS shows_assignees,
			work_items.deletion_id IS NOT NULL AS trashed`).
		Order("fact.item_id DESC").Limit(limit).Offset(offset).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	page := make([]biz.CycleResult, len(rows))
	for n, row := range rows {
		page[n] = biz.CycleResult{ItemReference: biz.ItemReference{ID: row.ItemID, Key: row.ItemKey, Title: row.Title},
			Status: biz.WorkflowStatus{Name: row.StatusName, Color: row.StatusColor, Effect: row.Effect}, CategoryName: row.CategoryName, ShowsAssignees: row.ShowsAssignees,
			Added: !row.WasAtStart, Transferred: row.IsTransferred && c.Snapshot.TransferredTo.ID != "", Trashed: row.Trashed}
		if row.ShowsEstimate && c.Snapshot.Measure != nil {
			page[n].Estimate = new(valueOf(row.EstimateLabel))
		}
		if !row.ShowsAssignees {
			continue
		}
		var people []referenceDocument
		if err := json.Unmarshal([]byte(row.Assignees), &people); err != nil {
			return nil, 0, err
		}
		for _, p := range people {
			page[n].Assignees = append(page[n].Assignees, biz.NamedReference(p))
		}
	}
	return page, int(count), nil
}

func (w workspaceWriter) CloseCycle(ctx context.Context, c biz.Cycle, m *biz.EstimateMeasure, at time.Time) error {
	tx := w.tx.WithContext(ctx)
	var scaleName, unit *string
	hasAmounts := false
	if m != nil {
		scaleName, unit, hasAmounts = &m.ScaleName, nullable(string(m.Unit)), m.HasAmounts
	}
	err := tx.Exec("INSERT INTO cycle_snapshots (workspace_id, cycle_id, closed_at, scale_name, estimate_unit, has_amounts) VALUES (?, ?, ?, ?, ?, ?)", c.WorkspaceID, c.ID, at, scaleName, unit, hasAmounts).Error
	if err != nil {
		return err
	}
	if err := tx.Exec("INSERT INTO cycle_snapshot_items (workspace_id, "+factColumns+") SELECT workspace_id, "+factColumns+" FROM (?) AS fact", presentFacts(tx, c.ID)).Error; err != nil {
		return err
	}
	return w.changeCycle(ctx, c, map[string]any{"state": biz.CycleEnded})
}

// unfinishedResults holds for the rows of cycle_snapshot_items about work that was left.
const unfinishedResults = "was_at_end AND effect IN ('not_started', 'in_progress')"

func (w workspaceWriter) UnfinishedResults(ctx context.Context, c biz.Cycle) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Table("cycle_snapshot_items").Where("workspace_id = ? AND cycle_id = ? AND "+unfinishedResults, c.WorkspaceID, c.ID).Pluck("item_id", &ids).Error
	return ids, err
}

func (w workspaceWriter) RecordTransfer(ctx context.Context, from, to biz.Cycle, ids []string) error {
	tx := w.tx.WithContext(ctx)
	if err := tx.Exec("UPDATE cycle_snapshots SET transferred_to_id = ? WHERE workspace_id = ? AND cycle_id = ?", to.ID, from.WorkspaceID, from.ID).Error; err != nil {
		return err
	}
	// The deletion of an earlier destination left the marks of that transfer.
	if err := tx.Exec("UPDATE cycle_snapshot_items SET is_transferred = item_id = ANY(?::uuid[]) WHERE workspace_id = ? AND cycle_id = ?", anyOf(ids), from.WorkspaceID, from.ID).Error; err != nil {
		return err
	}
	return w.changeCycle(ctx, from, map[string]any{})
}

func (w workspaceWriter) CountTransfer(ctx context.Context, actor biz.Actor, c biz.Cycle) (biz.CycleTransfer, error) {
	tx := w.tx.WithContext(ctx)
	var counts biz.CycleTransfer
	err := tx.Table("cycle_snapshot_items AS fact").
		Joins("LEFT JOIN (?) AS visible ON visible.id = fact.item_id AND visible.cycles", VisibleRecords(tx, actor, c.WorkspaceID, factAccess)).
		Select(`count(*) FILTER (WHERE fact.is_transferred) AS transferred, count(*) FILTER (WHERE fact.is_transferred AND visible.id IS NULL) AS hidden,
			count(*) FILTER (WHERE NOT fact.is_transferred) AS skipped`).
		Where("fact.workspace_id = ? AND fact.cycle_id = ? AND "+unfinishedResults, c.WorkspaceID, c.ID).Scan(&counts).Error
	return counts, err
}
