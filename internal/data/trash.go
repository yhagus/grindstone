package data

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"gorm.io/gorm"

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
	Key                     *string
}

func (row trashedResource) entity() biz.TrashedResource {
	d := row.Deletion
	return biz.TrashedResource{Deletion: biz.Deletion{ID: d.ID, WorkspaceID: d.WorkspaceID, ProjectID: d.ProjectID, Kind: d.ResourceKind,
		ResourceID: d.ResourceID, DeletedBy: valueOf(d.DeletedBy), DeletedAt: d.DeletedAt},
		Name: row.Name, ParentID: valueOf(row.ParentID), ProjectName: row.ProjectName, DeletedByName: valueOf(row.DeletedByName), Key: valueOf(row.Key)}
}

// trashedResources selects the deletions of the workspace as trashedResource holds
// them. findTrashed completes them.
func trashedResources(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("deletions").
		Select("deletions.*, projects.name AS project_name, COALESCE(item.title, pages.title, project_nodes.name, projects.name) AS name, item.key, project_nodes.parent_id, users.name AS deleted_by_name").
		Joins("JOIN projects ON projects.id = deletions.project_id").
		Joins("LEFT JOIN project_nodes ON project_nodes.id = deletions.resource_id").
		Joins("LEFT JOIN (?) AS item ON item.id = deletions.resource_id", keyedWorkItems(db)).
		Joins("LEFT JOIN pages ON pages.id = deletions.resource_id").
		Joins("LEFT JOIN users ON users.id = deletions.deleted_by").
		Where("deletions.workspace_id = ?", workspaceID)
}

// findTrashed returns the deletions that query selects from trashedResources, with the work
// items or the page of each that has some of its own.
func findTrashed(db, query *gorm.DB) ([]biz.TrashedResource, error) {
	var rows []trashedResource
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}
	resources, index, ids := make([]biz.TrashedResource, len(rows)), map[string]int{}, []string{}
	var pageIDs []string
	for i, row := range rows {
		resources[i] = row.entity()
		if resources[i].Kind == biz.TrashedWorkItem {
			index[resources[i].ID], ids = i, append(ids, resources[i].ID)
		}
		if resources[i].Kind == biz.TrashedPage {
			pageIDs = append(pageIDs, resources[i].ResourceID)
		}
	}
	if len(pageIDs) > 0 {
		if err := addTrashedPages(db, resources, pageIDs); err != nil {
			return nil, err
		}
	}
	if len(ids) == 0 {
		return resources, nil
	}
	items, err := findPlacedWorkItems(db, "work_items.deletion_id = ANY(?::uuid[])", anyOf(ids))
	if err != nil {
		return nil, err
	}
	for _, i := range items {
		r := &resources[index[valueOf(i.DeletionID)]]
		r.Items = append(r.Items, biz.TrashedItem{ListTrashed: i.ListTrashed, Resource: i.resource()})
	}
	return resources, nil
}

// addTrashedPages completes the resources that are the pages with ids, all of one workspace.
func addTrashedPages(db *gorm.DB, resources []biz.TrashedResource, ids []string) error {
	pages, err := findPages(db, storedPages(db, resources[0].WorkspaceID).
		Where("pages.id = ANY(?::uuid[]) OR pages.id IN (SELECT parent_id FROM pages WHERE id = ANY(?::uuid[]))", anyOf(ids), anyOf(ids)))
	if err != nil {
		return err
	}
	byID := make(map[string]*biz.Page, len(pages))
	for i := range pages {
		byID[pages[i].ID] = &pages[i]
	}
	for i := range resources {
		if r := &resources[i]; r.Kind == biz.TrashedPage {
			r.Page = byID[r.ResourceID]
			r.PageAbove = byID[r.Page.ParentID]
		}
	}
	return nil
}

// placedWorkItem is what decides about access to a work item, without what it shows.
type placedWorkItem struct {
	ID, ScopeID           string
	DeletionID, CreatedBy *string
	// Assignees are IDs, separated by commas.
	Assignees   string
	ListTrashed bool
	ArchivedAt  *time.Time
}

func (row placedWorkItem) resource() biz.Resource {
	return biz.Resource{Kind: biz.WorkItemResource, ID: row.ID, ScopeID: row.ScopeID, CreatorID: valueOf(row.CreatedBy), AssigneeIDs: strings.Split(row.Assignees, ",")}
}

