package data

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type deletion struct {
	ID, WorkspaceID, ProjectID string
	ResourceKind               biz.TrashKind
	ResourceID                 string
	DeletedBy                  *string
	DeletedAt                  time.Time
}

// trashedResource is a deletion with what it deleted.
type trashedResource struct {
	Deletion                deletion `gorm:"embedded"`
	Name, ProjectName       string
	ParentID, DeletedByName *string
}

func (row trashedResource) entity() biz.TrashedResource {
	d := row.Deletion
	return biz.TrashedResource{Deletion: biz.Deletion{ID: d.ID, WorkspaceID: d.WorkspaceID, ProjectID: d.ProjectID, Kind: d.ResourceKind,
		ResourceID: d.ResourceID, DeletedBy: valueOf(d.DeletedBy), DeletedAt: d.DeletedAt},
		Name: row.Name, ParentID: valueOf(row.ParentID), ProjectName: row.ProjectName, DeletedByName: valueOf(row.DeletedByName)}
}

// trashedResources selects the deletions of the workspace as trashedResource holds
// them.
func trashedResources(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("deletions").
		Select("deletions.*, projects.name AS project_name, COALESCE(project_nodes.name, projects.name) AS name, project_nodes.parent_id, users.name AS deleted_by_name").
		Joins("JOIN projects ON projects.id = deletions.project_id").
		Joins("LEFT JOIN project_nodes ON project_nodes.id = deletions.resource_id").
		Joins("LEFT JOIN users ON users.id = deletions.deleted_by").
		Where("deletions.workspace_id = ?", workspaceID)
}

