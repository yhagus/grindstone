package data

import (
	"context"
	"errors"
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workItemLink struct{ ID, WorkspaceID, KindID, FromItemID, ToItemID string }

// currentRelationship is a link with its kind.
type currentRelationship struct {
	Link workItemLink     `gorm:"embedded"`
	Kind relationshipKind `gorm:"embedded;embeddedPrefix:definition_"`
}

func (row currentRelationship) entity() biz.Relationship {
	return biz.Relationship{ID: row.Link.ID, Kind: row.Kind.entity(), FromID: row.Link.FromItemID, ToID: row.Link.ToItemID}
}

// relationshipsOf selects the links of a workspace as "link" with their kinds.
func relationshipsOf(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("work_item_links AS link").
		Select(`link.id, link.workspace_id, link.kind_id, link.from_item_id, link.to_item_id,
			kind.id AS definition_id, kind.workspace_id AS definition_workspace_id, kind.name AS definition_name, kind.inverse_name AS definition_inverse_name,
			kind.is_directional AS definition_is_directional, kind.outward_key AS definition_outward_key, kind.inward_key AS definition_inward_key,
			kind.created_at AS definition_created_at, kind.updated_at AS definition_updated_at`).
		Joins("JOIN relationship_kinds AS kind ON kind.id = link.kind_id").Where("link.workspace_id = ?", workspaceID)
}

// Relationships implements biz.WorkItemSnapshot.
func (s *Store) Relationships(ctx context.Context, workspaceID, itemID string) ([]biz.Relationship, error) {
	var rows []currentRelationship
	// IDs are UUIDv7, so they sort in the order of creation.
	err := relationshipsOf(s.db.WithContext(ctx), workspaceID).Where("(link.from_item_id = ? OR link.to_item_id = ?)", itemID, itemID).
		Where("NOT EXISTS (SELECT FROM work_items WHERE id IN (link.from_item_id, link.to_item_id) AND deletion_id IS NOT NULL)").
		Order(clause.OrderBy{Expression: gorm.Expr("link.kind_id, (kind.is_directional AND link.to_item_id = ?), link.id", itemID)}).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	relationships := make([]biz.Relationship, len(rows))
	for i, row := range rows {
		relationships[i] = row.entity()
	}
	return relationships, nil
}

// VisibleLinks implements biz.WorkItemSnapshot.
func (s *Store) VisibleLinks(ctx context.Context, actor biz.Actor, workspaceID string, ids []string) ([]biz.ItemLink, error) {
	db := s.db.WithContext(ctx)
	var links []workItemLink
	err := db.Table("work_item_links AS link").Select("link.id, link.kind_id, link.from_item_id, link.to_item_id").
		Joins("JOIN relationship_kinds AS kind ON kind.id = link.kind_id AND kind.is_directional").
		Where("link.workspace_id = ? AND (link.from_item_id = ANY(?::uuid[]) OR link.to_item_id = ANY(?::uuid[]))", workspaceID, anyOf(ids), anyOf(ids)).
		Order("link.id").Scan(&links).Error
	if err != nil || len(links) == 0 {
		return nil, err
	}
	ends := make([]string, 0, 2*len(links))
	for _, l := range links {
		ends = append(ends, l.FromItemID, l.ToItemID)
	}
	slices.Sort(ends)
	access := workItemAccess
	// The right to edit the relationships stands in for that to view a field: "editable" is
	// NULL where the actor does not have it.
	access.ViewField, access.Fields = biz.EditItemRelationships, map[string]string{"editable": "true"}
	access.Where, access.Args = "record.id = ANY(@ends ::uuid[])", map[string]any{"ends": anyOf(slices.Compact(ends))}
	var visible []struct {
		ID       string
		Editable *bool
	}
	if err := db.Table("(?) AS item", VisibleRecords(db, actor, workspaceID, access)).Select("item.id, item.editable").Scan(&visible).Error; err != nil {
		return nil, err
	}
	editable := make(map[string]bool, len(visible))
	for _, item := range visible {
		editable[item.ID] = item.Editable != nil
	}
	var found []biz.ItemLink
	for _, l := range links {
		from, seesFrom := editable[l.FromItemID]
		to, seesTo := editable[l.ToItemID]
		if seesFrom && seesTo {
			found = append(found, biz.ItemLink{ID: l.ID, KindID: l.KindID, FromID: l.FromItemID, ToID: l.ToItemID, Removable: from && to})
		}
	}
	return found, nil
}

// WorkItems implements biz.WorkItemSnapshot.
func (s *Store) WorkItems(ctx context.Context, workspaceID string, ids []string) ([]biz.WorkItem, error) {
	return findWorkItems(s.db.WithContext(ctx), "record.workspace_id = ? AND record.id = ANY(?::uuid[])", workspaceID, anyOf(ids))
}

func (w workspaceWriter) Relationships(ctx context.Context, workspaceID, itemID string) ([]biz.Relationship, error) {
	return (&Store{db: w.tx}).Relationships(ctx, workspaceID, itemID)
}

func (w workspaceWriter) WorkItems(ctx context.Context, workspaceID string, ids []string) ([]biz.WorkItem, error) {
	return (&Store{db: w.tx}).WorkItems(ctx, workspaceID, ids)
}

func (w workspaceWriter) Relationship(ctx context.Context, workspaceID, id string) (biz.Relationship, error) {
	var row currentRelationship
	err := relationshipsOf(w.tx.WithContext(ctx), workspaceID).Where("link.id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Relationship{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) InsertRelationship(ctx context.Context, workspaceID string, r biz.Relationship) error {
	return w.tx.WithContext(ctx).Create(&workItemLink{ID: r.ID, WorkspaceID: workspaceID, KindID: r.Kind.ID, FromItemID: r.FromID, ToItemID: r.ToID}).Error
}

func (w workspaceWriter) DeleteRelationship(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&workItemLink{}).Error
}

func (w workspaceWriter) TouchWorkItems(ctx context.Context, workspaceID string, ids ...string) error {
	recordOf(w.tx).noteItems(ids...)
	return w.tx.WithContext(ctx).Model(&workItem{}).Where("workspace_id = ? AND id = ANY(?::uuid[])", workspaceID, anyOf(ids)).UpdateColumn("updated_at", nextUpdate()).Error
}
