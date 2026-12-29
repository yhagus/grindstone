package data

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workItem struct {
	ID, WorkspaceID, ProjectID, ListID, StatusID, TypeID string
	PriorityID                                           *string
	Title, Description                                   string
	// The dates are written as YYYY-MM-DD.
	StartDate, DueDate *string
	ReviewLink         string
	ParentID           *string
	CreatedBy          *string
	ArchivedAt         *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type workItemAssignee struct {
	WorkspaceID, ItemID, UserID string
	IsPrimary                   bool
	// AssignedBy is nil when nobody knows, or once their account is deleted.
	AssignedBy *string
}

type workItemLabel struct{ WorkspaceID, ProjectID, ItemID, LabelID string }

type workItemKey struct {
	WorkspaceID, ProjectID string
	Number                 int
	ItemID                 *string
	IsCurrent              bool
}

// currentWorkItem is a work item with the names of what it refers to.
type currentWorkItem struct {
	Item                                            workItem `gorm:"embedded"`
	ScopeID, Key, StatusName, StatusColor, TypeName string
	PriorityName, CreatorName                       *string
	EstimationScaleID, EstimateID, EstimateLabel    *string
	Category                                        statusCategory `gorm:"embedded;embeddedPrefix:category_"`
	ParentKey, ParentTitle                          *string
	ParentTrashed                                   bool
}

func (row currentWorkItem) entity() biz.WorkItem {
	i := row.Item
	return biz.WorkItem{ID: i.ID, WorkspaceID: i.WorkspaceID, ProjectID: i.ProjectID, ListID: i.ListID, ScopeID: row.ScopeID, Key: row.Key, Title: i.Title,
		Status: biz.WorkflowStatus{ID: i.StatusID, Name: row.StatusName, Color: row.StatusColor, Effect: row.Category.entity().Effect()},
		Type:   biz.NamedReference{ID: i.TypeID, Name: row.TypeName}, Priority: biz.NamedReference{ID: valueOf(i.PriorityID), Name: valueOf(row.PriorityName)},
		EstimationScaleID: valueOf(row.EstimationScaleID), Estimate: biz.NamedReference{ID: valueOf(row.EstimateID), Name: valueOf(row.EstimateLabel)},
		Description: i.Description, StartDate: valueOf(i.StartDate), DueDate: valueOf(i.DueDate), ReviewLink: i.ReviewLink,
		Parent:     biz.ParentReference{ItemReference: biz.ItemReference{ID: valueOf(i.ParentID), Key: valueOf(row.ParentKey), Title: valueOf(row.ParentTitle)}, Trashed: row.ParentTrashed},
		CreatedBy:  biz.NamedReference{ID: valueOf(i.CreatedBy), Name: valueOf(row.CreatorName)},
		ArchivedAt: i.ArchivedAt, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt}
}

// placedWorkItems selects all work items with the scope that contains them.
const placedWorkItems = `SELECT work_items.*, COALESCE(project_nodes.parent_id, project_nodes.project_id) AS scope_id
	FROM work_items JOIN project_nodes ON project_nodes.id = work_items.list_id`

// storedWorkItems selects the work items of a workspace, except those in the Trash, as
// "record" with the scope that contains them. Everything that reads work items starts here,
// except the results of a closed cycle.
const storedWorkItems = "(" + placedWorkItems + " WHERE work_items.deletion_id IS NULL)"

// workItemAccess tells what decides who may view a work item.
var workItemAccess = RecordAccess{
	Table: storedWorkItems, View: biz.ViewWorkItem,
	Creator: "record.created_by", Assignees: "SELECT user_id FROM work_item_assignees WHERE item_id = record.id",
	List: "record.list_id",
}

// findWorkItems returns the work items for which the condition on "record" holds, the
// newest first. They have to be of one workspace.
func findWorkItems(db *gorm.DB, condition string, args ...any) ([]biz.WorkItem, error) {
	var rows []currentWorkItem
	err := db.Table(storedWorkItems+" AS record").
		Select(`record.id, record.workspace_id, record.project_id, record.list_id, record.scope_id, record.status_id, record.type_id, record.priority_id,
			record.title, record.description, record.review_link, record.parent_id, record.created_by, record.archived_at, record.created_at, record.updated_at,
			to_char(record.start_date, 'YYYY-MM-DD') AS start_date, to_char(record.due_date, 'YYYY-MM-DD') AS due_date,
			project_identifiers.identifier || '-' || work_item_keys.number AS key,
			workflow_statuses.name AS status_name, workflow_statuses.color AS status_color,
			status_categories.is_started AS category_is_started, status_categories.is_completed AS category_is_completed, status_categories.is_cancelled AS category_is_cancelled,
			work_item_types.name AS type_name, work_item_priorities.name AS priority_name, projects.estimation_scale_id,
			estimation_values.id AS estimate_id, estimation_values.label AS estimate_label, users.name AS creator_name,
			parent.key AS parent_key, parent.title AS parent_title, COALESCE(parent.trashed, false) AS parent_trashed`).
		Joins("JOIN work_item_keys ON work_item_keys.item_id = record.id AND work_item_keys.is_current").
		Joins("JOIN project_identifiers ON project_identifiers.project_id = record.project_id AND project_identifiers.is_current").
		Joins("JOIN workflow_statuses ON workflow_statuses.id = record.status_id").
		Joins("JOIN status_categories ON status_categories.id = workflow_statuses.category_id").
		Joins("JOIN work_item_types ON work_item_types.id = record.type_id").
		Joins("LEFT JOIN work_item_priorities ON work_item_priorities.id = record.priority_id").
		Joins("JOIN projects ON projects.id = record.project_id").
		Joins(joinEstimate("record.id")).
		Joins("LEFT JOIN users ON users.id = record.created_by").
		Joins("LEFT JOIN (?) AS parent ON parent.id = record.parent_id", keyedWorkItems(db)).
		Where(condition, args...).Order("record.id DESC").Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	items, ids, index := make([]biz.WorkItem, len(rows)), make([]string, len(rows)), make(map[string]int, len(rows))
	for i, row := range rows {
		items[i], ids[i], index[row.Item.ID] = row.entity(), row.Item.ID, i
	}
	fresh := db.Session(&gorm.Session{NewDB: true})
	var assignees []struct {
		ItemID, UserID, Name string
		IsPrimary            bool
	}
	err = fresh.Table("work_item_assignees").Select("work_item_assignees.item_id, users.id AS user_id, users.name, work_item_assignees.is_primary").
		Joins("JOIN users ON users.id = work_item_assignees.user_id").Where("work_item_assignees.item_id = ANY(?::uuid[])", anyOf(ids)).Order("users.name, users.id").Scan(&assignees).Error
	if err != nil {
		return nil, err
	}
	for _, a := range assignees {
		item := &items[index[a.ItemID]]
		item.Assignees = append(item.Assignees, biz.Assignee{NamedReference: biz.NamedReference{ID: a.UserID, Name: a.Name}, Primary: a.IsPrimary})
	}
	var labels []struct{ ItemID, LabelID, Name string }
	err = fresh.Table("work_item_labels").Select("work_item_labels.item_id, project_labels.id AS label_id, project_labels.name").
		Joins("JOIN project_labels ON project_labels.id = work_item_labels.label_id").Where("work_item_labels.item_id = ANY(?::uuid[])", anyOf(ids)).Order("project_labels.name, project_labels.id").Scan(&labels).Error
	if err != nil {
		return nil, err
	}
	for _, l := range labels {
		item := &items[index[l.ItemID]]
		item.Labels = append(item.Labels, biz.NamedReference{ID: l.LabelID, Name: l.Name})
	}
	cycles, err := findItemCycles(fresh, items[0].WorkspaceID, ids)
	if err != nil {
		return nil, err
	}
	for _, c := range cycles {
		item := &items[index[c.ItemID]]
		item.Cycles = append(item.Cycles, biz.ItemCycle{NamedReference: biz.NamedReference{ID: c.CycleID, Name: c.Name}, State: c.State})
	}
	modules, err := findItemModules(fresh, ids)
	if err != nil {
		return nil, err
	}
	for _, m := range modules {
		item := &items[index[m.ItemID]]
		item.Modules = append(item.Modules, biz.ItemModule{NamedReference: biz.NamedReference{ID: m.ModuleID, Name: m.Name}, Archived: m.IsArchived})
	}
	return items, nil
}

// takeWorkItem returns the only work item for which the condition holds, with its custom
// fields, or biz.NotFound.
func takeWorkItem(db *gorm.DB, condition string, args ...any) (biz.WorkItem, error) {
	found, err := findWorkItems(db, condition, args...)
	if err != nil {
		return biz.WorkItem{}, err
	}
	if len(found) == 0 {
		return biz.WorkItem{}, biz.NotFound
	}
	return found[0], fillCustomFields(db, found[:1], nil)
}

// WithWorkItemSnapshot implements biz.WorkItemRepo.
func (s *Store) WithWorkItemSnapshot(ctx context.Context, fn func(biz.WorkItemSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithWorkItemTransaction runs fn in a transaction covering the work items of a workspace.
func (s *Store) WithWorkItemTransaction(ctx context.Context, fn func(biz.WorkItemWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// WorkItem implements biz.WorkItemSnapshot.
func (s *Store) WorkItem(ctx context.Context, workspaceID, id string) (biz.WorkItem, error) {
	return takeWorkItem(s.db.WithContext(ctx), "record.workspace_id = ? AND record.id = ?", workspaceID, id)
}

// WorkItemAt implements biz.WorkItemSnapshot. The identifier can be a former one, of a
// project that is gone too.
func (s *Store) WorkItemAt(ctx context.Context, workspaceID, identifier string, number int) (biz.WorkItem, error) {
	return takeWorkItem(s.db.WithContext(ctx), `record.workspace_id = ? AND record.id = (SELECT given.item_id FROM work_item_keys AS given
		JOIN project_identifiers AS naming ON naming.project_id = given.project_id
		WHERE naming.workspace_id = ? AND naming.identifier = ? AND given.number = ?)`, workspaceID, workspaceID, identifier, number)
}

// likePattern finds text anywhere, whatever it contains.
func likePattern(text string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}

// accessTo returns workItemAccess for the work items that match.
func accessTo(matching biz.WorkItemFilter) RecordAccess {
	access := workItemAccess
	access.Where = "(record.archived_at IS NOT NULL) = @archived"
	access.Args = map[string]any{"archived": matching.Archived}
	if matching.ProjectID != "" {
		access.Where += " AND record.project_id = @project"
		access.Args["project"] = matching.ProjectID
	}
	if matching.FolderID != "" {
		access.Where += ` AND record.list_id IN (WITH RECURSIVE below AS (
				SELECT id, project_id FROM project_nodes WHERE id = @folder AND kind = 'folder'
				UNION ALL
				SELECT inner_node.id, inner_node.project_id FROM project_nodes AS inner_node
				JOIN below ON inner_node.project_id = below.project_id AND inner_node.parent_id = below.id
			) SELECT id FROM below)`
		access.Args["folder"] = matching.FolderID
	}
	if matching.ListID != "" {
		access.Where += " AND record.list_id = @list"
		access.Args["list"] = matching.ListID
	}
	if matching.Query != "" {
		access.Where += ` AND (record.title ILIKE @title OR EXISTS (SELECT FROM work_item_keys
			JOIN project_identifiers ON project_identifiers.project_id = work_item_keys.project_id
			WHERE work_item_keys.item_id = record.id AND project_identifiers.identifier || '-' || work_item_keys.number = @key ))`
		access.Args["title"], access.Args["key"] = likePattern(matching.Query), strings.ToUpper(matching.Query)
	}
	return access
}

// visibleWorkItems selects the work items that match and that the actor may view, as
// VisibleRecords does.
func visibleWorkItems(db *gorm.DB, actor biz.Actor, workspaceID string, matching biz.WorkItemFilter) *gorm.DB {
	return db.Table("(?) AS visible", VisibleRecords(db, actor, workspaceID, accessTo(matching))).Session(&gorm.Session{})
}

// VisibleWorkItems implements biz.WorkItemSnapshot.
func (s *Store) VisibleWorkItems(ctx context.Context, actor biz.Actor, workspaceID string, matching biz.WorkItemFilter, offset, limit int) ([]biz.WorkItem, int, error) {
	db := s.db.WithContext(ctx)
	return pageOfWorkItems(db, visibleWorkItems(db, actor, workspaceID, matching), offset, limit)
}

// pageOfWorkItems returns limit of the work items that visible selects as "visible" after
// offset, the newest first, and how many there are. visible is a new session.
func pageOfWorkItems(db, visible *gorm.DB, offset, limit int) ([]biz.WorkItem, int, error) {
	var count int64
	if err := visible.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	// IDs are UUIDv7, so they sort in the order of creation.
	var ids []string
	if err := visible.Order("visible.id DESC").Limit(limit).Offset(offset).Pluck("visible.id", &ids).Error; err != nil || len(ids) == 0 {
		return nil, int(count), err
	}
	items, err := findWorkItems(db, "record.id = ANY(?::uuid[])", anyOf(ids))
	return items, int(count), err
}

// CountVisibleWorkItems implements biz.ProjectSnapshot.
func (s *Store) CountVisibleWorkItems(ctx context.Context, actor biz.Actor, workspaceID, projectID string) (int, error) {
	var count int64
	err := visibleWorkItems(s.db.WithContext(ctx), actor, workspaceID, biz.WorkItemFilter{ProjectID: projectID}).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) StaffMembers(ctx context.Context, workspaceID, query string) ([]biz.Member, error) {
	return (&Store{db: w.tx}).StaffMembers(ctx, workspaceID, query)
}

// StaffMembers implements biz.WorkItemSnapshot.
func (s *Store) StaffMembers(ctx context.Context, workspaceID, query string) ([]biz.Member, error) {
	var members []biz.Member
	err := s.db.WithContext(ctx).Table("workspace_memberships").Select("users.id AS user_id, users.name, users.email").
		Joins("JOIN users ON users.id = workspace_memberships.user_id").
		Joins("JOIN user_identities ON user_identities.user_id = users.id AND user_identities.identity_type = ? AND user_identities.enabled", biz.StaffIdentity).
		Where("workspace_memberships.workspace_id = ? AND (users.name ILIKE ? OR users.email ILIKE ?)", workspaceID, likePattern(query), likePattern(query)).
		Order("users.name, users.id").Find(&members).Error
	return members, err
}

func (w workspaceWriter) WorkItem(ctx context.Context, workspaceID, id string) (biz.WorkItem, error) {
	return (&Store{db: w.tx}).WorkItem(ctx, workspaceID, id)
}

func (w workspaceWriter) MemberNames(ctx context.Context, workspaceID string, ids []string) ([]biz.NamedReference, error) {
	return (&Store{db: w.tx}).MemberNames(ctx, workspaceID, ids)
}

// MemberNames implements biz.WorkItemSnapshot.
func (s *Store) MemberNames(ctx context.Context, workspaceID string, ids []string) ([]biz.NamedReference, error) {
	var names []biz.NamedReference
	err := s.db.WithContext(ctx).Table("workspace_memberships").Select("users.id, users.name").Joins("JOIN users ON users.id = workspace_memberships.user_id").
		Where("workspace_memberships.workspace_id = ? AND users.id = ANY(?::uuid[])", workspaceID, anyOf(ids)).Order("users.name, users.id").Scan(&names).Error
	return names, err
}

func (w workspaceWriter) StaffNames(ctx context.Context, workspaceID string, ids []string) ([]biz.NamedReference, error) {
	return (&Store{db: w.tx}).StaffNames(ctx, workspaceID, ids)
}

// StaffNames implements biz.WorkItemSnapshot.
func (s *Store) StaffNames(ctx context.Context, workspaceID string, ids []string) ([]biz.NamedReference, error) {
	var names []biz.NamedReference
	err := s.db.WithContext(ctx).Table("workspace_memberships").Select("users.id, users.name").Joins("JOIN users ON users.id = workspace_memberships.user_id").
		Joins("JOIN user_identities ON user_identities.user_id = users.id AND user_identities.identity_type = ? AND user_identities.enabled", biz.StaffIdentity).
		Where("workspace_memberships.workspace_id = ? AND users.id = ANY(?::uuid[])", workspaceID, anyOf(ids)).Order("users.name, users.id").Scan(&names).Error
	return names, err
}

// newWorkItemRow returns what is stored of i itself.
func newWorkItemRow(i biz.WorkItem) workItem {
	return workItem{ID: i.ID, WorkspaceID: i.WorkspaceID, ProjectID: i.ProjectID, ListID: i.ListID, StatusID: i.Status.ID, TypeID: i.Type.ID, PriorityID: nullable(i.Priority.ID),
		Title: i.Title, Description: i.Description, StartDate: nullable(i.StartDate), DueDate: nullable(i.DueDate), ReviewLink: i.ReviewLink, ParentID: nullable(i.Parent.ID), CreatedBy: nullable(i.CreatedBy.ID)}
}

func (w workspaceWriter) InsertWorkItem(ctx context.Context, i biz.WorkItem) error {
	tx := w.tx.WithContext(ctx)
	// The project itself does not change, so it keeps updated_at.
	var number int
	err := tx.Raw("UPDATE projects SET next_item_number = next_item_number + 1 WHERE workspace_id = ? AND id = ? RETURNING next_item_number - 1", i.WorkspaceID, i.ProjectID).
		Scan(&number).Error
	if err != nil {
		return err
	}
	recordOf(tx).noteItems(i.ID)
	row := newWorkItemRow(i)
	if err := tx.Create(&row).Error; err != nil {
		return err
	}
	if err := tx.Create(&workItemKey{WorkspaceID: i.WorkspaceID, ProjectID: i.ProjectID, Number: number, ItemID: &i.ID, IsCurrent: true}).Error; err != nil {
		return err
	}
	if i.CreatedBy.ID != "" {
		if err := follow(tx, i.WorkspaceID, biz.Subject{ItemID: i.ID}, i.CreatedBy.ID); err != nil {
			return err
		}
	}
	return saveItemLists(tx, i, i.CreatedBy.ID)
}

func (w workspaceWriter) UpdateWorkItem(ctx context.Context, i biz.WorkItem, editorID string) error {
	tx := w.tx.WithContext(ctx)
	if err := noteItemsBefore(ctx, tx, i.ID); err != nil {
		return err
	}
	var former string
	if err := tx.Model(&workItem{}).Where("workspace_id = ? AND id = ?", i.WorkspaceID, i.ID).Pluck("title", &former).Error; err != nil {
		return err
	}
	if former != i.Title {
		if err := noteItemsShowing(tx, i.WorkspaceID, i.ID); err != nil {
			return err
		}
	}
	row := newWorkItemRow(i)
	changes := map[string]any{"status_id": row.StatusID, "type_id": row.TypeID, "priority_id": row.PriorityID, "title": row.Title, "description": row.Description,
		"start_date": row.StartDate, "due_date": row.DueDate, "review_link": row.ReviewLink, "updated_at": nextUpdate()}
	if err := tx.Model(&workItem{}).Where("workspace_id = ? AND id = ?", i.WorkspaceID, i.ID).UpdateColumns(changes).Error; err != nil {
		return err
	}
	return saveItemLists(tx, i, editorID)
}

// saveItemLists makes the labels and assignees of i its only ones, and leaves alone those
// that it has already. The user with assignerID assigned the new assignees. It stores the
// estimate too.
func saveItemLists(tx *gorm.DB, i biz.WorkItem, assignerID string) error {
	if err := saveEstimate(tx, i); err != nil {
		return err
	}
	labels, labelIDs := make([]workItemLabel, len(i.Labels)), make([]string, len(i.Labels))
	for n, l := range i.Labels {
		labels[n], labelIDs[n] = workItemLabel{WorkspaceID: i.WorkspaceID, ProjectID: i.ProjectID, ItemID: i.ID, LabelID: l.ID}, l.ID
	}
	if err := tx.Where("item_id = ? AND label_id <> ALL(?::uuid[])", i.ID, anyOf(labelIDs)).Delete(&workItemLabel{}).Error; err != nil {
		return err
	}
	if len(labels) > 0 {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&labels).Error; err != nil {
			return err
		}
	}
	assignees, userIDs := make([]workItemAssignee, len(i.Assignees)), make([]string, len(i.Assignees))
	primary := ""
	for n, a := range i.Assignees {
		assignees[n], userIDs[n] = workItemAssignee{WorkspaceID: i.WorkspaceID, ItemID: i.ID, UserID: a.ID, IsPrimary: a.Primary, AssignedBy: nullable(assignerID)}, a.ID
		if a.Primary {
			primary = a.ID
		}
	}
	if err := tx.Where("item_id = ? AND user_id <> ALL(?::uuid[])", i.ID, anyOf(userIDs)).Delete(&workItemAssignee{}).Error; err != nil {
		return err
	}
	// The former primary one makes room before there is another.
	err := tx.Model(&workItemAssignee{}).Where("item_id = ? AND is_primary AND user_id::text <> ?", i.ID, primary).Update("is_primary", false).Error
	if err != nil || len(assignees) == 0 {
		return err
	}
	err = tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "item_id"}, {Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"is_primary"})}).
		Create(&assignees).Error
	if err != nil {
		return err
	}
	return follow(tx, i.WorkspaceID, biz.Subject{ItemID: i.ID}, userIDs...)
}

// IsWorkItemChoiceUsed reports whether a work item, also one in the Trash, has the type or
// priority.
func (w workspaceWriter) IsWorkItemChoiceUsed(ctx context.Context, kind biz.ChoiceKind, workspaceID, id string) (bool, error) {
	column := "type_id"
	if kind == biz.PriorityChoice {
		column = "priority_id"
	}
	var used bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM work_items WHERE workspace_id = ? AND "+column+" = ?)", workspaceID, id).Scan(&used).Error
	return used, err
}

// CountItems implements biz.WorkItems.
func (s *Store) CountItems(ctx context.Context, workspaceID string, listIDs []string) ([]biz.ItemCount, error) {
	var counts []biz.ItemCount
	err := s.db.WithContext(ctx).Model(&workItem{}).Select("list_id, status_id, count(*) AS items").
		Where("workspace_id = ? AND list_id = ANY(?::uuid[])", workspaceID, anyOf(listIDs)).Group("list_id, status_id").Scan(&counts).Error
	return counts, err
}

func (w workspaceWriter) CountItems(ctx context.Context, workspaceID string, listIDs []string) ([]biz.ItemCount, error) {
	return (&Store{db: w.tx}).CountItems(ctx, workspaceID, listIDs)
}