// WithTrashSnapshot implements biz.TrashRepo.
func (s *Store) WithTrashSnapshot(ctx context.Context, fn func(biz.TrashSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithTrashTransaction runs fn in a transaction covering the projects of a
// workspace, their trees, the Trash and the access to them.
func (s *Store) WithTrashTransaction(ctx context.Context, fn func(biz.TrashWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// TrashedResources implements biz.TrashSnapshot.
func (s *Store) TrashedResources(ctx context.Context, workspaceID string) ([]biz.TrashedResource, error) {
	var rows []trashedResource
	if err := trashedResources(s.db.WithContext(ctx), workspaceID).Order("deletions.deleted_at DESC, deletions.id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	resources := make([]biz.TrashedResource, len(rows))
	for i, row := range rows {
		resources[i] = row.entity()
	}
	return resources, nil
}

// TrashRetention implements biz.TrashSnapshot.
func (s *Store) TrashRetention(ctx context.Context, workspaceID string) (int, error) {
	var days int
	err := s.db.WithContext(ctx).Table("workspaces").Select("trash_retention_days").Where("id = ?", workspaceID).Take(&days).Error
	return days, err
}

// ExpiredDeletions implements biz.ExpiredDeletionReader. A day has 24 hours here, as
// in biz, whatever the time zone of the database does.
func (s *Store) ExpiredDeletions(ctx context.Context, now time.Time, after string, limit int) ([]string, error) {
	query := s.db.WithContext(ctx).Table("deletions").Joins("JOIN workspaces ON workspaces.id = deletions.workspace_id").
		Where("deletions.deleted_at <= ?::timestamptz - make_interval(hours => workspaces.trash_retention_days * 24)", now)
	if after != "" {
		query = query.Where("deletions.id > ?", after)
	}
	var ids []string
	err := query.Order("deletions.id").Limit(limit).Pluck("deletions.id", &ids).Error
	return ids, err
}

func (w workspaceWriter) TrashRetention(ctx context.Context, workspaceID string) (int, error) {
	return (&Store{db: w.tx}).TrashRetention(ctx, workspaceID)
}

func (w workspaceWriter) SetTrashRetention(ctx context.Context, workspaceID string, days int) error {
	return w.tx.WithContext(ctx).Table("workspaces").Where("id = ?", workspaceID).UpdateColumn("trash_retention_days", days).Error
}

func (w workspaceWriter) TrashedResource(ctx context.Context, workspaceID, id string) (biz.TrashedResource, error) {
	var row trashedResource
	err := trashedResources(w.tx.WithContext(ctx), workspaceID).Where("deletions.id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.TrashedResource{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) DeletionWorkspace(ctx context.Context, id string) (string, error) {
	var row deletion
	err := w.tx.WithContext(ctx).Select("workspace_id").Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", biz.NotFound
	}
	return row.WorkspaceID, err
}

func (w workspaceWriter) LockWorkspaceForCleanup(ctx context.Context, id string) error {
	return w.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ?", id).Take(&workspace{}).Error
}

func (w workspaceWriter) PeopleAround(ctx context.Context, workspaceID, id string) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Raw(`WITH project AS (
			SELECT id FROM projects WHERE workspace_id = @workspace AND id = @id
			UNION SELECT project_id FROM project_nodes WHERE workspace_id = @workspace AND id = @id
			UNION SELECT project_id FROM deletions WHERE workspace_id = @workspace AND id = @id
			UNION SELECT id FROM projects WHERE workspace_id = @workspace AND workflow_id = @id
			UNION SELECT project_id FROM project_nodes WHERE workspace_id = @workspace AND workflow_id = @id
		), items AS (
			SELECT id, created_by FROM work_items WHERE project_id IN (SELECT id FROM project)
			UNION SELECT id, created_by FROM work_items WHERE workspace_id = @workspace AND id = @id
		), people AS (
			SELECT unnest(ARRAY[lead_id, default_assignee_id, created_by]) AS id FROM projects WHERE id IN (SELECT id FROM project)
			UNION SELECT created_by FROM project_nodes WHERE project_id IN (SELECT id FROM project)
			UNION SELECT deleted_by FROM deletions WHERE project_id IN (SELECT id FROM project)
			UNION SELECT user_id FROM user_roles WHERE scope_id IN (
				SELECT id FROM project UNION SELECT id FROM project_nodes WHERE project_id IN (SELECT id FROM project))
			UNION SELECT created_by FROM items
			UNION SELECT user_id FROM work_item_assignees WHERE item_id IN (SELECT id FROM items)
			UNION SELECT user_id FROM work_item_field_values WHERE item_id IN (SELECT id FROM items)
			-- A new work item gets the defaults.
			UNION SELECT entry.id::uuid FROM field_activations
				JOIN custom_fields ON custom_fields.id = field_activations.field_id AND custom_fields.type IN ('user', 'users')
				CROSS JOIN jsonb_array_elements_text(CASE jsonb_typeof(default_value) WHEN 'array' THEN default_value ELSE jsonb_build_array(default_value) END) AS entry(id)
				WHERE field_activations.project_id IN (SELECT id FROM project) AND default_value IS NOT NULL
			-- Only a purge touches the history that is there.
			UNION SELECT actor_id FROM work_item_activities WHERE item_id IN (SELECT id FROM items)
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
		)
		SELECT id FROM people WHERE id IS NOT NULL`, map[string]any{"workspace": workspaceID, "id": id}).Scan(&ids).Error
	return ids, err
}

// contents returns the IDs of the folders and lists that d deletes, the resource
// itself included unless it is a project. With all it includes what is in the Trash
// because of another deletion.
func contents(tx *gorm.DB, d biz.Deletion, all bool) ([]string, error) {
	args := map[string]any{"project": d.ProjectID, "resource": d.ResourceID, "all": all}
	var ids []string
	if d.Kind == biz.TrashedProject {
		err := tx.Raw("SELECT id FROM project_nodes WHERE project_id = @project AND (@all OR deletion_id IS NULL)", args).Scan(&ids).Error
		return ids, err
	}
	err := tx.Raw(`WITH RECURSIVE branch AS (
			SELECT id FROM project_nodes WHERE project_id = @project AND id = @resource
			UNION
			SELECT below.id FROM project_nodes AS below JOIN branch ON below.parent_id = branch.id
			WHERE below.project_id = @project AND (@all OR below.deletion_id IS NULL)
		)
		SELECT id FROM branch`, args).Scan(&ids).Error
	return ids, err
}

// anyOf writes ids as one parameter for ?::uuid[], mostly in ANY. It also writes
// pairs of IDs for ?::text[], but escapes nothing. A branch can
// have more nodes than a statement may have parameters.
func anyOf(ids []string) string { return "{" + strings.Join(ids, ",") + "}" }

func (w workspaceWriter) Trash(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	nodes, err := contents(tx, d, false)
	if err != nil {
		return err
	}
	row := deletion{ID: d.ID, WorkspaceID: d.WorkspaceID, ProjectID: d.ProjectID, ResourceKind: d.Kind, ResourceID: d.ResourceID,
		DeletedBy: nullable(d.DeletedBy), DeletedAt: d.DeletedAt}
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	if d.Kind == biz.TrashedProject {
		if err := tx.Exec("UPDATE projects SET deletion_id = ? WHERE id = ?", d.ID, d.ProjectID).Error; err != nil {
			return err
		}
	}
	if err := tx.Exec("UPDATE project_nodes SET deletion_id = ? WHERE id = ANY(?::uuid[])", d.ID, anyOf(nodes)).Error; err != nil {
		return err
	}
	// What went to the Trash before keeps its own deletion.
	if err := tx.Exec("UPDATE work_items SET deletion_id = ? WHERE project_id = ? AND list_id = ANY(?::uuid[]) AND deletion_id IS NULL", d.ID, d.ProjectID, anyOf(nodes)).Error; err != nil {
		return err
	}
	return tx.Exec("UPDATE access_scopes SET trashed = true WHERE workspace_id = ? AND id = ANY(?::uuid[])", d.WorkspaceID, anyOf(append(nodes, d.ResourceID))).Error
}

func (w workspaceWriter) Untrash(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	err := tx.Exec(`UPDATE access_scopes SET trashed = false WHERE workspace_id = ? AND id IN (
		SELECT id FROM projects WHERE deletion_id = ? UNION ALL SELECT id FROM project_nodes WHERE deletion_id = ?)`, d.WorkspaceID, d.ID, d.ID).Error
	if err != nil {
		return err
	}
	// What was deleted has a new revision, and what is in it did not change itself.
	for _, table := range []string{"projects", "project_nodes"} {
		if err := tx.Table(table).Where("deletion_id = ? AND id = ?", d.ID, d.ResourceID).UpdateColumn("updated_at", nextUpdate()).Error; err != nil {
			return err
		}
		if err := tx.Table(table).Where("deletion_id = ?", d.ID).UpdateColumn("deletion_id", nil).Error; err != nil {
			return err
		}
	}
	if err := tx.Model(&workItem{}).Where("deletion_id = ?", d.ID).UpdateColumn("deletion_id", nil).Error; err != nil {
		return err
	}
	return tx.Where("id = ?", d.ID).Delete(&deletion{}).Error
}

// EndParents implements biz.TrashWriter.
func (w workspaceWriter) EndParents(ctx context.Context, d biz.Deletion, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	tx := w.tx.WithContext(ctx)
	nodes, err := contents(tx, d, true)
	if err != nil {
		return nil, err
	}
	return endParents(tx, `child.project_id = @project AND parent.list_id = ANY(CAST(@lists AS uuid[])) AND child.list_id <> ALL(CAST(@lists AS uuid[]))`,
		map[string]any{"project": d.ProjectID, "lists": anyOf(nodes)}, d.WorkspaceID, actorID, at)
}

// endParents makes the work items top-level for which the condition on "child" and "parent"
// holds. One statement frees them and tells their history, so nothing can be in between.
func endParents(tx *gorm.DB, condition string, args map[string]any, workspaceID, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	maps.Copy(args, map[string]any{"keyed": keyedWorkItems(tx), "workspace": workspaceID, "at": at,
		"kind": biz.ItemParentChanged, "actor": nullable(actorID), "field": biz.ParentField})
	var recorded []biz.RecordedActivity
	err := tx.Raw(`WITH freed AS (
			SELECT child.id, gone.id AS parent_id, gone.key, gone.title FROM work_items AS child
			JOIN work_items AS parent ON parent.id = child.parent_id
			JOIN (@keyed) AS gone ON gone.id = parent.id
			WHERE child.workspace_id = @workspace AND `+condition+`
		), changed AS (
			UPDATE work_items SET parent_id = NULL, updated_at = GREATEST(CAST(@at AS timestamptz), updated_at + interval '1 microsecond')
			FROM freed WHERE work_items.id = freed.id
			RETURNING freed.*
		)
		INSERT INTO work_item_activities(id, workspace_id, item_id, kind, actor_id, at, fields, changes)
		SELECT gen_random_uuid(), CAST(@workspace AS uuid), id, @kind, CAST(@actor AS uuid), CAST(@at AS timestamptz), ARRAY[CAST(@field AS text)], jsonb_build_array(jsonb_build_object('field', CAST(@field AS text),
			'before', jsonb_build_object('id', parent_id, 'key', key, 'title', title), 'after', NULL))
		FROM changed
		RETURNING id, item_id`, args).Scan(&recorded).Error
	return recorded, err
}

// Purge deletes in the order in which the records refer to each other. The lists take
// their work items with them, and the scopes the project, the assignments and what
// invitations confer there. The keys of the work items stay, and so do the identifiers of a
// project that gave one.
func (w workspaceWriter) Purge(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	nodes, err := contents(tx, d, true)
	if err != nil {
		return err
	}
	resources := anyOf(append(nodes, d.ResourceID))
	if err := tx.Exec("DELETE FROM project_nodes WHERE id = ANY(?::uuid[])", resources).Error; err != nil {
		return err
	}
	if d.Kind == biz.TrashedProject {
		if err := tx.Exec("UPDATE projects SET deletion_id = NULL WHERE id = ?", d.ProjectID).Error; err != nil {
			return err
		}
	}
	if err := tx.Exec("DELETE FROM deletions WHERE project_id = ? AND resource_id = ANY(?::uuid[])", d.ProjectID, resources).Error; err != nil {
		return err
	}
	if err := tx.Exec("DELETE FROM access_scopes WHERE workspace_id = ? AND id = ANY(?::uuid[])", d.WorkspaceID, resources).Error; err != nil {
		return err
	}
	if d.Kind != biz.TrashedProject {
		return nil
	}
	return tx.Exec(`DELETE FROM project_identifiers WHERE workspace_id = ? AND project_id = ?
		AND NOT EXISTS (SELECT FROM work_item_keys WHERE work_item_keys.project_id = project_identifiers.project_id)`, d.WorkspaceID, d.ProjectID).Error
}
