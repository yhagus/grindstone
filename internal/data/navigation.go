package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type workspaceNavigation struct {
	WorkspaceID     string `gorm:"primaryKey"`
	UserID          string `gorm:"primaryKey"`
	SidebarWidth    int
	Collapsed       bool
	CollapsedGroups []string           `gorm:"serializer:json"`
	HiddenSections  []string           `gorm:"serializer:json"`
	SectionOrder    []string           `gorm:"serializer:json"`
	Favorites       []favoriteDocument `gorm:"serializer:json"`
}

// favoriteDocument is a favorite as the database stores it.
type favoriteDocument struct {
	Type biz.FavoriteType `json:"type"`
	ID   string           `json:"id"`
}

func navigationRow(workspaceID, userID string, n biz.WorkspaceNavigation) workspaceNavigation {
	row := workspaceNavigation{WorkspaceID: workspaceID, UserID: userID, SidebarWidth: n.SidebarWidth, Collapsed: n.Collapsed,
		CollapsedGroups: n.CollapsedGroups, HiddenSections: n.HiddenSections, SectionOrder: n.SectionOrder, Favorites: []favoriteDocument{}}
	for _, f := range n.Favorites {
		row.Favorites = append(row.Favorites, favoriteDocument(f))
	}
	return row
}

func (row workspaceNavigation) entity() biz.WorkspaceNavigation {
	n := biz.WorkspaceNavigation{SidebarWidth: row.SidebarWidth, Collapsed: row.Collapsed,
		CollapsedGroups: row.CollapsedGroups, HiddenSections: row.HiddenSections, SectionOrder: row.SectionOrder}
	for _, f := range row.Favorites {
		n.Favorites = append(n.Favorites, biz.Favorite(f))
	}
	return n
}

func (s *Store) Navigation(ctx context.Context, workspaceID, userID string) (biz.WorkspaceNavigation, error) {
	row := navigationRow(workspaceID, userID, biz.DefaultNavigation())
	err := s.db.WithContext(ctx).Limit(1).Find(&row).Error
	return row.entity(), err
}

func (s *Store) ChangeNavigation(ctx context.Context, workspaceID, userID string, change func(biz.Workspace, *biz.WorkspaceNavigation) error) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, err := workspaceWriter{tx}.LockWorkspace(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		row := navigationRow(workspaceID, userID, biz.DefaultNavigation())
		if err := lockOrCreate(tx, &row); err != nil {
			return err
		}
		changed := row.entity()
		if err := change(locked, &changed); err != nil {
			return err
		}
		row = navigationRow(workspaceID, userID, changed)
		return tx.Select("*").Updates(&row).Error
	})
	// Deleting a user ends the membership without locking the workspace.
	if goneMeanwhile(err) {
		return biz.NotFound
	}
	return err
}
