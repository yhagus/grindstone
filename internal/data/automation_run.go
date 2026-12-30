package data

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type automationRun struct {
	IncomingID, IncomingEventID               *string
	ID, WorkspaceID, ItemID, RuleID, RuleName string
	PlaceKind, PlaceID                        *string
	RuleRevision                              time.Time
	IdentityID                                string
	Definition                                biz.RuleDefinition `gorm:"serializer:json"`
	ActivityID                                string
	HappenedAt                                time.Time
	InitiatorID                               *string
	OriginID                                  string
	// Chain is an array as anyOf writes it.
	Chain        string
	State        biz.RunState
	Reason       biz.RunReason
	ItemRevision *time.Time
	CreatedAt    time.Time
	FinishedAt   *time.Time
}

// automationRunAction is the result of one action. Its position is its place in the definition.
type automationRunAction struct {
	RunID      string
	Position   int
	State      biz.RunState
	Reason     string
	FinishedAt time.Time
	Attempt    int
}

// entity returns the run without its results.
func (row automationRun) entity() biz.AutomationRun {
	run := biz.AutomationRun{ID: row.ID, WorkspaceID: row.WorkspaceID, ItemID: row.ItemID, RuleID: row.RuleID, RuleName: row.RuleName,
		Place: biz.RulePlace{Kind: biz.PlaceKind(valueOf(row.PlaceKind)), ID: valueOf(row.PlaceID)}, RuleRevision: row.RuleRevision, IdentityID: row.IdentityID,
		Definition: row.Definition, IncomingID: valueOf(row.IncomingID), IncomingEventID: valueOf(row.IncomingEventID), ActivityID: row.ActivityID, HappenedAt: row.HappenedAt, InitiatorID: valueOf(row.InitiatorID), OriginID: row.OriginID,
		State: row.State, Reason: row.Reason, ItemRevision: row.ItemRevision, FinishedAt: row.FinishedAt}
	if ids := strings.Trim(row.Chain, "{}"); ids != "" {
		run.Chain = strings.Split(ids, ",")
	}
	return run
}

// automationSource are the sourceColumns, all nil for what no rule did.
type automationSource struct {
	RuleID, RuleName, IdentityID, SourceScopeID, InitiatorID, InitiatorName *string
}

func (row automationSource) of(runID *string) biz.AutomationSource {
	return biz.AutomationSource{RunID: valueOf(runID), RuleID: valueOf(row.RuleID), RuleName: valueOf(row.RuleName), IdentityID: valueOf(row.IdentityID), ScopeID: valueOf(row.SourceScopeID),
		Initiator: biz.NamedReference{ID: valueOf(row.InitiatorID), Name: valueOf(row.InitiatorName)}}
}

// sourceColumns are those of an automationSource, for a statement with sourceJoins.
const sourceColumns = "source_run.rule_id, source_run.rule_name, source_run.identity_id, source_run.initiator_id, initiator.name AS initiator_name, " +
	"CASE source_run.place_kind WHEN 'workspace' THEN source_run.place_id WHEN 'project' THEN source_project.id WHEN 'folder' THEN source_node.id ELSE COALESCE(source_node.parent_id, source_node.project_id) END AS source_scope_id"

// sourceJoins returns the joins for sourceColumns. table has the automation_run_id.
func sourceJoins(table string) string {
	return "LEFT JOIN automation_runs AS source_run ON source_run.id = " + table + ".automation_run_id LEFT JOIN users AS initiator ON initiator.id = source_run.initiator_id " +
		"LEFT JOIN projects AS source_project ON source_project.id = source_run.place_id AND source_project.deletion_id IS NULL " +
		"LEFT JOIN project_nodes AS source_node ON source_node.id = source_run.place_id AND source_node.deletion_id IS NULL"
}

