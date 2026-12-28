package data

import (
	"context"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// module is a row of modules. The dates are written as YYYY-MM-DD.
type module struct {
	ID, WorkspaceID, ProjectID, Name, Description string
	LeadID                                        *string
	Status                                        biz.ModuleStatus
	StartDate, DueDate                            *string
	ArchivedAt                                    *time.Time
	CreatedAt, UpdatedAt                          time.Time
}

type moduleMember struct{ WorkspaceID, ModuleID, UserID string }

type moduleLink struct {
	WorkspaceID, ModuleID string
	Position              int
	Title, URL            string
}

// ledModule is a module with the name of its lead.
type ledModule struct {
	Module   module `gorm:"embedded"`
	LeadName *string
}

func (row ledModule) entity() biz.Module {
	m := row.Module
	return biz.Module{ID: m.ID, WorkspaceID: m.WorkspaceID, ProjectID: m.ProjectID, Name: m.Name, Description: m.Description,
		Lead: biz.NamedReference{ID: valueOf(m.LeadID), Name: valueOf(row.LeadName)}, Status: m.Status, StartDate: valueOf(m.StartDate), DueDate: valueOf(m.DueDate),
		ArchivedAt: m.ArchivedAt, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt}
}

// WithModuleReader implements biz.ModuleRepo.
func (s *Store) WithModuleReader(ctx context.Context, fn func(biz.ModuleReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithModuleTransaction runs fn in a transaction covering the modules of a project and their
// work items.
func (s *Store) WithModuleTransaction(ctx context.Context, fn func(biz.ModuleWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Modules implements biz.ModuleReader.
func (s *Store) Modules(ctx context.Context, workspaceID, projectID string, archived bool) ([]biz.Module, error) {
	return findModules(s.db.WithContext(ctx), "modules.workspace_id = ? AND modules.project_id = ? AND (modules.archived_at IS NOT NULL) = ?", workspaceID, projectID, archived)
}

// Module implements biz.ModuleReader.
func (s *Store) Module(ctx context.Context, workspaceID, projectID, id string) (biz.Module, error) {
	found, err := findModules(s.db.WithContext(ctx), "modules.workspace_id = ? AND modules.project_id = ? AND modules.id = ?", workspaceID, projectID, id)
	if err != nil {
		return biz.Module{}, err
	}
	if len(found) == 0 {
		return biz.Module{}, biz.NotFound
	}
	return found[0], nil
}

// findModules returns the modules for which the condition on "modules" holds, by name.
func findModules(db *gorm.DB, condition string, args ...any) ([]biz.Module, error) {
	var rows []ledModule
	err := db.Table("modules").
		Select(`modules.id, modules.workspace_id, modules.project_id, modules.name, modules.description, modules.lead_id, modules.status, modules.archived_at, modules.created_at, modules.updated_at,
			to_char(modules.start_date, 'YYYY-MM-DD') AS start_date, to_char(modules.due_date, 'YYYY-MM-DD') AS due_date, users.name AS lead_name`).
		Joins("LEFT JOIN users ON users.id = modules.lead_id").Where(condition, args...).Order("modules.name, modules.id").Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	modules, ids, index := make([]biz.Module, len(rows)), make([]string, len(rows)), make(map[string]int, len(rows))
	for i, row := range rows {
		modules[i], ids[i], index[row.Module.ID] = row.entity(), row.Module.ID, i
	}
	fresh := db.Session(&gorm.Session{NewDB: true})
	var members []struct{ ModuleID, UserID, Name string }
	err = fresh.Table("module_members").Select("module_members.module_id, users.id AS user_id, users.name").
		Joins("JOIN users ON users.id = module_members.user_id").Where("module_members.module_id = ANY(?::uuid[])", anyOf(ids)).Order("users.name, users.id").Scan(&members).Error
	if err != nil {
		return nil, err
	}
	for _, member := range members {
		m := &modules[index[member.ModuleID]]
		m.Members = append(m.Members, biz.NamedReference{ID: member.UserID, Name: member.Name})
	}
	var links []moduleLink
	if err := fresh.Where("module_id = ANY(?::uuid[])", anyOf(ids)).Order("module_id, position").Find(&links).Error; err != nil {
		return nil, err
	}
	for _, l := range links {
		m := &modules[index[l.ModuleID]]
		m.Links = append(m.Links, biz.ModuleLink{Title: l.Title, URL: l.URL})
	}
	return modules, nil
}

func (w workspaceWriter) Modules(ctx context.Context, workspaceID, projectID string, archived bool) ([]biz.Module, error) {
	return (&Store{db: w.tx}).Modules(ctx, workspaceID, projectID, archived)
}

func (w workspaceWriter) Module(ctx context.Context, workspaceID, projectID, id string) (biz.Module, error) {
	return (&Store{db: w.tx}).Module(ctx, workspaceID, projectID, id)
}

func (w workspaceWriter) InsertModule(ctx context.Context, m biz.Module) error {
	err := w.tx.WithContext(ctx).Create(&module{ID: m.ID, WorkspaceID: m.WorkspaceID, ProjectID: m.ProjectID, Name: m.Name, Description: m.Description,
		LeadID: nullable(m.Lead.ID), Status: m.Status, StartDate: nullable(m.StartDate), DueDate: nullable(m.DueDate)}).Error
	if err != nil {
		return err
	}
	return w.insertModuleLists(ctx, m)
}

func (w workspaceWriter) UpdateModule(ctx context.Context, m biz.Module) error {
	err := w.changeModule(ctx, m, map[string]any{"name": m.Name, "description": m.Description, "lead_id": nullable(m.Lead.ID), "status": m.Status,
		"start_date": nullable(m.StartDate), "due_date": nullable(m.DueDate)})
	if err != nil {
		return err
	}
	for _, list := range []any{&moduleMember{}, &moduleLink{}} {
		if err := w.tx.WithContext(ctx).Where("workspace_id = ? AND module_id = ?", m.WorkspaceID, m.ID).Delete(list).Error; err != nil {
			return err
		}
	}
	return w.insertModuleLists(ctx, m)
}

// insertModuleLists stores the members and links of m, which has none of them yet.
func (w workspaceWriter) insertModuleLists(ctx context.Context, m biz.Module) error {
	tx := w.tx.WithContext(ctx)
	if len(m.Members) > 0 {
		members := make([]moduleMember, len(m.Members))
		for i, member := range m.Members {
			members[i] = moduleMember{WorkspaceID: m.WorkspaceID, ModuleID: m.ID, UserID: member.ID}
		}
		if err := tx.Create(&members).Error; err != nil {
			return err
		}
	}
	if len(m.Links) == 0 {
		return nil
	}
	links := make([]moduleLink, len(m.Links))
	for i, l := range m.Links {
		links[i] = moduleLink{WorkspaceID: m.WorkspaceID, ModuleID: m.ID, Position: i, Title: l.Title, URL: l.URL}
	}
	return tx.Create(&links).Error
}

func (w workspaceWriter) ArchiveModule(ctx context.Context, m biz.Module, since *time.Time) error {
	return w.changeModule(ctx, m, map[string]any{"archived_at": since})
}

// changeModule stores the columns in changes and makes updated_at later.
func (w workspaceWriter) changeModule(ctx context.Context, m biz.Module, changes map[string]any) error {
	changes["updated_at"] = nextUpdate()
	return w.tx.WithContext(ctx).Model(&module{}).Where("workspace_id = ? AND id = ?", m.WorkspaceID, m.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteModule(ctx context.Context, m biz.Module) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", m.WorkspaceID, m.ID).Delete(&module{}).Error
}
