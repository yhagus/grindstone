package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type accessScope struct {
	ID, WorkspaceID string
	Kind            biz.ScopeKind
	ParentID        *string
	Restricted      bool
	Trashed         bool
}

func (row accessScope) entity() biz.Scope {
	scope := biz.Scope{ID: row.ID, Kind: row.Kind, Restricted: row.Restricted, Trashed: row.Trashed}
	if row.ParentID != nil {
		scope.ParentID = *row.ParentID
	}
	return scope
}

// Scope implements biz.EffectiveAccessRepo.
func (s *Store) Scope(ctx context.Context, workspaceID, id string) (biz.Scope, error) {
	var row accessScope
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND id = ? AND NOT trashed", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Scope{}, biz.NotFound
	}
	return row.entity(), err
}

func (s *Store) ActorAccess(ctx context.Context, actor biz.Actor, workspaceID, scopeID string) (biz.AccessState, error) {
	return actorAccess(s.db.WithContext(ctx), actor, workspaceID, "NOT trashed AND id = @scope", scopeID)
}

// ActorWorkspaceAccess implements the reading of a whole workspace in
// biz.TreeSnapshot and others.
func (s *Store) ActorWorkspaceAccess(ctx context.Context, actor biz.Actor, workspaceID string) (biz.AccessState, error) {
	return actorAccess(s.db.WithContext(ctx), actor, workspaceID, "NOT trashed", "")
}

// ActorTrashAccess implements biz.TrashSnapshot.
func (s *Store) ActorTrashAccess(ctx context.Context, actor biz.Actor, workspaceID string) (biz.AccessState, error) {
	return actorAccess(s.db.WithContext(ctx), actor, workspaceID, "true", "")
}

// WithAccessTransaction runs fn in a transaction. tx reaches the records that fn
// changes, and w decides in the same transaction whether it may.
func (s *Store) WithAccessTransaction(ctx context.Context, fn func(tx *gorm.DB, w biz.AccessWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(tx, workspaceWriter{tx}) })
}

// WithAccessSnapshot runs fn on one snapshot of the database, which nothing that
// happens meanwhile changes. tx only reads. snapshot is s within it. Whatever
// belongs to one answer, such as rows, their count and the rights that chose
// them, has to be read in one snapshot.
func (s *Store) WithAccessSnapshot(ctx context.Context, fn func(tx *gorm.DB, snapshot *Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(tx, &Store{db: tx}) },
		&sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
}

// WorkspaceAccess implements biz.EffectiveAccessRepo. It reads one snapshot,
// because no lock keeps the workspace as it is between the statements.
func (s *Store) WorkspaceAccess(ctx context.Context, workspaceID string) (biz.AccessState, error) {
	var state biz.AccessState
	err := s.WithAccessSnapshot(ctx, func(tx *gorm.DB, _ *Store) error {
		var err error
		state, err = workspaceWriter{tx}.WorkspaceAccess(ctx, workspaceID)
		return err
	})
	return state, err
}

func (w workspaceWriter) ActorAccess(ctx context.Context, actor biz.Actor, workspaceID, scopeID string) (biz.AccessState, error) {
	return (&Store{db: w.tx}).ActorAccess(ctx, actor, workspaceID, scopeID)
}

func (w workspaceWriter) ActorWorkspaceAccess(ctx context.Context, actor biz.Actor, workspaceID string) (biz.AccessState, error) {
	return (&Store{db: w.tx}).ActorWorkspaceAccess(ctx, actor, workspaceID)
}

func (w workspaceWriter) ActorTrashAccess(ctx context.Context, actor biz.Actor, workspaceID string) (biz.AccessState, error) {
	return (&Store{db: w.tx}).ActorTrashAccess(ctx, actor, workspaceID)
}

// holdings tells the statements about access where they find what an actor holds. Its members
// are SQL with parameters from args.
type holdings struct {
	// eligible holds when the actor may have rights in the workspace. The rows of held alone
	// do not say so.
	eligible string
	// held selects scope_id, list_id, role_id and role_name. A list_id limits the role to that
	// list.
	held string
	// grants is a table with role_id, permission, condition and target.
	grants string
	// confined is set when held can have a list_id.
	confined bool
	args     map[string]any
}