// findPlacedWorkItems returns the work items for which the condition on "work_items" holds,
// those in the Trash included, in the order of their creation.
func findPlacedWorkItems(db *gorm.DB, condition string, args ...any) ([]placedWorkItem, error) {
	var rows []placedWorkItem
	err := db.Table("work_items").
		Select(`work_items.id, work_items.deletion_id, COALESCE(project_nodes.parent_id, project_nodes.project_id) AS scope_id, work_items.created_by, work_items.archived_at,
			ARRAY_TO_STRING(ARRAY(SELECT user_id FROM work_item_assignees WHERE item_id = work_items.id), ',') AS assignees, project_nodes.deletion_id IS NOT NULL AS list_trashed`).
		Joins("JOIN project_nodes ON project_nodes.id = work_items.list_id").Where(condition, args...).Order("work_items.id").Scan(&rows).Error
	return rows, err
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
	db := s.db.WithContext(ctx)
	return findTrashed(db, trashedResources(db, workspaceID).Order("deletions.deleted_at DESC, deletions.id DESC"))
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
	tx := w.tx.WithContext(ctx)
	found, err := findTrashed(tx, trashedResources(tx, workspaceID).Where("deletions.id = ?", id))
	if err != nil {
		return biz.TrashedResource{}, err
	}
	if len(found) == 0 {
		return biz.TrashedResource{}, biz.NotFound
	}
	return found[0], nil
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
	found, err := lockWorkspace(w.tx.WithContext(ctx), id)
	if err == nil && !found {
		return gorm.ErrRecordNotFound
	}
	return err
}

