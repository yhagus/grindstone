package data

import (
	"context"
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workflow struct {
	ID, WorkspaceID, Name, Description string
	ChildrenPolicy                     biz.ChildrenPolicy
	CreatedBy                          *string
	CreatedAt, UpdatedAt               time.Time
}

func (row workflow) entity() biz.Workflow {
	return biz.Workflow{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Description: row.Description,
		ChildrenPolicy: row.ChildrenPolicy, CreatedBy: valueOf(row.CreatedBy), CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

type workflowStatus struct {
	ID, WorkspaceID, WorkflowID, CategoryID, Name, Color string
	Position                                             int
}

type workflowTransition struct {
	ID, WorkspaceID, WorkflowID, FromStatusID, ToStatusID string
	Requirements                                          []requirementDocument `gorm:"serializer:json"`
}

func (row workflowTransition) entity() biz.Transition {
	t := biz.Transition{ID: row.ID, FromStatusID: row.FromStatusID, ToStatusID: row.ToStatusID}
	for _, r := range row.Requirements {
		required := biz.Requirement{ID: r.ID, Kind: r.Kind, Key: r.Key, Name: r.Name}
		if r.Approval != nil {
			required.Approval = r.Approval.entity()
		}
		t.Requirements = append(t.Requirements, required)
	}
	return t
}

// requirementDocument is a requirement in the JSON of its transition.
type requirementDocument struct {
	ID   string              `json:"id"`
	Kind biz.RequirementKind `json:"kind"`
	Key  string              `json:"key,omitempty"`
	Name string              `json:"name,omitempty"`
	// Approval is only for biz.RequiredApproval.
	Approval *policyDocument `json:"approval,omitempty"`
}

// policyDocument is a biz.ApprovalPolicy within a requirementDocument.
type policyDocument struct {
	Steps          []stepDocument     `json:"steps"`
	MaterialFields []materialDocument `json:"materialFields"`
}

type materialDocument struct {
	Kind biz.RequirementKind `json:"kind"`
	Key  string              `json:"key"`
	Name string              `json:"name,omitempty"`
}

func (d policyDocument) entity() *biz.ApprovalPolicy {
	p := &biz.ApprovalPolicy{}
	for _, step := range d.Steps {
		p.Steps = append(p.Steps, biz.NewApprovalStep(step.Threshold, step.UserIDs, step.RoleIDs))
	}
	for _, f := range d.MaterialFields {
		p.Material = append(p.Material, biz.MaterialField{Kind: f.Kind, Key: f.Key, Name: f.Name})
	}
	return p
}

func requirementDocuments(requirements []biz.Requirement) []requirementDocument {
	documents := make([]requirementDocument, len(requirements))
	for i, r := range requirements {
		documents[i] = requirementDocument{ID: r.ID, Kind: r.Kind, Key: r.Key, Name: r.Name}
		if r.Approval == nil {
			continue
		}
		policy := &policyDocument{Steps: stepDocuments(r.Approval.Steps), MaterialFields: []materialDocument{}}
		for _, f := range r.Approval.Material {
			policy.MaterialFields = append(policy.MaterialFields, materialDocument{Kind: f.Kind, Key: f.Key, Name: f.Name})
		}
		documents[i].Approval = policy
	}
	return documents
}

// WithWorkflowSnapshot implements biz.WorkflowRepo.
func (s *Store) WithWorkflowSnapshot(ctx context.Context, fn func(biz.WorkflowSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithWorkflowTransaction runs fn in a transaction covering the workflows of a
// workspace.
func (s *Store) WithWorkflowTransaction(ctx context.Context, fn func(biz.WorkflowWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// Workflow implements the reading of one workflow in biz.WorkflowSnapshot and
// biz.TreeSnapshot.
func (s *Store) Workflow(ctx context.Context, workspaceID, id string) (biz.Workflow, error) {
	found, err := findWorkflows(s.db.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id))
	if err != nil {
		return biz.Workflow{}, err
	}
	if len(found) == 0 {
		return biz.Workflow{}, biz.NotFound
	}
	return found[0], nil
}

// Workflows implements biz.WorkflowSnapshot.
func (s *Store) Workflows(ctx context.Context, workspaceID string, offset, limit int) ([]biz.Workflow, int64, error) {
	matching := s.db.WithContext(ctx).Model(&workflow{}).Where("workspace_id = ?", workspaceID).Session(&gorm.Session{})
	var count int64
	if err := matching.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	found, err := findWorkflows(matching.Order("name, id").Limit(limit).Offset(offset))
	return found, count, err
}

// findWorkflows returns the workflows that query finds, with their statuses and
// transitions.
func findWorkflows(query *gorm.DB) ([]biz.Workflow, error) {
	var rows []workflow
	if err := query.Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	workflows, ids, index := make([]biz.Workflow, len(rows)), make([]string, len(rows)), make(map[string]int, len(rows))
	for i, row := range rows {
		workflows[i], ids[i], index[row.ID] = row.entity(), row.ID, i
	}
	var statuses []struct {
		Status   workflowStatus `gorm:"embedded"`
		Category statusCategory `gorm:"embedded;embeddedPrefix:category_"`
	}
	err := query.Session(&gorm.Session{NewDB: true}).Table("workflow_statuses").
		Select(`workflow_statuses.*, status_categories.is_started AS category_is_started,
			status_categories.is_completed AS category_is_completed, status_categories.is_cancelled AS category_is_cancelled`).
		Joins("JOIN status_categories ON status_categories.id = workflow_statuses.category_id").
		Where("workflow_statuses.workflow_id IN ?", ids).Order("workflow_statuses.position, workflow_statuses.id").Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	for _, row := range statuses {
		s := row.Status
		found := &workflows[index[s.WorkflowID]]
		found.Statuses = append(found.Statuses, biz.WorkflowStatus{ID: s.ID, Name: s.Name, Color: s.Color, CategoryID: s.CategoryID,
			Effect: row.Category.entity().Effect()})
	}
	var transitions []workflowTransition
	if err := query.Session(&gorm.Session{NewDB: true}).Where("workflow_id IN ?", ids).Order("id").Find(&transitions).Error; err != nil {
		return nil, err
	}
	for _, t := range transitions {
		found := &workflows[index[t.WorkflowID]]
		found.Transitions = append(found.Transitions, t.entity())
	}
	return workflows, nameReviewers(query.Session(&gorm.Session{NewDB: true}), workflows)
}

// nameReviewers gives the people and roles in the approvals that the workflows require their present names.
// Those that are gone stay without one.
func nameReviewers(db *gorm.DB, workflows []biz.Workflow) error {
	var steps []*biz.ApprovalStep
	var userIDs, roleIDs []string
	for _, wf := range workflows {
		for _, t := range wf.Transitions {
			for _, r := range t.Requirements {
				if r.Approval == nil {
					continue
				}
				for i := range r.Approval.Steps {
					step := &r.Approval.Steps[i]
					steps, userIDs, roleIDs = append(steps, step), append(userIDs, idsOf(step.Reviewers)...), append(roleIDs, idsOf(step.Roles)...)
				}
			}
		}
	}
	people, err := namesIn(db, "users", userIDs)
	if err != nil {
		return err
	}
	roles, err := namesIn(db, "roles", roleIDs)
	if err != nil {
		return err
	}
	for _, step := range steps {
		step.Reviewers, step.Roles = withNames(idsOf(step.Reviewers), people), withNames(idsOf(step.Roles), roles)
	}
	return nil
}

func idsOf(references []biz.NamedReference) []string {
	ids := make([]string, len(references))
	for i, r := range references {
		ids[i] = r.ID
	}
	return ids
}

func (w workspaceWriter) TransitionBetween(ctx context.Context, workspaceID, fromStatusID, toStatusID string) (biz.Transition, error) {
	var row workflowTransition
	err := w.tx.WithContext(ctx).Where("workspace_id = ? AND from_status_id = ? AND to_status_id = ?", workspaceID, fromStatusID, toStatusID).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Transition{}, biz.NotFound
	}
	if err != nil {
		return biz.Transition{}, err
	}
	return row.entity(), nil
}

func (w workspaceWriter) Workflow(ctx context.Context, workspaceID, id string) (biz.Workflow, error) {
	return (&Store{db: w.tx}).Workflow(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertWorkflow(ctx context.Context, wf biz.Workflow) error {
	tx := w.tx.WithContext(ctx)
	row := workflow{ID: wf.ID, WorkspaceID: wf.WorkspaceID, Name: wf.Name, Description: wf.Description,
		ChildrenPolicy: wf.ChildrenPolicy, CreatedBy: nullable(wf.CreatedBy)}
	if err := nameWriteError(tx.Create(&row).Error, biz.WorkflowNameTaken); err != nil {
		return err
	}
	return saveStatuses(tx, wf)
}

func (w workspaceWriter) UpdateWorkflow(ctx context.Context, wf biz.Workflow) error {
	tx := w.tx.WithContext(ctx)
	changes := map[string]any{"name": wf.Name, "description": wf.Description, "children_policy": wf.ChildrenPolicy, "updated_at": nextUpdate()}
	err := tx.Model(&workflow{}).Where("workspace_id = ? AND id = ?", wf.WorkspaceID, wf.ID).Updates(changes).Error
	if err := nameWriteError(err, biz.WorkflowNameTaken); err != nil {
		return err
	}
	return saveStatuses(tx, wf)
}

// saveStatuses stores the statuses of wf in their order, whether they exist or not.
func saveStatuses(tx *gorm.DB, wf biz.Workflow) error {
	if len(wf.Statuses) == 0 {
		return nil
	}
	rows := make([]workflowStatus, len(wf.Statuses))
	for i, s := range wf.Statuses {
		rows[i] = workflowStatus{ID: s.ID, WorkspaceID: wf.WorkspaceID, WorkflowID: wf.ID, CategoryID: s.CategoryID, Name: s.Name, Color: s.Color, Position: i}
	}
	err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"category_id", "name", "color", "position"})}).Create(&rows).Error
	return nameWriteError(err, biz.StatusNameTaken)
}

// nameWriteError returns taken for a duplicate name, and any other err as it is.
func nameWriteError(err error, taken biz.Failure) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return taken
	}
	return err
}

func (w workspaceWriter) InsertTransition(ctx context.Context, wf biz.Workflow, t biz.Transition) error {
	return w.tx.WithContext(ctx).Create(&workflowTransition{ID: t.ID, WorkspaceID: wf.WorkspaceID, WorkflowID: wf.ID,
		FromStatusID: t.FromStatusID, ToStatusID: t.ToStatusID, Requirements: requirementDocuments(t.Requirements)}).Error
}

func (w workspaceWriter) SetRequirements(ctx context.Context, workspaceID string, t biz.Transition) error {
	return w.tx.WithContext(ctx).Model(&workflowTransition{}).Where("workspace_id = ? AND id = ?", workspaceID, t.ID).
		Select("requirements").Updates(&workflowTransition{Requirements: requirementDocuments(t.Requirements)}).Error
}

func (w workspaceWriter) DeleteTransition(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&workflowTransition{}).Error
}

