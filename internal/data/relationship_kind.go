package data

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type relationshipKind struct {
	ID, WorkspaceID, Name, InverseName string
	IsDirectional                      bool
	OutwardKey, InwardKey              string
	CreatedAt, UpdatedAt               time.Time
}

func (row relationshipKind) entity() biz.RelationshipKind {
	return biz.RelationshipKind{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, InverseName: row.InverseName, Directional: row.IsDirectional,
		OutwardKey: row.OutwardKey, InwardKey: row.InwardKey, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

// RelationshipKinds implements biz.RelationshipKindRepo.
func (s *Store) RelationshipKinds(ctx context.Context, workspaceID string) ([]biz.RelationshipKind, error) {
	var rows []relationshipKind
	// IDs are UUIDv7, so they sort in the order of creation.
	if err := s.db.WithContext(ctx).Where("workspace_id = ?", workspaceID).Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	kinds := make([]biz.RelationshipKind, len(rows))
	for i, row := range rows {
		kinds[i] = row.entity()
	}
	return kinds, nil
}

// WithRelationshipKindTransaction runs fn in a transaction covering the kinds of
// relationships of a workspace.
func (s *Store) WithRelationshipKindTransaction(ctx context.Context, fn func(biz.RelationshipKindWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) RelationshipKinds(ctx context.Context, workspaceID string) ([]biz.RelationshipKind, error) {
	return (&Store{db: w.tx}).RelationshipKinds(ctx, workspaceID)
}

func (w workspaceWriter) RelationshipKind(ctx context.Context, workspaceID, id string) (biz.RelationshipKind, error) {
	var row relationshipKind
	err := w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.RelationshipKind{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) InsertRelationshipKind(ctx context.Context, k biz.RelationshipKind) error {
	return w.tx.WithContext(ctx).Create(&relationshipKind{ID: k.ID, WorkspaceID: k.WorkspaceID, Name: k.Name, InverseName: k.InverseName, IsDirectional: k.Directional,
		OutwardKey: k.OutwardKey, InwardKey: k.InwardKey}).Error
}

func (w workspaceWriter) RenameRelationshipKind(ctx context.Context, k biz.RelationshipKind) error {
	return w.tx.WithContext(ctx).Model(&relationshipKind{}).Where("workspace_id = ? AND id = ?", k.WorkspaceID, k.ID).
		Updates(map[string]any{"name": k.Name, "inverse_name": k.InverseName, "updated_at": nextUpdate()}).Error
}

func (w workspaceWriter) IsRelationshipKindUsed(ctx context.Context, k biz.RelationshipKind) (bool, error) {
	var used bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM work_item_links WHERE workspace_id = ? AND kind_id = ?)", k.WorkspaceID, k.ID).Scan(&used).Error
	if err != nil {
		return false, err
	}
	for _, key := range k.Keys() {
		if used {
			break
		}
		if used, err = w.isRequired(ctx, k.WorkspaceID, biz.RequiredRelationship, key); err != nil {
			return false, err
		}
	}
	return used, nil
}

func (w workspaceWriter) DeleteRelationshipKind(ctx context.Context, k biz.RelationshipKind) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", k.WorkspaceID, k.ID).Delete(&relationshipKind{}).Error
}

// isRequired reports whether a transition of any workflow of the workspace has a
// requirement of that kind with the key.
func (w workspaceWriter) isRequired(ctx context.Context, workspaceID string, kind biz.RequirementKind, key string) (bool, error) {
	requirement, err := json.Marshal([]map[string]string{{"kind": string(kind), "key": key}})
	if err != nil {
		return false, err
	}
	var required bool
	err = w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM workflow_transitions WHERE workspace_id = ? AND requirements @> ?::jsonb)", workspaceID, string(requirement)).
		Scan(&required).Error
	return required, err
}