// WithRunTransaction implements biz.RunRepo.
func (s *Store) WithRunTransaction(ctx context.Context, fn func(biz.RunWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// BeginAttempt implements biz.RunRepo.
func (s *Store) BeginAttempt(ctx context.Context, runID string) (int, error) {
	var number int
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked []string
		if err := tx.Raw("SELECT id FROM automation_runs WHERE id = ? FOR UPDATE", runID).Scan(&locked).Error; err != nil {
			return err
		}
		if len(locked) == 0 {
			return biz.NotFound
		}
		// A statement of its own sees the attempts that the lock waited for.
		return tx.Raw(`INSERT INTO automation_run_attempts(run_id, number, started_at)
			SELECT ?, count(*) + 1, clock_timestamp() FROM automation_run_attempts WHERE run_id = ?
			RETURNING number`, runID, runID).Scan(&number).Error
	})
	return number, err
}

// EndAttempt implements biz.RunRepo.
func (s *Store) EndAttempt(ctx context.Context, runID string, number int, code string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Table("automation_run_attempts").Where("run_id = ? AND number = ?", runID, number).
			UpdateColumns(map[string]any{"finished_at": gorm.Expr("clock_timestamp()"), "error": code}).Error
		if err != nil {
			return err
		}
		var row automationRun
		err = tx.Select("workspace_id", "item_id").Where("id = ?", runID).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return biz.NotFound
		}
		if err != nil {
			return err
		}
		noteRun(tx, row.entity())
		return nil
	})
}

func (w workspaceWriter) AutomationRun(ctx context.Context, workspaceID, id string) (biz.AutomationRun, error) {
	tx := w.tx.WithContext(ctx)
	var row automationRun
	err := tx.Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.AutomationRun{}, biz.NotFound
	}
	if err != nil {
		return biz.AutomationRun{}, err
	}
	run := row.entity()
	run.Results, err = runResults(tx, id)
	return run, err
}

// runResults returns the results of the first actions of the run, in their order.
func runResults(db *gorm.DB, runID string) ([]biz.ActionResult, error) {
	var actions []automationRunAction
	if err := db.Where("run_id = ?", runID).Order("position").Find(&actions).Error; err != nil {
		return nil, err
	}
	results := make([]biz.ActionResult, len(actions))
	for i, a := range actions {
		results[i] = biz.ActionResult{State: a.State, Failure: a.Reason, FinishedAt: a.FinishedAt, Attempt: a.Attempt}
	}
	return results, nil
}

func (w workspaceWriter) CountRuns(ctx context.Context, originID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&automationRun{}).Where("origin_id = ? AND reason NOT IN ?", originID, []biz.RunReason{biz.LoopStopped, biz.ChainStopped, biz.RuleSwitchedOff, biz.BranchExcluded}).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) InsertRuns(ctx context.Context, runs []biz.AutomationRun) error {
	rows, now := make([]automationRun, len(runs)), time.Now().UTC()
	for i, r := range runs {
		rows[i] = automationRun{ID: r.ID, WorkspaceID: r.WorkspaceID, ItemID: r.ItemID, RuleID: r.RuleID, RuleName: r.RuleName, PlaceKind: nullable(string(r.Place.Kind)), PlaceID: nullable(r.Place.ID), RuleRevision: r.RuleRevision, IdentityID: r.IdentityID,
			Definition: r.Definition, IncomingID: nullable(r.IncomingID), IncomingEventID: nullable(r.IncomingEventID), ActivityID: r.ActivityID, HappenedAt: r.HappenedAt, InitiatorID: nullable(r.InitiatorID), OriginID: r.OriginID, Chain: anyOf(r.Chain),
			State: r.State, Reason: r.Reason, CreatedAt: now}
		if r.State != biz.RunPending {
			rows[i].FinishedAt = &now
			noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: r.WorkspaceID, EventGroup: "automation", ResourceID: r.ID, Action: string(r.State), ItemID: r.ItemID})
		}
		noteRun(w.tx, r)
	}
	return w.tx.WithContext(ctx).CreateInBatches(&rows, 1000).Error
}