func (w workspaceWriter) RevokeTransitions(ctx context.Context, workspaceID string, transitions []biz.Transition) ([]biz.RoleGrant, error) {
	targets := make([]string, len(transitions))
	for i, t := range transitions {
		targets[i] = t.Target()
	}
	return revokeTargets(w.tx.WithContext(ctx), workspaceID, []string{biz.TransitionWorkItem}, targets)
}

// revokeTargets removes every grant of permissions for one of targets from the roles of the
// workspace, whose UpdatedAt becomes later, and returns what it removed by role.
func revokeTargets(tx *gorm.DB, workspaceID string, permissions, targets []string) ([]biz.RoleGrant, error) {
	var rows []workspaceGrant
	err := tx.Raw(`WITH revoked AS (
			DELETE FROM role_permissions USING roles
			WHERE roles.id = role_permissions.role_id AND roles.workspace_id = ?
				AND role_permissions.permission = ANY(?::text[]) AND role_permissions.target = ANY(?::text[])
			RETURNING role_permissions.*
		)
		SELECT * FROM revoked ORDER BY role_id, permission, target, condition`, workspaceID, anyOf(permissions), anyOf(targets)).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	revoked := make([]biz.RoleGrant, len(rows))
	for i, g := range rows {
		revoked[i] = biz.RoleGrant{RoleID: g.RoleID, Grant: biz.Grant{Permission: g.Permission, Condition: g.Condition, Target: g.Target}}
	}
	return revoked, touchRoles(tx, revoked)
}

