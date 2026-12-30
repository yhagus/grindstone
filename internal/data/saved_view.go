package data

import (
	"cmp"
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type savedView struct {
	ID, WorkspaceID string
	// NodeID is the folder or list, and ProjectID nil then.
	ProjectID, NodeID *string
	InMyWork          bool
	// PersonalTo is the owner of a personal view and nil for a shared one.
	OwnerID, PersonalTo *string
	Name                string
	Layout              biz.ViewLayout
	Definition          biz.SavedViewDefinition `gorm:"serializer:json"`
	UpdatedAt           time.Time
}

// foundView is a savedView with what other tables say about it.
type foundView struct {
	View      savedView `gorm:"embedded"`
	NodeKind  *biz.NodeKind
	OwnerName *string
}

func (row foundView) entity() biz.SavedView {
	v := row.View
	found := biz.SavedView{ID: v.ID, WorkspaceID: v.WorkspaceID, Place: biz.ViewPlace{ProjectID: valueOf(v.ProjectID), MyWork: v.InMyWork}, Name: v.Name, Shared: v.PersonalTo == nil,
		OwnerID: valueOf(v.OwnerID), OwnerName: valueOf(row.OwnerName), Layout: v.Layout, Definition: v.Definition, UpdatedAt: v.UpdatedAt}
	switch {
	case row.NodeKind == nil:
	case *row.NodeKind == biz.FolderNode:
		found.Place.FolderID = valueOf(v.NodeID)
	default:
		found.Place.ListID = valueOf(v.NodeID)
	}
	return found
}

// savedViewOrder is how a member arranged the views of one place.
type savedViewOrder struct {
	WorkspaceID, UserID string
	ProjectID, NodeID   *string
	InMyWork            bool
	ViewIDs             []string `gorm:"serializer:json"`
}

// viewPlaceColumns returns project_id and node_id for the place, both nil for the workspace and
// for My Work, which in_my_work tells apart.
func viewPlaceColumns(place biz.ViewPlace) (projectID, nodeID *string) {
	return nullable(place.ProjectID), nullable(cmp.Or(place.FolderID, place.ListID))
}

// inViewPlace limits a query for a table with viewPlaceColumns and in_my_work to the place.
func inViewPlace(query *gorm.DB, workspaceID string, place biz.ViewPlace) *gorm.DB {
	query = query.Where("workspace_id = ?", workspaceID)
	projectID, nodeID := viewPlaceColumns(place)
	switch {
	case projectID != nil:
		return query.Where("project_id = ?", *projectID)
	case nodeID != nil:
		return query.Where("node_id = ?", *nodeID)
	default:
		return query.Where("project_id IS NULL AND node_id IS NULL AND in_my_work = ?", place.MyWork)
	}
}

// findSavedViews returns the views in the query that are shared or belong to the user, the
// oldest first.
func findSavedViews(db, query *gorm.DB, userID string) ([]biz.SavedView, error) {
	var rows []foundView
	err := db.Table("(?) AS view", query.Model(&savedView{}).Where("personal_to IS NULL OR personal_to = ?", userID)).
		Select("view.*, project_nodes.kind AS node_kind, users.name AS owner_name").
		Joins("LEFT JOIN project_nodes ON project_nodes.id = view.node_id").
		Joins("LEFT JOIN users ON users.id = view.owner_id").
		Order("view.id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	views := make([]biz.SavedView, len(rows))
	for i, row := range rows {
		views[i] = row.entity()
	}
	return views, nil
}

// WithSavedViewSnapshot implements biz.SavedViewRepo.
func (s *Store) WithSavedViewSnapshot(ctx context.Context, fn func(biz.SavedViewSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithSavedViewTransaction runs fn in a transaction covering the saved views of a workspace.
func (s *Store) WithSavedViewTransaction(ctx context.Context, fn func(biz.SavedViewWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// SavedView implements biz.SavedViewSnapshot.
func (s *Store) SavedView(ctx context.Context, workspaceID, userID, id string) (biz.SavedView, error) {
	db := s.db.WithContext(ctx)
	views, err := findSavedViews(db, db.Where("workspace_id = ? AND id = ?", workspaceID, id), userID)
	if err != nil {
		return biz.SavedView{}, err
	}
	if len(views) == 0 {
		return biz.SavedView{}, biz.NotFound
	}
	return views[0], nil
}

// SavedViews implements biz.SavedViewSnapshot.
func (s *Store) SavedViews(ctx context.Context, workspaceID, userID string, place biz.ViewPlace) ([]biz.SavedView, error) {
	db := s.db.WithContext(ctx)
	return findSavedViews(db, inViewPlace(db, workspaceID, place), userID)
}

// SavedViewOrder implements biz.SavedViewSnapshot.
func (s *Store) SavedViewOrder(ctx context.Context, workspaceID, userID string, place biz.ViewPlace) ([]string, error) {
	var rows []savedViewOrder
	err := inViewPlace(s.db.WithContext(ctx), workspaceID, place).Where("user_id = ?", userID).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return rows[0].ViewIDs, nil
}

func (w workspaceWriter) SavedView(ctx context.Context, workspaceID, userID, id string) (biz.SavedView, error) {
	return (&Store{db: w.tx}).SavedView(ctx, workspaceID, userID, id)
}

func (w workspaceWriter) SavedViews(ctx context.Context, workspaceID, userID string, place biz.ViewPlace) ([]biz.SavedView, error) {
	return (&Store{db: w.tx}).SavedViews(ctx, workspaceID, userID, place)
}

func (w workspaceWriter) SavedViewOrder(ctx context.Context, workspaceID, userID string, place biz.ViewPlace) ([]string, error) {
	return (&Store{db: w.tx}).SavedViewOrder(ctx, workspaceID, userID, place)
}

func (w workspaceWriter) SavedViewPeople(ctx context.Context, workspaceID, id string) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Raw(`SELECT id FROM (
			SELECT owner_id AS id FROM saved_views WHERE workspace_id = @workspace AND id = @view
			UNION SELECT unnest(ARRAY[published_by, withdrawn_by]) FROM publications WHERE workspace_id = @workspace AND view_id = @view
		) AS people WHERE id IS NOT NULL`, map[string]any{"workspace": workspaceID, "view": id}).Scan(&ids).Error
	return ids, err
}

func (w workspaceWriter) CountSavedViews(ctx context.Context, workspaceID, userID string, place biz.ViewPlace) (shared, personal int, err error) {
	var counted struct{ Shared, Personal int }
	err = inViewPlace(w.tx.WithContext(ctx).Model(&savedView{}), workspaceID, place).
		Select("COUNT(*) FILTER (WHERE personal_to IS NULL) AS shared, COUNT(*) FILTER (WHERE personal_to = ?) AS personal", userID).Scan(&counted).Error
	return counted.Shared, counted.Personal, err
}

// personalTo returns the column of that name for v.
func personalTo(v biz.SavedView) *string {
	if v.Shared {
		return nil
	}
	return nullable(v.OwnerID)
}

func (w workspaceWriter) InsertSavedView(ctx context.Context, v biz.SavedView) error {
	projectID, nodeID := viewPlaceColumns(v.Place)
	tx := w.tx.WithContext(ctx)
	err := tx.Create(&savedView{ID: v.ID, WorkspaceID: v.WorkspaceID, ProjectID: projectID, NodeID: nodeID, InMyWork: v.Place.MyWork, OwnerID: nullable(v.OwnerID), PersonalTo: personalTo(v),
		Name: v.Name, Layout: v.Layout, Definition: v.Definition}).Error
	if err != nil {
		return err
	}
	return noteSharedView(tx, v.ID)
}

func (w workspaceWriter) UpdateSavedView(ctx context.Context, v biz.SavedView) error {
	// A map of changes does not go through the serializer of the column.
	definition, err := json.Marshal(v.Definition)
	if err != nil {
		return err
	}
	changes := map[string]any{"name": v.Name, "personal_to": personalTo(v), "layout": v.Layout, "definition": string(definition), "updated_at": nextUpdate()}
	tx := w.tx.WithContext(ctx)
	if err := noteSharedView(tx, v.ID); err != nil {
		return err
	}
	if err := tx.Model(&savedView{}).Where("workspace_id = ? AND id = ?", v.WorkspaceID, v.ID).UpdateColumns(changes).Error; err != nil {
		return err
	}
	return noteSharedView(tx, v.ID)
}

func (w workspaceWriter) DeleteSavedView(ctx context.Context, v biz.SavedView) error {
	tx := w.tx.WithContext(ctx)
	if err := noteSharedView(tx, v.ID); err != nil {
		return err
	}
	return tx.Where("workspace_id = ? AND id = ?", v.WorkspaceID, v.ID).Delete(&savedView{}).Error
}

func (w workspaceWriter) SaveSavedViewOrder(ctx context.Context, workspaceID, userID string, place biz.ViewPlace, ids []string) error {
	projectID, nodeID := viewPlaceColumns(place)
	row := savedViewOrder{WorkspaceID: workspaceID, UserID: userID, ProjectID: projectID, NodeID: nodeID, InMyWork: place.MyWork, ViewIDs: ids}
	key := []clause.Column{{Name: "workspace_id"}, {Name: "user_id"}, {Name: "project_id"}, {Name: "node_id"}, {Name: "in_my_work"}}
	return w.tx.WithContext(ctx).Clauses(clause.OnConflict{Columns: key, DoUpdates: clause.AssignmentColumns([]string{"view_ids"})}).Create(&row).Error
}