// staffHoldings are the roles of a user who acts as Staff. They are eligible when the identity
// is enabled and they are a member.
var staffHoldings = holdings{
	eligible: `(@identity = 'staff'
	AND EXISTS (SELECT FROM workspace_memberships WHERE workspace_id = @workspace AND user_id = @user)
	AND EXISTS (SELECT FROM user_identities WHERE user_id = @user AND identity_type = 'staff' AND enabled))`,
	held: `SELECT user_roles.scope_id, NULL::uuid AS list_id, user_roles.role_id, roles.name AS role_name
		FROM user_roles JOIN roles ON roles.id = user_roles.role_id
		WHERE user_roles.workspace_id = @workspace AND user_roles.user_id = @user AND user_roles.identity_type = 'staff'`,
	grants: "role_permissions",
}

// automationHoldings are the grants of the identity of a stored rule, as one role with the ID
// of the identity.
var automationHoldings = holdings{
	eligible: "EXISTS (SELECT FROM automation_identities WHERE id = @user AND workspace_id = @workspace )",
	held: `SELECT CASE node.kind WHEN 'list' THEN COALESCE(node.parent_id, node.project_id) ELSE COALESCE(principal.node_id, principal.project_id, principal.workspace_id) END AS scope_id,
			CASE node.kind WHEN 'list' THEN node.id END AS list_id, principal.id AS role_id, principal.name AS role_name
		FROM automation_identities AS principal LEFT JOIN project_nodes AS node ON node.id = principal.node_id
		WHERE principal.id = @user AND principal.workspace_id = @workspace`,
	grants:   "(SELECT identity_id AS role_id, permission, condition, target FROM automation_grants)",
	confined: true,
}

// holdingsOf returns where the grants of the actor are.
func holdingsOf(actor biz.Actor) holdings {
	switch {
	case actor.Identity != biz.AutomationIdentity:
		return staffHoldings
	case actor.Draft == nil:
		return automationHoldings
	}
	type grant struct {
		Permission string             `json:"permission"`
		Condition  biz.GrantCondition `json:"condition"`
		Target     string             `json:"target"`
	}
	grants := make([]grant, len(actor.Draft.Grants))
	for i, g := range actor.Draft.Grants {
		grants[i] = grant(g)
	}
	// Plain strings always have a JSON form.
	document, _ := json.Marshal(grants)
	return holdings{
		eligible: "true",
		held:     "SELECT CAST(@draft_scope AS uuid) AS scope_id, CAST(@draft_list AS uuid) AS list_id, CAST(@user AS uuid) AS role_id, '' AS role_name",
		grants: `(SELECT CAST(@user AS uuid) AS role_id, drafted.permission, drafted.condition, drafted.target
			FROM jsonb_to_recordset(CAST(@draft_grants AS jsonb)) AS drafted(permission text, condition text, target text))`,
		confined: true,
		args:     map[string]any{"draft_scope": actor.Draft.ScopeID, "draft_list": nullable(actor.Draft.ListID), "draft_grants": string(document)},
	}
}