func (w workspaceWriter) ChangeTransitionGrants(ctx context.Context, workspaceID string, removed, added []biz.RoleGrant) error {
	tx := w.tx.WithContext(ctx)
	if len(removed) > 0 {
		roleIDs, conditions, targets := make([]string, len(removed)), make([]string, len(removed)), make([]string, len(removed))
		for i, g := range removed {
			roleIDs[i], conditions[i], targets[i] = g.RoleID, string(g.Grant.Condition), g.Grant.Target
		}
		err := tx.Exec(`DELETE FROM role_permissions
			USING roles, unnest(?::uuid[], ?::text[], ?::text[]) AS removed (role_id, condition, target)
			WHERE roles.id = role_permissions.role_id AND roles.workspace_id = ? AND role_permissions.permission = ?
				AND role_permissions.role_id = removed.role_id AND role_permissions.condition = removed.condition
				AND role_permissions.target = removed.target`,
			anyOf(roleIDs), anyOf(conditions), anyOf(targets), workspaceID, biz.TransitionWorkItem).Error
		if err != nil {
			return err
		}
	}
	if len(added) > 0 {
		rows := make([]workspaceGrant, len(added))
		for i, g := range added {
			rows[i] = workspaceGrant{RoleID: g.RoleID, Permission: biz.TransitionWorkItem, Condition: g.Grant.Condition, Target: g.Grant.Target}
		}
		if err := tx.Create(&rows).Error; err != nil {
			return err
		}
	}
	return touchRoles(tx, slices.Concat(removed, added))
}