func (w workspaceWriter) PeopleAround(ctx context.Context, workspaceID, id string) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Raw(`WITH project AS (
			SELECT id FROM projects WHERE workspace_id = @workspace AND id = @id
			UNION SELECT project_id FROM project_nodes WHERE workspace_id = @workspace AND id = @id
			UNION SELECT project_id FROM deletions WHERE workspace_id = @workspace AND id = @id
			UNION SELECT project_id FROM pages WHERE workspace_id = @workspace AND id = @id
			UNION SELECT id FROM projects WHERE workspace_id = @workspace AND workflow_id = @id
			UNION SELECT project_id FROM project_nodes WHERE workspace_id = @workspace AND workflow_id = @id
		), items AS (
			SELECT id, created_by FROM work_items WHERE project_id IN (SELECT id FROM project)
			UNION SELECT id, created_by FROM work_items WHERE workspace_id = @workspace AND id = @id
		), project_cycles AS (
			SELECT id, owner_id FROM cycles WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project)
		), people AS (
			SELECT unnest(ARRAY[lead_id, default_assignee_id, created_by]) AS id FROM projects WHERE id IN (SELECT id FROM project)
			UNION SELECT created_by FROM project_nodes WHERE project_id IN (SELECT id FROM project)
			UNION SELECT deleted_by FROM deletions WHERE project_id IN (SELECT id FROM project)
			UNION SELECT user_id FROM user_roles WHERE scope_id IN (
				SELECT id FROM project UNION SELECT id FROM project_nodes WHERE project_id IN (SELECT id FROM project))
			UNION SELECT owner_id FROM pages WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project)
			UNION SELECT user_id FROM page_people WHERE page_id IN (SELECT id FROM pages WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project))
			UNION SELECT created_by FROM items
			UNION SELECT user_id FROM work_item_assignees WHERE item_id IN (SELECT id FROM items)
			UNION SELECT user_id FROM work_item_field_values WHERE item_id IN (SELECT id FROM items)
			-- A change can pause the running timers.
			UNION SELECT user_id FROM time_entries WHERE state = 'running' AND item_id IN (SELECT id FROM items)
			UNION SELECT owner_id FROM project_cycles
			UNION SELECT lead_id FROM modules WHERE project_id IN (SELECT id FROM project)
			UNION SELECT user_id FROM module_members WHERE module_id IN (SELECT id FROM modules WHERE project_id IN (SELECT id FROM project))
			-- Each of the two finds its rows by an index, which one condition with OR would not.
			UNION SELECT unnest(ARRAY[added_by, removed_by]) FROM cycle_memberships WHERE workspace_id = @workspace AND item_id IN (SELECT id FROM items)
			UNION SELECT unnest(ARRAY[added_by, removed_by]) FROM cycle_memberships WHERE workspace_id = @workspace AND cycle_id IN (SELECT id FROM project_cycles)
			-- A new work item gets the defaults.
			UNION SELECT entry.id::uuid FROM field_activations
				JOIN custom_fields ON custom_fields.id = field_activations.field_id AND custom_fields.type IN ('user', 'users')
				CROSS JOIN jsonb_array_elements_text(CASE jsonb_typeof(default_value) WHEN 'array' THEN default_value ELSE jsonb_build_array(default_value) END) AS entry(id)
				WHERE field_activations.project_id IN (SELECT id FROM project) AND default_value IS NOT NULL
			-- Only a purge touches the history, the comments, the recorded time, the subscriptions, the reminders, the notifications, the runs of rules, the approvals, the edits, files and publications of pages, the files of their templates, the visits, the views, the schedules, the publications of intake forms and the intake requests that are there.
			UNION SELECT actor_id FROM work_item_activities WHERE item_id IN (SELECT id FROM items)
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT initiator_id FROM automation_runs WHERE workspace_id = @workspace AND item_id IN (SELECT id FROM items)
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT unnest(ARRAY[request.requester_id, submission.submitted_by, decision.reviewer_id]) FROM approval_requests AS request
				JOIN approval_submissions AS submission ON submission.request_id = request.id
				LEFT JOIN approval_decisions AS decision ON decision.request_id = request.id AND decision.submission = submission.number
				WHERE request.workspace_id = @workspace AND request.item_id IN (SELECT id FROM items) AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT concerned.user_id FROM (
					SELECT unnest(ARRAY[author_id, resolved_by]) AS user_id, COALESCE(item_id, page_id) AS subject_id FROM work_item_comments WHERE workspace_id = @workspace
					UNION ALL SELECT comment_reactions.user_id, COALESCE(item_id, page_id) FROM comment_reactions JOIN work_item_comments ON work_item_comments.id = comment_id WHERE workspace_id = @workspace
					UNION ALL SELECT unnest(ARRAY[assignee_id, assigned_by]), COALESCE(item_id, page_id) FROM comment_assignments WHERE workspace_id = @workspace
					UNION ALL SELECT user_id, item_id FROM time_entries WHERE workspace_id = @workspace
				) AS concerned
				WHERE concerned.subject_id IN (SELECT id FROM items UNION ALL SELECT id FROM pages WHERE project_id IN (SELECT id FROM project)) AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT concerned.user_id FROM (
					SELECT user_id, item_id AS subject_id FROM work_item_subscriptions WHERE workspace_id = @workspace
					UNION ALL SELECT user_id, page_id FROM page_subscriptions WHERE workspace_id = @workspace
					UNION ALL SELECT user_id, COALESCE(item_id, page_id) FROM reminders WHERE workspace_id = @workspace
					UNION ALL SELECT unnest(ARRAY[user_id, actor_id]), COALESCE(item_id, page_id, request_id) FROM notifications WHERE workspace_id = @workspace
				) AS concerned
				WHERE concerned.subject_id IN (SELECT id FROM items UNION ALL SELECT id FROM pages WHERE project_id IN (SELECT id FROM project)
					UNION ALL SELECT id FROM intake_requests WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project)) AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT concerned.user_id FROM (
					SELECT user_id, page_id FROM page_clients
					UNION ALL SELECT created_by, page_id FROM page_attachments WHERE workspace_id = @workspace
					UNION ALL SELECT unnest(ARRAY[published_by, withdrawn_by]), page_id FROM publications WHERE workspace_id = @workspace
				) AS concerned
				WHERE concerned.page_id IN (SELECT id FROM pages WHERE project_id IN (SELECT id FROM project)) AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT created_by FROM page_template_attachments WHERE template_id IN (
					SELECT id FROM page_templates WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project))
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT user_id FROM page_visits WHERE workspace_id = @workspace AND page_id IN (SELECT id FROM pages WHERE project_id IN (SELECT id FROM project))
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
				AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT unnest(ARRAY[request.submitted_by, attachment.created_by]) FROM intake_requests AS request
				LEFT JOIN intake_request_attachments AS attachment ON attachment.request_id = request.id
				-- One of another project loses what it repeats or became.
				WHERE request.workspace_id = @workspace AND (request.project_id IN (SELECT id FROM project) OR request.work_item_id IN (SELECT id FROM items) OR request.duplicate_item_id IN (SELECT id FROM items)
					OR request.duplicate_request_id IN (SELECT id FROM intake_requests WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project))) AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT concerned.user_id FROM (
					SELECT author_id AS user_id, request_id FROM intake_request_messages WHERE workspace_id = @workspace
					UNION ALL SELECT actor_id, request_id FROM intake_request_events WHERE workspace_id = @workspace
				) AS concerned
				WHERE concerned.request_id IN (SELECT id FROM intake_requests WHERE workspace_id = @workspace AND project_id IN (SELECT id FROM project)) AND EXISTS (SELECT FROM deletions WHERE workspace_id = @workspace AND id = @id)
			UNION SELECT concerned.id FROM (
					SELECT owner_id AS id, project_id, node_id FROM saved_views WHERE workspace_id = @workspace
					UNION ALL SELECT unnest(ARRAY[published_by, withdrawn_by]), project_id, node_id FROM publications
						JOIN saved_views AS view ON view.id = publications.view_id WHERE publications.workspace_id = @workspace
					UNION ALL SELECT unnest(ARRAY[published_by, withdrawn_by]), project_id, NULL FROM publications
						JOIN intake_forms AS form ON form.id = publications.form_id WHERE publications.workspace_id = @workspace
					UNION ALL SELECT user_id, project_id, node_id FROM saved_view_orders WHERE workspace_id = @workspace
				) AS concerned
				WHERE (concerned.project_id IN (SELECT id FROM project) OR concerned.node_id IN (SELECT id FROM project_nodes WHERE project_id IN (SELECT id FROM project)))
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

// newDeletionRow returns d as the database stores it.
func newDeletionRow(d biz.Deletion) deletion {
	return deletion{ID: d.ID, WorkspaceID: d.WorkspaceID, ProjectID: d.ProjectID, ResourceKind: d.Kind, ResourceID: d.ResourceID,
		DeletedBy: nullable(d.DeletedBy), DeletedAt: d.DeletedAt}
}

func (w workspaceWriter) TrashWorkItems(ctx context.Context, d biz.Deletion, ids []string) ([]biz.RecordedActivity, error) {
	tx, row := w.tx.WithContext(ctx), newDeletionRow(d)
	if err := tx.Create(&row).Error; err != nil {
		return nil, err
	}
	if err := noteItemsShowing(tx, d.WorkspaceID, ids...); err != nil {
		return nil, err
	}
	if err := pauseTimers(tx, onItems, map[string]any{"ids": anyOf(ids)}); err != nil {
		return nil, err
	}
	return markWorkItems(tx, biz.ItemDeleted, "deletion_id = @deletion", "id = ANY(CAST(@ids AS uuid[]))",
		map[string]any{"deletion": d.ID, "ids": anyOf(ids)}, d.WorkspaceID, d.DeletedBy, d.DeletedAt)
}

func (w workspaceWriter) UntrashWorkItems(ctx context.Context, d biz.Deletion, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	tx := w.tx.WithContext(ctx)
	recorded, err := markWorkItems(tx, biz.ItemRestored, "deletion_id = NULL", "deletion_id = @deletion", map[string]any{"deletion": d.ID}, d.WorkspaceID, actorID, at)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(recorded))
	for i, a := range recorded {
		ids[i] = a.ItemID
	}
	if err := noteItemsShowing(tx, d.WorkspaceID, ids...); err != nil {
		return nil, err
	}
	return recorded, tx.Where("id = ?", d.ID).Delete(&deletion{}).Error
}

func (w workspaceWriter) Trash(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	nodes, err := contents(tx, d, false)
	if err != nil {
		return err
	}
	row := newDeletionRow(d)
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
	if err := pauseTimers(tx, "entry.item_id IN (SELECT id FROM work_items WHERE deletion_id = @deletion)", map[string]any{"deletion": d.ID}); err != nil {
		return err
	}
	scopes := anyOf(append(nodes, d.ResourceID))
	if err := tx.Exec("UPDATE pages SET deletion_id = ? WHERE workspace_id = ? AND scope_id = ANY(?::uuid[]) AND deletion_id IS NULL", d.ID, d.WorkspaceID, scopes).Error; err != nil {
		return err
	}
	return tx.Exec("UPDATE access_scopes SET trashed = true WHERE workspace_id = ? AND id = ANY(?::uuid[])", d.WorkspaceID, scopes).Error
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
	if err := tx.Table("pages").Where("deletion_id = ?", d.ID).UpdateColumn("deletion_id", nil).Error; err != nil {
		return err
	}
	return tx.Where("id = ?", d.ID).Delete(&deletion{}).Error
}

// EndParents implements biz.TrashWriter.
func (w workspaceWriter) EndParents(ctx context.Context, d biz.Deletion, actorID string, at time.Time) ([]biz.RecordedActivity, error) {
	tx := w.tx.WithContext(ctx)
	if d.Kind == biz.TrashedWorkItem {
		return endParents(tx, "parent.deletion_id = @deletion AND child.deletion_id IS DISTINCT FROM @deletion", map[string]any{"deletion": d.ID}, d.WorkspaceID, actorID, at)
	}
	if d.Kind == biz.TrashedPage {
		return nil, nil
	}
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
	fields, changes := changedField("jsonb_build_object('id', parent_id, 'key', key, 'title', title)", "NULL")
	var recorded []biz.RecordedActivity
	err := tx.Raw(`WITH freed AS (
			SELECT child.id, gone.id AS parent_id, gone.key, gone.title FROM work_items AS child
			JOIN work_items AS parent ON parent.id = child.parent_id
			JOIN (@keyed) AS gone ON gone.id = parent.id
			WHERE child.workspace_id = @workspace AND `+condition+`
		), changed AS (
			UPDATE work_items SET parent_id = NULL, `+laterUpdate+`
			FROM freed WHERE work_items.id = freed.id
			RETURNING freed.*
		)`+insertActivities("changed", fields, changes), args).Scan(&recorded).Error
	noteActivities(tx, recorded, workspaceID, biz.ItemParentChanged)
	return recorded, err
}

// Purge deletes in the order in which the records refer to each other. The pages of the scopes go
// before their deletions. The lists take
// their work items with them, and the scopes the project, the assignments and what
// invitations confer there. The keys of the work items stay, and so do the identifiers of a
// project that gave one.
func (w workspaceWriter) Purge(ctx context.Context, d biz.Deletion) error {
	tx := w.tx.WithContext(ctx)
	if d.Kind == biz.TrashedWorkItem {
		var ids []string
		if err := tx.Model(&workItem{}).Where("deletion_id = ?", d.ID).Pluck("id", &ids).Error; err != nil {
			return err
		}
		if err := noteItemsBefore(ctx, tx, ids...); err != nil {
			return err
		}
		if err := noteItemsShowing(tx, d.WorkspaceID, ids...); err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM work_items WHERE deletion_id = ?", d.ID).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", d.ID).Delete(&deletion{}).Error
	}
	if d.Kind == biz.TrashedPage {
		return purgePage(tx, d)
	}
	nodes, err := contents(tx, d, true)
	if err != nil {
		return err
	}
	var pages []string
	if err := tx.Raw("DELETE FROM pages WHERE workspace_id = ? AND scope_id = ANY(?::uuid[]) RETURNING id", d.WorkspaceID, anyOf(append(nodes, d.ResourceID))).Scan(&pages).Error; err != nil {
		return err
	}
	resources := anyOf(append(append(nodes, d.ResourceID), pages...))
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
	if err := splitDeletions(tx, d.ProjectID); err != nil {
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

// splitDeletions repairs the deletions of work items in the project after a purge of lists.
// What is left of one whose own work item is gone gets a deletion for each work item without
// a parent there, as old as the former one. A deletion without any work item ends.
func splitDeletions(tx *gorm.DB, projectID string) error {
	err := tx.Exec(`WITH RECURSIVE former AS (
			SELECT * FROM deletions WHERE project_id = @project AND resource_kind = @kind AND NOT EXISTS (SELECT FROM work_items WHERE id = resource_id)
		), top AS (
			SELECT work_items.id, work_items.deletion_id, gen_random_uuid() AS next_id FROM work_items JOIN former ON former.id = work_items.deletion_id
			LEFT JOIN work_items AS parent ON parent.id = work_items.parent_id AND parent.deletion_id = work_items.deletion_id
			WHERE parent.id IS NULL
		), branch AS (
			SELECT id, deletion_id, next_id FROM top
			UNION ALL
			SELECT child.id, child.deletion_id, branch.next_id FROM work_items AS child JOIN branch ON child.parent_id = branch.id AND child.deletion_id = branch.deletion_id
		), added AS (
			INSERT INTO deletions(id, workspace_id, project_id, resource_kind, resource_id, deleted_by, deleted_at)
			SELECT top.next_id, former.workspace_id, former.project_id, former.resource_kind, top.id, former.deleted_by, former.deleted_at
			FROM top JOIN former ON former.id = top.deletion_id
		)
		UPDATE work_items SET deletion_id = branch.next_id FROM branch WHERE work_items.id = branch.id`,
		map[string]any{"project": projectID, "kind": biz.TrashedWorkItem}).Error
	if err != nil {
		return err
	}
	return tx.Exec("DELETE FROM deletions WHERE project_id = ? AND resource_kind = ? AND NOT EXISTS (SELECT FROM work_items WHERE deletion_id = deletions.id)",
		projectID, biz.TrashedWorkItem).Error
}
