package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type triageStatus struct {
	ID, WorkspaceID string
	Kind            biz.TriageKind
	Name, Color     string
	Position        int
	UpdatedAt       time.Time
}

func (row triageStatus) entity() biz.TriageStatus {
	return biz.TriageStatus{ID: row.ID, WorkspaceID: row.WorkspaceID, Kind: row.Kind, Name: row.Name, Color: row.Color, UpdatedAt: row.UpdatedAt}
}

// TriageStatuses implements biz.TriageStatusRepo.
func (s *Store) TriageStatuses(ctx context.Context, workspaceID string) ([]biz.TriageStatus, error) {
	var rows []triageStatus
	if err := s.db.WithContext(ctx).Where("workspace_id = ?", workspaceID).Order("position, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	statuses := make([]biz.TriageStatus, len(rows))
	for i, row := range rows {
		statuses[i] = row.entity()
	}
	return statuses, nil
}

// WithTriageStatusTransaction runs fn in a transaction covering the triage statuses of a workspace.
func (s *Store) WithTriageStatusTransaction(ctx context.Context, fn func(biz.TriageStatusWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) TriageStatuses(ctx context.Context, workspaceID string) ([]biz.TriageStatus, error) {
	return (&Store{db: w.tx}).TriageStatuses(ctx, workspaceID)
}

func (w workspaceWriter) TriageStatus(ctx context.Context, workspaceID, id string) (biz.TriageStatus, error) {
	var row triageStatus
	err := w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.TriageStatus{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) AddTriageStatuses(ctx context.Context, statuses []biz.TriageStatus) error {
	rows := make([]triageStatus, len(statuses))
	for i, s := range statuses {
		rows[i] = triageStatus{ID: s.ID, WorkspaceID: s.WorkspaceID, Kind: s.Kind, Name: s.Name, Color: s.Color, Position: i}
	}
	return w.tx.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "workspace_id"}, {Name: "kind"}}, DoNothing: true}).Create(&rows).Error
}

func (w workspaceWriter) UpdateTriageStatus(ctx context.Context, s biz.TriageStatus) error {
	changes := map[string]any{"name": s.Name, "color": s.Color, "updated_at": nextUpdate()}
	return nameWriteError(w.tx.WithContext(ctx).Model(&triageStatus{}).Where("workspace_id = ? AND id = ?", s.WorkspaceID, s.ID).Updates(changes).Error, biz.TriageStatusNameTaken)
}

func (w workspaceWriter) ArrangeTriageStatuses(ctx context.Context, workspaceID string, ids []string) error {
	return w.tx.WithContext(ctx).Exec(`UPDATE triage_statuses SET position = place.number - 1
		FROM unnest(?::uuid[]) WITH ORDINALITY AS place (id, number)
		WHERE triage_statuses.workspace_id = ? AND triage_statuses.id = place.id`, anyOf(ids), workspaceID).Error
}