// touchRoles makes the UpdatedAt of every role with one of the changed grants later,
// once for each role.
func touchRoles(tx *gorm.DB, changed []biz.RoleGrant) error {
	if len(changed) == 0 {
		return nil
	}
	roleIDs := make([]string, len(changed))
	for i, g := range changed {
		roleIDs[i] = g.RoleID
	}
	return tx.Model(&workspaceRole{}).Where("id = ANY(?::uuid[])", anyOf(roleIDs)).UpdateColumn("updated_at", nextUpdate()).Error
}

func (w workspaceWriter) ExistingTransitions(ctx context.Context, workspaceID string, targets []string) ([]string, error) {
	var existing []string
	err := w.tx.WithContext(ctx).Raw(`SELECT target FROM (
			SELECT from_status_id::text || ':' || to_status_id::text AS target FROM workflow_transitions WHERE workspace_id = ?
		) AS edges WHERE target IN ?`, workspaceID, targets).Scan(&existing).Error
	return existing, err
}

func (w workspaceWriter) DeleteStatuses(ctx context.Context, workspaceID string, ids []string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ANY(?::uuid[])", workspaceID, anyOf(ids)).Delete(&workflowStatus{}).Error
}

// WorkflowPlaces implements the reading of everything with a workflow in
// biz.WorkflowSnapshot and others. Like WorkflowInUse it includes the Trash, so it does
// not start at currentProjects and projectNodes.
func (s *Store) WorkflowPlaces(ctx context.Context, workspaceID, projectID string) (biz.WorkflowPlaces, error) {
	places := biz.WorkflowPlaces{Trashed: map[string]bool{}}
	matching := func(table, columns, project string) *gorm.DB {
		query := s.db.WithContext(ctx).Table(table).Select(columns+", deletion_id IS NOT NULL AS trashed").Where("workspace_id = ?", workspaceID)
		if projectID != "" {
			query = query.Where(project+" = ?", projectID)
		}
		return query.Order("name, id")
	}
	var projects []struct {
		Project project `gorm:"embedded"`
		Trashed bool
	}
	if err := matching("projects", "id, workspace_id, name, workflow_id", "id").Find(&projects).Error; err != nil {
		return biz.WorkflowPlaces{}, err
	}
	for _, row := range projects {
		p := row.Project
		places.Projects = append(places.Projects, biz.Project{ID: p.ID, WorkspaceID: p.WorkspaceID, Name: p.Name, WorkflowID: valueOf(p.WorkflowID)})
		places.Trashed[p.ID] = row.Trashed
	}
	var lists []struct {
		Node    projectNode `gorm:"embedded"`
		Trashed bool
	}
	if err := matching("project_nodes", "id, workspace_id, project_id, kind, parent_id, name, workflow_id", "project_id").Where("kind = ?", biz.ListNode).Find(&lists).Error; err != nil {
		return biz.WorkflowPlaces{}, err
	}
	for _, row := range lists {
		places.Lists = append(places.Lists, row.Node.entity())
		places.Trashed[row.Node.ID] = row.Trashed
	}
	return places, nil
}