// actorAccess reads the scopes of the workspace that match the condition start, in
// which @scope is scopeID, and those above them. Above a scope that is not in the
// Trash there is none in it, so start alone decides about the Trash. It reads
// everything in one statement. Several could combine the roles of one moment with
// the grants of another, which nobody ever gave the actor.
func actorAccess(db *gorm.DB, actor biz.Actor, workspaceID, start, scopeID string) (biz.AccessState, error) {
	var rows []struct {
		Scope    accessScope `gorm:"embedded"`
		OwnerID  string
		Eligible bool
		// These are nil where the actor holds no role, or one without grants.
		RoleID, RoleName, ListID, Permission, Condition, Target *string
	}
	from := holdingsOf(actor)
	args := map[string]any{"workspace": workspaceID, "scope": scopeID, "user": actor.UserID, "identity": actor.Identity}
	maps.Copy(args, from.args)
	err := db.Raw(`WITH RECURSIVE path AS (
			SELECT id, workspace_id, kind, parent_id, restricted, trashed FROM access_scopes WHERE workspace_id = @workspace AND `+start+`
			UNION
			SELECT above.id, above.workspace_id, above.kind, above.parent_id, above.restricted, above.trashed FROM access_scopes AS above
			JOIN path ON above.workspace_id = path.workspace_id AND above.id = path.parent_id
		), actor AS (
			SELECT `+from.eligible+` AS eligible
		), held AS (
			`+from.held+`
		)
		SELECT path.*, workspaces.owner_id, actor.eligible, held.role_id, held.role_name, held.list_id,
			granted.permission, granted.condition, granted.target
		FROM path
		JOIN workspaces ON workspaces.id = path.workspace_id
		CROSS JOIN actor
		LEFT JOIN held ON held.scope_id = path.id
		LEFT JOIN `+from.grants+` AS granted ON granted.role_id = held.role_id
		ORDER BY held.role_id`, args).Scan(&rows).Error
	if err != nil {
		return biz.AccessState{}, err
	}
	if len(rows) == 0 {
		return biz.AccessState{}, biz.NotFound
	}
	if !rows[0].Eligible {
		return biz.AccessState{}, biz.Forbidden
	}
	state := biz.NewAccessState(rows[0].Scope.WorkspaceID, rows[0].OwnerID)
	// A role can be assigned at several scopes, each of which repeats its grants.
	grantsFrom := map[string]string{}
	for _, row := range rows {
		scope := row.Scope.entity()
		state.Scopes[scope.ID] = scope
		if row.RoleID == nil {
			continue
		}
		state.ListID = valueOf(row.ListID)
		role, known := state.Roles[*row.RoleID]
		if !known {
			role = biz.WorkspaceRole{ID: *row.RoleID, WorkspaceID: row.Scope.WorkspaceID, Name: *row.RoleName}
			grantsFrom[role.ID] = scope.ID
		}
		if row.Permission != nil && grantsFrom[role.ID] == scope.ID {
			role.Grants = append(role.Grants, biz.Grant{Permission: *row.Permission, Condition: biz.GrantCondition(*row.Condition), Target: *row.Target})
		}
		state.Roles[role.ID] = role
		at := biz.RoleHolder{UserID: actor.UserID, ScopeID: scope.ID}
		if held := state.Assignments[at]; len(held) == 0 || held[len(held)-1] != role.ID {
			state.Assignments[at] = append(held, role.ID)
		}
	}
	return state, nil
}

func (w workspaceWriter) WorkspaceAccess(ctx context.Context, workspaceID string) (biz.AccessState, error) {
	tx := w.tx.WithContext(ctx)
	var owner workspace
	if err := tx.Where("id = ?", workspaceID).Take(&owner).Error; err != nil {
		return biz.AccessState{}, err
	}
	state := biz.NewAccessState(owner.ID, owner.OwnerID)
	var scopes []accessScope
	if err := tx.Where("workspace_id = ?", workspaceID).Find(&scopes).Error; err != nil {
		return biz.AccessState{}, err
	}
	for _, row := range scopes {
		state.Scopes[row.ID] = row.entity()
	}
	roles, err := findWorkspaceRoles(tx.Where("workspace_id = ?", workspaceID))
	if err != nil {
		return biz.AccessState{}, err
	}
	for _, role := range roles {
		state.Roles[role.ID] = role
	}
	var assignments []scopedRole
	if err := tx.Where("workspace_id = ?", workspaceID).Order("role_id").Find(&assignments).Error; err != nil {
		return biz.AccessState{}, err
	}
	for _, row := range assignments {
		at := biz.RoleHolder{UserID: row.UserID, ScopeID: row.ScopeID}
		state.Assignments[at] = append(state.Assignments[at], row.RoleID)
	}
	return state, w.addInvited(ctx, state)
}
