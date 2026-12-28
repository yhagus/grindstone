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

// ownedCycle is a cycle with the name of its owner.
type ownedCycle struct {
	Cycle     cycle `gorm:"embedded"`
	OwnerName *string
}

func (row ownedCycle) entity() biz.Cycle {
	c := row.Cycle
	return biz.Cycle{ID: c.ID, WorkspaceID: c.WorkspaceID, ProjectID: c.ProjectID, Name: c.Name, Description: c.Description,
		Owner: biz.NamedReference{ID: valueOf(c.OwnerID), Name: valueOf(row.OwnerName)}, StartDate: c.StartDate, EndDate: c.EndDate,
		State: c.State, StartedAt: c.StartedAt, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
}

// cycledItemAccess is workItemAccess with a column that is true for a work item of which the
// actor may view the cycles, and NULL otherwise.
var cycledItemAccess = RecordAccess{
	Table: workItemAccess.Table, View: workItemAccess.View, Creator: workItemAccess.Creator, Assignees: workItemAccess.Assignees,
	ViewField: biz.ViewWorkItemField, Fields: map[string]string{biz.CyclesField: "true"},
}

// visibleCycleItems selects cycle_id and item_id of the work items that cycles have now and of
// which the actor may view the cycles. Narrow it down by "cycles" and "membership".
func visibleCycleItems(db *gorm.DB, actor biz.Actor, workspaceID string) *gorm.DB {
	return db.Table("cycle_memberships AS membership").Select("membership.cycle_id, membership.item_id").
		Joins("JOIN cycles ON cycles.id = membership.cycle_id").
		Joins("JOIN (?) AS visible ON visible.id = membership.item_id AND visible.cycles", VisibleRecords(db, actor, workspaceID, cycledItemAccess)).
		Where("membership.workspace_id = ? AND membership.removed_at IS NULL", workspaceID)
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
	var rows []ownedCycle
	err := db.Table("cycles").
		Select(`cycles.id, cycles.workspace_id, cycles.project_id, cycles.name, cycles.description, cycles.owner_id, cycles.state, cycles.started_at, cycles.created_at, cycles.updated_at,
			to_char(cycles.start_date, 'YYYY-MM-DD') AS start_date, to_char(cycles.end_date, 'YYYY-MM-DD') AS end_date, users.name AS owner_name`).
		Joins("LEFT JOIN users ON users.id = cycles.owner_id").Where(condition, args...).Order("cycles.start_date, cycles.end_date, cycles.id").Scan(&rows).Error
	cycles := make([]biz.Cycle, len(rows))
	for i, row := range rows {
		cycles[i] = row.entity()
	}
	return cycles, err
}

// VisibleCycles implements biz.CycleReader.
func (s *Store) VisibleCycles(ctx context.Context, actor biz.Actor, workspaceID, projectID string) ([]string, error) {
	db := s.db.WithContext(ctx)
	var ids []string
	err := db.Table("(?) AS listed", visibleCycleItems(db, actor, workspaceID).Where("cycles.project_id = ?", projectID)).Distinct().Pluck("cycle_id", &ids).Error
	return ids, err
}

// TallyCycles implements biz.CycleReader.
func (s *Store) TallyCycles(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (map[string]biz.ItemTally, error) {
	db := s.db.WithContext(ctx)
	sets := db.Table("(?) AS listed", visibleCycleItems(db, actor, workspaceID).Where("cycles.project_id = ?", projectID)).Select("cycle_id AS set_id, item_id")
	return tallyItems(db, actor, workspaceID, sets)
}

func (w workspaceWriter) Cycles(ctx context.Context, workspaceID, projectID string) ([]biz.Cycle, error) {
	return (&Store{db: w.tx}).Cycles(ctx, workspaceID, projectID)
}

func (w workspaceWriter) Cycle(ctx context.Context, workspaceID, projectID, id string) (biz.Cycle, error) {
	return (&Store{db: w.tx}).Cycle(ctx, workspaceID, projectID, id)
}

func (w workspaceWriter) VisibleCycles(ctx context.Context, actor biz.Actor, workspaceID, projectID string) ([]string, error) {
	return (&Store{db: w.tx}).VisibleCycles(ctx, actor, workspaceID, projectID)
}

func (w workspaceWriter) TallyCycles(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (map[string]biz.ItemTally, error) {
	return (&Store{db: w.tx}).TallyCycles(ctx, actor, workspaceID, projectID)
}

func (w workspaceWriter) CountVisibleWorkItems(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (int, error) {
	return (&Store{db: w.tx}).CountVisibleWorkItems(ctx, actor, workspaceID, projectID)
}

func (w workspaceWriter) InsertCycle(ctx context.Context, c biz.Cycle) error {
	return w.tx.WithContext(ctx).Create(&cycle{ID: c.ID, WorkspaceID: c.WorkspaceID, ProjectID: c.ProjectID, Name: c.Name, Description: c.Description,
		OwnerID: nullable(c.Owner.ID), StartDate: c.StartDate, EndDate: c.EndDate, State: c.State}).Error
}

func (w workspaceWriter) UpdateCycle(ctx context.Context, c biz.Cycle) error {
	return w.changeCycle(ctx, c, map[string]any{"name": c.Name, "description": c.Description, "owner_id": nullable(c.Owner.ID), "start_date": c.StartDate, "end_date": c.EndDate})
}

func (w workspaceWriter) StartCycle(ctx context.Context, c biz.Cycle, at time.Time) error {
	return w.changeCycle(ctx, c, map[string]any{"state": biz.CycleActive, "started_at": at})
}

// changeCycle stores the columns in changes and makes updated_at later.
func (w workspaceWriter) changeCycle(ctx context.Context, c biz.Cycle, changes map[string]any) error {
	changes["updated_at"] = nextUpdate()
	return w.tx.WithContext(ctx).Model(&cycle{}).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteCycle(ctx context.Context, c biz.Cycle) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).Delete(&cycle{}).Error
}

func (w workspaceWriter) AllowParallelCycles(ctx context.Context, workspaceID, projectID string, allowed bool) error {
	return w.tx.WithContext(ctx).Model(&project{}).Where("workspace_id = ? AND id = ?", workspaceID, projectID).
		UpdateColumns(map[string]any{"allows_parallel_cycles": allowed, "updated_at": nextUpdate()}).Error
}