func (w workspaceWriter) SaveActionResult(ctx context.Context, r biz.AutomationRun, result biz.ActionResult) error {
	tx := w.tx.WithContext(ctx)
	row := automationRunAction{RunID: r.ID, Position: len(r.Results), State: result.State, Reason: result.Failure, FinishedAt: result.FinishedAt, Attempt: result.Attempt}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	noteRun(tx, r)
	return tx.Model(&automationRun{}).Where("id = ?", r.ID).UpdateColumn("item_revision", r.ItemRevision).Error
}

func (w workspaceWriter) FinishRun(ctx context.Context, r biz.AutomationRun) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: r.WorkspaceID, EventGroup: "automation", ResourceID: r.ID, Action: string(r.State), ItemID: r.ItemID})
	noteRun(w.tx, r)
	return w.tx.WithContext(ctx).Model(&automationRun{}).Where("id = ?", r.ID).
		UpdateColumns(map[string]any{"state": r.State, "reason": r.Reason, "finished_at": time.Now().UTC()}).Error
}

// maxRunBatch bounds how many runs AutomationRuns judges at once.
const maxRunBatch = 1000

// listedRun is what decides about access to a run and about its place in a list.
type listedRun struct {
	ID, ItemID string
	CreatedAt  time.Time
	// Field is that of the trigger, or nil.
	Field *string
}

