package data

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type automationRun struct {
	ID, WorkspaceID, ItemID, RuleID, RuleName string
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
}

// automationSource are the sourceColumns, all nil for what no rule did.
type automationSource struct {
	RuleID, RuleName, IdentityID, InitiatorID, InitiatorName *string
}

func (row automationSource) of(runID *string) biz.AutomationSource {
	return biz.AutomationSource{RunID: valueOf(runID), RuleID: valueOf(row.RuleID), RuleName: valueOf(row.RuleName), IdentityID: valueOf(row.IdentityID),
		Initiator: biz.NamedReference{ID: valueOf(row.InitiatorID), Name: valueOf(row.InitiatorName)}}
}

// sourceColumns are those of an automationSource, for a statement with sourceJoins.
const sourceColumns = "source_run.rule_id, source_run.rule_name, source_run.identity_id, source_run.initiator_id, initiator.name AS initiator_name"

// sourceJoins returns the joins for sourceColumns. table has the automation_run_id.
func sourceJoins(table string) string {
	return "LEFT JOIN automation_runs AS source_run ON source_run.id = " + table + ".automation_run_id LEFT JOIN users AS initiator ON initiator.id = source_run.initiator_id"
}

// WithRunTransaction implements biz.RunRepo.
func (s *Store) WithRunTransaction(ctx context.Context, fn func(biz.RunWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// BeginAttempt implements biz.RunRepo.
func (s *Store) BeginAttempt(ctx context.Context, runID string) (int, error) {
	var numbers []int
	err := s.db.WithContext(ctx).Raw(`INSERT INTO automation_run_attempts(run_id, number, started_at)
		SELECT run.id, (SELECT count(*) + 1 FROM automation_run_attempts WHERE run_id = run.id), clock_timestamp()
		FROM (SELECT id FROM automation_runs WHERE id = ? FOR UPDATE) AS run
		RETURNING number`, runID).Scan(&numbers).Error
	if err == nil && len(numbers) == 0 {
		err = biz.NotFound
	}
	if err != nil {
		return 0, err
	}
	return numbers[0], nil
}

// EndAttempt implements biz.RunRepo.
func (s *Store) EndAttempt(ctx context.Context, runID string, number int, code string) error {
	return s.db.WithContext(ctx).Table("automation_run_attempts").Where("run_id = ? AND number = ?", runID, number).
		UpdateColumns(map[string]any{"finished_at": gorm.Expr("clock_timestamp()"), "error": code}).Error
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
	var actions []automationRunAction
	if err := tx.Where("run_id = ?", id).Order("position").Find(&actions).Error; err != nil {
		return biz.AutomationRun{}, err
	}
	run := biz.AutomationRun{ID: row.ID, WorkspaceID: row.WorkspaceID, ItemID: row.ItemID, RuleID: row.RuleID, RuleName: row.RuleName, RuleRevision: row.RuleRevision, IdentityID: row.IdentityID,
		Definition: row.Definition, ActivityID: row.ActivityID, HappenedAt: row.HappenedAt, InitiatorID: valueOf(row.InitiatorID), OriginID: row.OriginID,
		State: row.State, Reason: row.Reason, ItemRevision: row.ItemRevision}
	if ids := strings.Trim(row.Chain, "{}"); ids != "" {
		run.Chain = strings.Split(ids, ",")
	}
	for _, a := range actions {
		run.Results = append(run.Results, biz.ActionResult{State: a.State, Failure: a.Reason, FinishedAt: a.FinishedAt})
	}
	return run, nil
}

func (w workspaceWriter) CountRuns(ctx context.Context, originID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&automationRun{}).Where("origin_id = ? AND reason NOT IN ?", originID, []biz.RunReason{biz.LoopStopped, biz.ChainStopped}).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) InsertRuns(ctx context.Context, runs []biz.AutomationRun) error {
	rows, now := make([]automationRun, len(runs)), time.Now().UTC()
	for i, r := range runs {
		rows[i] = automationRun{ID: r.ID, WorkspaceID: r.WorkspaceID, ItemID: r.ItemID, RuleID: r.RuleID, RuleName: r.RuleName, RuleRevision: r.RuleRevision, IdentityID: r.IdentityID,
			Definition: r.Definition, ActivityID: r.ActivityID, HappenedAt: r.HappenedAt, InitiatorID: nullable(r.InitiatorID), OriginID: r.OriginID, Chain: anyOf(r.Chain),
			State: r.State, Reason: r.Reason, CreatedAt: now}
		if r.State != biz.RunPending {
			rows[i].FinishedAt = &now
		}
	}
	return w.tx.WithContext(ctx).CreateInBatches(&rows, 1000).Error
}

func (w workspaceWriter) SaveActionResult(ctx context.Context, r biz.AutomationRun, result biz.ActionResult) error {
	tx := w.tx.WithContext(ctx)
	row := automationRunAction{RunID: r.ID, Position: len(r.Results), State: result.State, Reason: result.Failure, FinishedAt: result.FinishedAt}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	return tx.Model(&automationRun{}).Where("id = ?", r.ID).UpdateColumn("item_revision", r.ItemRevision).Error
}

func (w workspaceWriter) FinishRun(ctx context.Context, r biz.AutomationRun) error {
	return w.tx.WithContext(ctx).Model(&automationRun{}).Where("id = ?", r.ID).
		UpdateColumns(map[string]any{"state": r.State, "reason": r.Reason, "finished_at": time.Now().UTC()}).Error
}
