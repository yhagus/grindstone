package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// cycle is a row of cycles. The dates are written as YYYY-MM-DD.
type cycle struct {
	ID, WorkspaceID, ProjectID, Name, Description string
	OwnerID                                       *string
	StartDate, EndDate                            string
	State                                         biz.CycleState
	StartedAt                                     *time.Time
	CreatedAt, UpdatedAt                          time.Time
}

// describedCycle is a cycle with the name of its owner and what its closure recorded. The
// latter is NULL for a cycle that is not closed.
type describedCycle struct {
	Cycle                              cycle `gorm:"embedded"`
	OwnerName                          *string
	ClosedAt                           *time.Time
	ScaleName, EstimateUnit            *string
	HasAmounts                         *bool
	TransferredToID, TransferredToName *string
}

func (row describedCycle) snapshot() *biz.CycleSnapshot {
	if row.ClosedAt == nil {
		return nil
	}
	s := &biz.CycleSnapshot{ClosedAt: *row.ClosedAt, TransferredTo: biz.NamedReference{ID: valueOf(row.TransferredToID), Name: valueOf(row.TransferredToName)}}
	if row.ScaleName != nil {
		s.Measure = &biz.EstimateMeasure{ScaleName: *row.ScaleName, Unit: biz.EstimationUnit(valueOf(row.EstimateUnit)), HasAmounts: *row.HasAmounts}
	}
	return s
}

func (row describedCycle) entity() biz.Cycle {
	c := row.Cycle
	return biz.Cycle{ID: c.ID, WorkspaceID: c.WorkspaceID, ProjectID: c.ProjectID, Name: c.Name, Description: c.Description,
		Owner: biz.NamedReference{ID: valueOf(c.OwnerID), Name: valueOf(row.OwnerName)}, StartDate: c.StartDate, EndDate: c.EndDate,
		State: c.State, StartedAt: c.StartedAt, Snapshot: row.snapshot(), CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
}

// WithCycleReader implements biz.CycleRepo.
func (s *Store) WithCycleReader(ctx context.Context, fn func(biz.CycleReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithCycleTransaction runs fn in a transaction covering the cycles of a project and their
// work items.
func (s *Store) WithCycleTransaction(ctx context.Context, fn func(biz.CycleWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Cycles implements biz.CycleReader.
func (s *Store) Cycles(ctx context.Context, workspaceID, projectID string) ([]biz.Cycle, error) {
	return findCycles(s.db.WithContext(ctx), "cycles.workspace_id = ? AND cycles.project_id = ?", workspaceID, projectID)
}

// Cycle implements biz.CycleReader.
func (s *Store) Cycle(ctx context.Context, workspaceID, projectID, id string) (biz.Cycle, error) {
	found, err := findCycles(s.db.WithContext(ctx), "cycles.workspace_id = ? AND cycles.project_id = ? AND cycles.id = ?", workspaceID, projectID, id)
	if err != nil {
		return biz.Cycle{}, err
	}
	if len(found) == 0 {
		return biz.Cycle{}, biz.NotFound
	}
	return found[0], nil
}

// findCycles returns the cycles for which the condition on "cycles" holds, by their dates.
func findCycles(db *gorm.DB, condition string, args ...any) ([]biz.Cycle, error) {
	var rows []describedCycle
	err := db.Table("cycles").
		Select(`cycles.id, cycles.workspace_id, cycles.project_id, cycles.name, cycles.description, cycles.owner_id, cycles.state, cycles.started_at, cycles.created_at, cycles.updated_at,
			to_char(cycles.start_date, 'YYYY-MM-DD') AS start_date, to_char(cycles.end_date, 'YYYY-MM-DD') AS end_date, users.name AS owner_name,
			snapshot.closed_at, snapshot.scale_name, snapshot.estimate_unit, snapshot.has_amounts, snapshot.transferred_to_id, destination.name AS transferred_to_name`).
		Joins("LEFT JOIN users ON users.id = cycles.owner_id").
		Joins("LEFT JOIN cycle_snapshots AS snapshot ON snapshot.cycle_id = cycles.id").
		Joins("LEFT JOIN cycles AS destination ON destination.id = snapshot.transferred_to_id").Where(condition, args...).Order("cycles.start_date, cycles.end_date, cycles.id").Scan(&rows).Error
	cycles := make([]biz.Cycle, len(rows))
	for i, row := range rows {
		cycles[i] = row.entity()
	}
	return cycles, err
}

func (w workspaceWriter) Cycles(ctx context.Context, workspaceID, projectID string) ([]biz.Cycle, error) {
	return (&Store{db: w.tx}).Cycles(ctx, workspaceID, projectID)
}

func (w workspaceWriter) Cycle(ctx context.Context, workspaceID, projectID, id string) (biz.Cycle, error) {
	return (&Store{db: w.tx}).Cycle(ctx, workspaceID, projectID, id)
}

func (w workspaceWriter) InsertCycle(ctx context.Context, c biz.Cycle) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "cycle", ResourceID: c.ID, Action: "created", ProjectID: c.ProjectID})
	return w.tx.WithContext(ctx).Create(&cycle{ID: c.ID, WorkspaceID: c.WorkspaceID, ProjectID: c.ProjectID, Name: c.Name, Description: c.Description,
		OwnerID: nullable(c.Owner.ID), StartDate: c.StartDate, EndDate: c.EndDate, State: c.State}).Error
}

func (w workspaceWriter) UpdateCycle(ctx context.Context, c biz.Cycle) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "cycle", ResourceID: c.ID, Action: "updated", ProjectID: c.ProjectID})
	return w.changeCycle(ctx, c, map[string]any{"name": c.Name, "description": c.Description, "owner_id": nullable(c.Owner.ID), "start_date": c.StartDate, "end_date": c.EndDate})
}

func (w workspaceWriter) StartCycle(ctx context.Context, c biz.Cycle, at time.Time) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "cycle", ResourceID: c.ID, Action: "started", ProjectID: c.ProjectID})
	// What came or left before the start has no later time than it, even when the clock of another
	// server was ahead, because the scope changes compare them.
	return w.changeCycle(ctx, c, map[string]any{"state": biz.CycleActive,
		"started_at": gorm.Expr("GREATEST(?::timestamptz, (SELECT max(GREATEST(added_at, removed_at)) FROM cycle_memberships WHERE cycle_id = cycles.id))", at)})
}

// changeCycle stores the columns in changes and makes updated_at later.
func (w workspaceWriter) changeCycle(ctx context.Context, c biz.Cycle, changes map[string]any) error {
	changes["updated_at"] = nextUpdate()
	return w.tx.WithContext(ctx).Model(&cycle{}).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteCycle(ctx context.Context, c biz.Cycle) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: c.WorkspaceID, EventGroup: "cycle", ResourceID: c.ID, Action: "deleted", ProjectID: c.ProjectID})
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).Delete(&cycle{}).Error
}

func (w workspaceWriter) AllowParallelCycles(ctx context.Context, workspaceID, projectID string, allowed bool) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: workspaceID, EventGroup: "project", ResourceID: projectID, Action: "updated", ProjectID: projectID})
	return w.tx.WithContext(ctx).Model(&project{}).Where("workspace_id = ? AND id = ?", workspaceID, projectID).
		UpdateColumns(map[string]any{"allows_parallel_cycles": allowed, "updated_at": nextUpdate()}).Error
}