func (w workspaceWriter) WorkflowPlaces(ctx context.Context, workspaceID, projectID string) (biz.WorkflowPlaces, error) {
	return (&Store{db: w.tx}).WorkflowPlaces(ctx, workspaceID, projectID)
}

func (w workspaceWriter) WorkflowInUse(ctx context.Context, workspaceID, id string) (bool, error) {
	var used bool
	err := w.tx.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM projects WHERE workspace_id = @workspace AND workflow_id = @id)
		OR EXISTS (SELECT 1 FROM project_nodes WHERE workspace_id = @workspace AND workflow_id = @id)`,
		map[string]any{"workspace": workspaceID, "id": id}).Scan(&used).Error
	return used, err
}

func (w workspaceWriter) DeleteWorkflow(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&workflow{}).Error
}

func (w workspaceWriter) StatusCategoryInUse(ctx context.Context, workspaceID, id string) (bool, error) {
	var used bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT 1 FROM workflow_statuses WHERE workspace_id = ? AND category_id = ?)", workspaceID, id).Scan(&used).Error
	return used, err
}

// TransitionsFrom implements biz.WorkItemSnapshot.
func (s *Store) TransitionsFrom(ctx context.Context, workspaceID string, statusIDs []string) ([]biz.Transition, error) {
	var rows []struct{ ID, FromStatusID, ToStatusID string }
	err := s.db.WithContext(ctx).Table("workflow_transitions").
		Select("workflow_transitions.id, workflow_transitions.from_status_id, workflow_transitions.to_status_id").
		Joins("JOIN workflow_statuses ON workflow_statuses.id = workflow_transitions.to_status_id").
		Where("workflow_transitions.workspace_id = ? AND workflow_transitions.from_status_id = ANY(?::uuid[])", workspaceID, anyOf(statusIDs)).
		Order("workflow_statuses.position, workflow_transitions.id").Scan(&rows).Error
	found := make([]biz.Transition, len(rows))
	for i, row := range rows {
		found[i] = biz.Transition{ID: row.ID, FromStatusID: row.FromStatusID, ToStatusID: row.ToStatusID}
	}
	return found, err
}

func (w workspaceWriter) TransitionsFrom(ctx context.Context, workspaceID string, statusIDs []string) ([]biz.Transition, error) {
	return (&Store{db: w.tx}).TransitionsFrom(ctx, workspaceID, statusIDs)
}