// AutomationRuns implements biz.AutomationSnapshot. It judges the newest runs first and only as many as
// it takes to fill the page, because a rule can have run about any number of work items.
func (s *Store) AutomationRuns(ctx context.Context, actor biz.Actor, workspaceID string, q biz.RunQuery) ([]biz.RecordedRun, error) {
	db := s.db.WithContext(ctx)
	column, id := "id", q.RunID
	switch {
	case q.RuleID != "":
		column, id = "rule_id", q.RuleID
	case q.ItemID != "":
		column, id = "item_id", q.ItemID
	}
	listed := func() *gorm.DB {
		query := db.Table("automation_runs AS run").Select("run.id, run.item_id, run.created_at, run.definition->'trigger'->>'field' AS field").Where("run.workspace_id = ?", workspaceID)
		if q.RunIDs != nil {
			return query.Where("run.id = ANY(?::uuid[])", anyOf(q.RunIDs))
		}
		return query.Where("run."+column+" = ?", id)
	}
	var after []listedRun
	if q.After != "" {
		if err := listed().Where("run.id = ?", q.After).Scan(&after).Error; err != nil {
			return nil, err
		}
		if len(after) == 0 {
			return nil, biz.UnknownCursor
		}
	}
	var ids []string
	for size, more := q.Limit, true; more && len(ids) < q.Limit; size = min(2*size, maxRunBatch) {
		query := listed()
		if len(after) > 0 {
			query = query.Where("(run.created_at, run.id) < (?, ?::uuid)", after[0].CreatedAt, after[0].ID)
		}
		var batch []listedRun
		if err := query.Order("run.created_at DESC, run.id DESC").Limit(size).Scan(&batch).Error; err != nil {
			return nil, err
		}
		if more = len(batch) == size; more {
			after = batch[size-1:]
		}
		visible, err := visibleRuns(db, actor, workspaceID, batch)
		if err != nil {
			return nil, err
		}
		for _, run := range batch {
			if visible[run.ID] && len(ids) < q.Limit {
				ids = append(ids, run.ID)
			}
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []struct {
		Run           automationRun `gorm:"embedded"`
		InitiatorName *string
		RuleDeleted   bool
	}
	err := db.Table("automation_runs AS run").Where("run.id = ANY(?::uuid[])", anyOf(ids)).Select("run.*, initiator.name AS initiator_name, NOT EXISTS (SELECT FROM automation_rules WHERE id = run.rule_id) AS rule_deleted").
		Joins("LEFT JOIN users AS initiator ON initiator.id = run.initiator_id").Order("run.created_at DESC, run.id DESC").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	runs := make([]biz.RecordedRun, len(rows))
	for i, row := range rows {
		run := row.Run.entity()
		runs[i] = biz.RecordedRun{AutomationRun: run, Initiator: biz.NamedReference{ID: run.InitiatorID, Name: valueOf(row.InitiatorName)}, RuleDeleted: row.RuleDeleted}
	}
	return runs, nil
}

// visibleRuns returns the IDs of those of runs that the actor may see, as biz.runHistoryReader says.
func visibleRuns(db *gorm.DB, actor biz.Actor, workspaceID string, runs []listedRun) (map[string]bool, error) {
	if len(runs) == 0 {
		return nil, nil
	}
	ids, itemIDs := make([]string, len(runs)), make([]string, len(runs))
	var fields []string
	for i, run := range runs {
		ids[i], itemIDs[i] = run.ID, run.ItemID
		if run.Field != nil && !biz.ShownItemField(*run.Field) && !slices.Contains(fields, *run.Field) {
			fields = append(fields, *run.Field)
		}
	}
	access := workItemAccess
	access.Where, access.Args = "record.id = ANY(CAST(@items AS uuid[]))", map[string]any{"items": anyOf(itemIDs)}
	access.ViewField = biz.ViewWorkItemField
	access.Fields, access.Targets = map[string]string{}, map[string]string{}
	query := db.Table("automation_runs AS run").Where("run.id = ANY(?::uuid[])", anyOf(ids))
	for i, key := range fields {
		// It is NULL on a work item where the actor may not view the field.
		name := fmt.Sprintf("views_%d", i)
		access.Fields[name], access.Targets[name] = "true", key
		query = query.Where("(run.definition->'trigger'->>'field' IS DISTINCT FROM ? OR item."+name+")", key)
	}
	var found []string
	err := query.Joins("JOIN (?) AS item ON item.id = run.item_id", VisibleRecords(db, actor, workspaceID, access)).Pluck("run.id", &found).Error
	visible := make(map[string]bool, len(found))
	for _, id := range found {
		visible[id] = true
	}
	return visible, err
}

// RunProgress implements biz.AutomationSnapshot.
func (s *Store) RunProgress(ctx context.Context, runID string) ([]biz.ActionResult, []biz.RunAttempt, error) {
	db := s.db.WithContext(ctx)
	results, err := runResults(db, runID)
	if err != nil {
		return nil, nil, err
	}
	var attempts []biz.RunAttempt
	err = db.Table("automation_run_attempts").Select("number, started_at, finished_at, error AS code").Where("run_id = ?", runID).Order("number").Scan(&attempts).Error
	return results, attempts, err
}

// RunCauses implements biz.AutomationSnapshot.
func (s *Store) RunCauses(ctx context.Context, runID string) ([]biz.AutomationRun, error) {
	var rows []automationRun
	err := s.db.WithContext(ctx).Raw(`WITH RECURSIVE cause AS (
			SELECT id, activity_id, 0 AS steps FROM automation_runs WHERE id = ?
			UNION ALL
			SELECT run.id, run.activity_id, cause.steps + 1 FROM cause
			JOIN work_item_activities AS event ON event.id = cause.activity_id
			JOIN automation_runs AS run ON run.id = event.automation_run_id
		)
		SELECT run.* FROM cause JOIN automation_runs AS run ON run.id = cause.id WHERE cause.steps > 0 ORDER BY cause.steps DESC`, runID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	causes := make([]biz.AutomationRun, len(rows))
	for i, row := range rows {
		causes[i] = row.entity()
	}
	return causes, nil
}

// RunPlace implements biz.AutomationSnapshot.
func (s *Store) RunPlace(ctx context.Context, workspaceID, ruleID string) (biz.RulePlace, error) {
	var row automationRun
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND rule_id = ?", workspaceID, ruleID).Order("created_at DESC").Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.RulePlace{}, biz.NotFound
	}
	return row.entity().Place, err
}
