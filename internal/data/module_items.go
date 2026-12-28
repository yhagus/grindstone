package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type moduleItem struct{ WorkspaceID, ProjectID, ModuleID, ItemID string }

// itemModule is a module that a work item is in.
type itemModule struct {
	ItemID, ModuleID, Name string
	IsArchived             bool
}

// findItemModules returns the modules that have the work items with ids, by name.
func findItemModules(db *gorm.DB, itemIDs []string) ([]itemModule, error) {
	var found []itemModule
	err := db.Table("module_items").Select("module_items.item_id, modules.id AS module_id, modules.name, modules.archived_at IS NOT NULL AS is_archived").
		Joins("JOIN modules ON modules.id = module_items.module_id").Where("module_items.item_id = ANY(?::uuid[])", anyOf(itemIDs)).
		Order("modules.name, modules.id").Scan(&found).Error
	return found, err
}

func (w workspaceWriter) ModuleItems(ctx context.Context, m biz.Module) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Model(&moduleItem{}).Where("workspace_id = ? AND project_id = ? AND module_id = ?", m.WorkspaceID, m.ProjectID, m.ID).Pluck("item_id", &ids).Error
	return ids, err
}

func (w workspaceWriter) AddModuleItems(ctx context.Context, m biz.Module, ids []string) error {
	rows := make([]moduleItem, len(ids))
	for i, id := range ids {
		rows[i] = moduleItem{WorkspaceID: m.WorkspaceID, ProjectID: m.ProjectID, ModuleID: m.ID, ItemID: id}
	}
	return w.tx.WithContext(ctx).Create(&rows).Error
}

func (w workspaceWriter) RemoveModuleItem(ctx context.Context, m biz.Module, itemID string) error {
	return w.tx.WithContext(ctx).Where("module_id = ? AND item_id = ?", m.ID, itemID).Delete(&moduleItem{}).Error
}
