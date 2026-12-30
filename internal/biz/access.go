package biz

import (
	"context"
	"maps"
	"slices"
)

// Actor is the user for whom an operation runs, under one of their identities, or the
// automation identity of a rule.
type Actor struct {
	// UserID is that of the user, and under AutomationIdentity that of the automation identity,
	// which is no user: never store it where a user belongs.
	UserID   string
	Identity IdentityType
	// Draft is what the rule of an AutomationIdentity may do while nobody stored it, or what somebody without an
	// account may read, see anonymousReader. Nil reads that from the stored one, at the moment of each check.
	Draft *AutomationAuthority
	// RunID is that of the AutomationRun in which an AutomationIdentity acts, and empty otherwise.
	RunID string
}

// person returns the ID of the user who acts, and nothing for an automation identity.
func (a Actor) person() string {
	if a.Identity == AutomationIdentity {
		return ""
	}
	return a.UserID
}

// AutomationAuthority is where an automation identity holds its grants.
type AutomationAuthority struct {
	// ScopeID is the scope of the place of its rule, or the one that contains its list.
	ScopeID string
	// ListID is empty unless the grants count in that list alone.
	ListID string
	Grants []Grant
}

// ScopeKind tells what part of a workspace a scope is.
type ScopeKind string

const (
	WorkspaceScope ScopeKind = "workspace"
	ProjectScope   ScopeKind = "project"
	FolderScope    ScopeKind = "folder"
)

// Scope is a part of a workspace where roles can be assigned. The scope of the
// whole workspace has the ID of the workspace.
type Scope struct {
	ID   string
	Kind ScopeKind
	// ParentID is empty for the whole workspace.
	ParentID string
	// Restricted ends inheritance: assignments above it do not reach it.
	Restricted bool
	// Trashed is set for a project or folder in the Trash and for every scope below
	// it. It decides nothing itself: the readers of an AccessState leave such scopes
	// out, unless they say otherwise.
	Trashed bool
}

// RoleHolder is a user at one scope, where they can hold roles. The ID of an open
// invitation stands for the user who will accept it.
type RoleHolder struct{ UserID, ScopeID string }

// AccessState is what decides access in a workspace at one moment. It may cover
// only some scopes and users, as whoever returns it says.
type AccessState struct {
	WorkspaceID, OwnerID string
	Scopes               map[string]Scope
	Roles                map[string]WorkspaceRole
	// Assignments holds the IDs of the assigned roles in order. A holder
	// without roles has no entry. An automation identity holds one role, with its own ID.
	Assignments map[RoleHolder][]string
	// ListID is set for the identity of a rule of a list. Its grants count for the work items
	// in that list and for nothing else.
	ListID string
}

// NewAccessState returns the state of a workspace without scopes, roles and
// assignments, ready to add them.
func NewAccessState(workspaceID, ownerID string) AccessState {
	return AccessState{WorkspaceID: workspaceID, OwnerID: ownerID,
		Scopes: map[string]Scope{}, Roles: map[string]WorkspaceRole{}, Assignments: map[RoleHolder][]string{}}
}

// accessReader reads the state that decides what one actor may do.
type accessReader interface {
	// ActorAccess returns the scope with scopeID, those above it and what the
	// actor holds there. It returns NotFound when the workspace has no such scope
	// or has it in the Trash, and Forbidden unless the actor is a member who acts
	// under an enabled Staff identity, or the automation identity of a rule of the workspace.
	ActorAccess(ctx context.Context, actor Actor, workspaceID, scopeID string) (AccessState, error)
}

// workspaceAccessReader reads the state that decides what anyone may do.
type workspaceAccessReader interface {
	// WorkspaceAccess returns every scope, role and assignment of the workspace,
	// also those of users whose Staff identity is disabled. The scopes in the Trash
	// are among them, because they return with their assignments: a change of roles
	// must not hand out there what it could not elsewhere. Its assignments
	// include what the open invitations confer. All of it comes from one moment,
	// inside a transaction only with the workspace locked.
	WorkspaceAccess(ctx context.Context, workspaceID string) (AccessState, error)
}

// workspaceLocker is what every change in a workspace starts with, inside its
// transaction. Lock users first, in one call when there are several, and then the
// workspace, before anything else.
type workspaceLocker interface {
	accessReader
	// LockUsers keeps the users with ids from being deleted, getting another email
	// address or losing an identity before the transaction ends. Deleting a user
	// changes their memberships, assignments and invitations in an order that
	// PostgreSQL chooses, so a change of these locks the user too.
	LockUsers(ctx context.Context, ids ...string) error
	// LockStaff reports whether the user with id exists and has an enabled Staff
	// identity. Neither changes until the transaction ends.
	LockStaff(ctx context.Context, id string) (eligible bool, err error)
	// LockWorkspace returns the workspace with id to a member, locked until the
	// transaction ends. It returns NotFound to anyone else. Whoever holds the
	// workspace is alone in changing it, its members, invitations, roles, scopes
	// and assignments, so these need no locks.
	LockWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// LockAutomation is LockWorkspace for an automation identity, which is no member. It
	// returns Forbidden when the workspace has no such identity. Only who holds the workspace
	// changes one, so its grants stay as they are.
	LockAutomation(ctx context.Context, workspaceID, identityID string) (Workspace, error)
}

// peopleLocker is workspaceLocker for a change of a project or work item that needs the
// users named in it to stay as they are.
type peopleLocker interface {
	workspaceLocker
	// PeopleAround returns the users that the project of the project, folder, list
	// or deletion with id mentions anywhere, its work items included. For a workflow these
	// are the projects that use it, and for a work item it is that one alone. Deleting one of them changes the same
	// records. A change of several of them, or one that stores such a user again,
	// therefore locks them as LockUsers describes before the workspace.
	PeopleAround(ctx context.Context, workspaceID, id string) ([]string, error)
}

// AccessWriter is what a change of something in a workspace needs to decide
// whether the actor may make it, and to record it.
type AccessWriter interface {
	workspaceLocker
	// transitionReader is for RequireTransition.
	transitionReader
	// OutboxWriter records the events of the change, so that a refused or failed
	// one leaves none.
	OutboxWriter
}

// ResourceKind tells what a resource is. Every ScopeKind is one too.
type ResourceKind string

const (
	WorkspaceResource = ResourceKind(WorkspaceScope)
	ProjectResource   = ResourceKind(ProjectScope)
	FolderResource    = ResourceKind(FolderScope)
	WorkItemResource  = ResourceKind("work_item")
	PageResource      = ResourceKind("page")
)

// Resource is something in a workspace that actions are checked against. IDs are
// written as PostgreSQL returns them.
type Resource struct {
	Kind ResourceKind
	ID   string
	// ScopeID is the nearest scope that contains the resource, and its own ID
	// when the resource is a scope.
	ScopeID string
	// ListID is the list with the work item, empty for anything else.
	ListID string
	// CreatorID and AssigneeIDs are empty for a scope, where no narrow condition
	// holds. Take them from the state before a change, so that a change cannot
	// make itself allowed.
	CreatorID   string
	AssigneeIDs []string
}

func scopeResource(scope Scope) Resource {
	return Resource{Kind: ResourceKind(scope.Kind), ID: scope.ID, ScopeID: scope.ID}
}

func (r Resource) isScope() bool { return r.ID == r.ScopeID }

// conditions returns those that r meets for the user.
func (r Resource) conditions(userID string) []GrantCondition {
	met := []GrantCondition{ConditionAll}
	if r.CreatorID == userID {
		met = append(met, ConditionCreatedByMe)
	}
	if slices.Contains(r.AssigneeIDs, userID) {
		met = append(met, ConditionAssignedToMe)
	}
	return met
}

// Action is one thing to do with a resource. Target names the field or the
// transition, as TargetRule describes. Without it the action needs a grant for
// every target.
type Action struct{ Permission, Target string }

// Decision is what a user may do with one resource. The zero Decision permits
// nothing.
type Decision struct {
	// Scope is the one whose assignment decides. It is empty when none does.
	Scope Scope
	// Roles are those assigned there. Any grant of one of them counts.
	Roles []WorkspaceRole
	// Recovery is set for the owner in the scope of the whole workspace, where
	// they can manage and assign roles whatever they hold.
	Recovery bool
	// grants are those of all Roles together, and met the conditions that the
	// resource meets for the user.
	grants grantSet
	met    []GrantCondition
}

// Permits reports whether one of the grants allows the action on the resource.
func (d Decision) Permits(a Action) bool {
	if d.Recovery && (a.Permission == ManageWorkspaceRoles || a.Permission == AssignWorkspaceRoles) {
		return true
	}
	return slices.ContainsFunc(d.met, func(c GrantCondition) bool {
		return d.grants.covers(Grant{Permission: a.Permission, Condition: c, Target: a.Target})
	})
}

// requireAll returns Forbidden unless d permits every one of actions. It needs none.
func (d Decision) requireAll(actions []Action) error {
	for _, action := range actions {
		if !d.Permits(action) {
			return Forbidden
		}
	}
	return nil
}

// Allows is Permits for a permission without a target.
func (d Decision) Allows(permission string) bool { return d.Permits(Action{Permission: permission}) }

// Reaches reports whether the user may look into the scope: they may view all
// folders, pages or work items in it. A narrow condition does not reach a scope.
// Everything that shows or hides a project, folder or list asks this.
func (d Decision) Reaches() bool {
	return slices.ContainsFunc([]string{ViewFolder, ViewPage, ViewWorkItem}, d.Allows)
}

func rolesGrant(roles []WorkspaceRole) grantSet {
	set := grantSet{}
	for _, r := range roles {
		maps.Copy(set, newGrantSet(r.Grants))
	}
	return set
}

// Decide resolves the access of the user to everything in the scope with
// scopeID, as DecideOn does.
func (s AccessState) Decide(userID, scopeID string) Decision {
	return s.DecideOn(userID, Resource{ID: scopeID, ScopeID: scopeID})
}

// DecideOn resolves the access of the user to the resource. The nearest scope
// with an assignment decides alone, and a restricted one ends the search.
// data.VisibleRecords repeats these rules for many records at once.
func (s AccessState) DecideOn(userID string, r Resource) Decision {
	if s.ListID != "" && r.ListID != s.ListID {
		return Decision{}
	}
	scope := s.decidingScope(userID, r.ScopeID)
	roles := s.assigned(userID, scope.ID)
	return Decision{Scope: scope, Roles: roles, grants: rolesGrant(roles), met: r.conditions(userID),
		Recovery: userID == s.OwnerID && r.isScope() && r.ID == s.WorkspaceID}
}

// decidingScope returns the empty scope when no assignment reaches scopeID.
func (s AccessState) decidingScope(userID, scopeID string) Scope {
	// No path is longer than the number of scopes, even if one led in a circle.
	for range s.Scopes {
		scope, found := s.Scopes[scopeID]
		if !found {
			break
		}
		if len(s.Assignments[RoleHolder{userID, scope.ID}]) > 0 {
			return scope
		}
		if scope.Restricted {
			break
		}
		scopeID = scope.ParentID
	}
	return Scope{}
}

// assignable reports whether the user could view a work item directly in the scope once it
// is assigned to them.
func (s AccessState) assignable(userID, scopeID string) bool {
	return s.DecideOn(userID, Resource{Kind: WorkItemResource, ScopeID: scopeID, AssigneeIDs: []string{userID}}).Allows(ViewWorkItem)
}

func (s AccessState) assigned(userID, scopeID string) []WorkspaceRole {
	var roles []WorkspaceRole
	for _, id := range s.Assignments[RoleHolder{userID, scopeID}] {
		roles = append(roles, s.Roles[id])
	}
	return roles
}

// withRole returns s after the role with the ID of r changed to r.
func (s AccessState) withRole(r WorkspaceRole) AccessState {
	s.Roles = maps.Clone(s.Roles)
	s.Roles[r.ID] = r
	return s
}

// withAssignment returns s after roleIDs replaced what the holder had.
func (s AccessState) withAssignment(to RoleHolder, roleIDs []string) AccessState {
	s.Assignments = maps.Clone(s.Assignments)
	delete(s.Assignments, to)
	if len(roleIDs) > 0 {
		s.Assignments[to] = roleIDs
	}
	return s
}

// reassign returns s after the actor, who may assign roles at the scope, made
// roleIDs the only ones of the holder. It returns UnknownRole for a role of
// another workspace, and DelegationExceeded as WorkspaceRoleUsecase describes.
func (s AccessState) reassign(actorID string, to RoleHolder, roleIDs []string) (AccessState, error) {
	if err := s.requireRoles(roleIDs); err != nil {
		return AccessState{}, err
	}
	after := s.withAssignment(to, roleIDs)
	return after, requireDelegable(s, after, actorID, []string{to.UserID})
}

// requireRoles returns UnknownRole unless the workspace has all roles with ids.
func (s AccessState) requireRoles(ids []string) error {
	for _, id := range ids {
		if _, found := s.Roles[id]; !found {
			return UnknownRole
		}
	}
	return nil
}

// requirePermission returns Forbidden unless the actor holds one of permissions
// in the scope. It fails as accessReader.ActorAccess does.
func requirePermission(ctx context.Context, r accessReader, actor Actor, workspaceID, scopeID string, permissions ...string) error {
	state, err := r.ActorAccess(ctx, actor, workspaceID, scopeID)
	if err != nil {
		return err
	}
	decision := state.Decide(actor.UserID, scopeID)
	for _, permission := range permissions {
		if decision.Allows(permission) {
			return nil
		}
	}
	return Forbidden
}

// requireReached returns the decision for the actor in the scope. It returns
// NotFound unless they reach the scope, and Forbidden unless they also hold every
// one of permissions there. It fails as accessReader.ActorAccess does.
func requireReached(ctx context.Context, r accessReader, actor Actor, workspaceID, scopeID string, permissions ...string) (Decision, error) {
	state, err := r.ActorAccess(ctx, actor, workspaceID, scopeID)
	if err != nil {
		return Decision{}, err
	}
	decision := state.Decide(actor.UserID, scopeID)
	if !decision.Reaches() {
		return Decision{}, NotFound
	}
	for _, permission := range permissions {
		if !decision.Allows(permission) {
			return Decision{}, Forbidden
		}
	}
	return decision, nil
}

// LockForChange locks what decides whether the actor may change something in the
// workspace, so a revocation takes effect wholly before the change or after it.
// It returns Forbidden unless the actor has an enabled Staff identity and acts
// under it, and NotFound unless they are a member. The automation identity of a rule passes
// without either. Name the other users whom the change affects, because all users have to be locked together. Background work
// calls LockForChange when it runs, for the user who asked for it.
func LockForChange(ctx context.Context, w workspaceLocker, actor Actor, workspaceID string, otherUserIDs ...string) (Workspace, error) {
	if actor.Identity == AutomationIdentity {
		if len(otherUserIDs) > 0 {
			if err := w.LockUsers(ctx, otherUserIDs...); err != nil {
				return Workspace{}, err
			}
		}
		return w.LockAutomation(ctx, workspaceID, actor.UserID)
	}
	if actor.Identity != StaffIdentity {
		return Workspace{}, Forbidden
	}
	if len(otherUserIDs) > 0 {
		if err := w.LockUsers(ctx, append([]string{actor.UserID}, otherUserIDs...)...); err != nil {
			return Workspace{}, err
		}
	}
	eligible, err := w.LockStaff(ctx, actor.UserID)
	if err != nil {
		return Workspace{}, err
	}
	if !eligible {
		return Workspace{}, Forbidden
	}
	return w.LockWorkspace(ctx, workspaceID, actor.UserID)
}

// lockAround is LockForChange for a change of records that name users, which
// peopleLocker.PeopleAround describes, in the project around id.
func lockAround(ctx context.Context, w peopleLocker, actor Actor, workspaceID, id string, otherUserIDs ...string) (Workspace, error) {
	people, err := w.PeopleAround(ctx, workspaceID, id)
	if err != nil {
		return Workspace{}, err
	}
	return LockForChange(ctx, w, actor, workspaceID, append(people, otherUserIDs...)...)
}

// RequireActions returns nil when the actor may take every one of actions on the
// resource, so a change made of several parts happens as a whole or not at all.
// Otherwise, and when it names no action, it returns Forbidden. A work item that
// the actor may not view, and where they may take none of actions, is NotFound
// instead, like one that does not exist. It fails as accessReader.ActorAccess
// does. Check a change after LockForChange and inside its transaction.
func RequireActions(ctx context.Context, r accessReader, actor Actor, workspaceID string, on Resource, actions ...Action) error {
	state, err := r.ActorAccess(ctx, actor, workspaceID, on.ScopeID)
	if err != nil {
		return err
	}
	decision := state.DecideOn(actor.UserID, on)
	permitted := 0
	for _, action := range actions {
		if decision.Permits(action) {
			permitted++
		}
	}
	switch {
	case len(actions) > 0 && permitted == len(actions):
		return nil
	case on.Kind == WorkItemResource && permitted == 0 && !decision.Allows(ViewWorkItem):
		return NotFound
	default:
		return Forbidden
	}
}

// requireCovered returns DelegationExceeded unless had, which was there before,
// or own, which the actor holds, covers each of grants.
func requireCovered(grants, had, own grantSet) error {
	for grant := range grants {
		if !had.covers(grant) && !own.covers(grant) {
			return DelegationExceeded
		}
	}
	return nil
}

// requireDelegable returns DelegationExceeded when the change from before to
// after gives one of the users with userIDs a grant in any scope that neither
// they nor the actor held there. The owner is exempt where the assignment in the
// scope of the whole workspace decides after the change and no nearer one did
// before, and nowhere else. Both states have to cover the workspace.
func requireDelegable(before, after AccessState, actorID string, userIDs []string) error {
	return requireDelegableWhere(before, after, actorID, userIDs, func(ScopeKind, Grant) bool { return true })
}

// requireDelegableWhere is requireDelegable for the grants that count in a scope of
// the given kind. It ignores all others there.
func requireDelegableWhere(before, after AccessState, actorID string, userIDs []string, counts func(ScopeKind, Grant) bool) error {
	// sources are the scopes that decide for the user before and after, and for
	// the actor. Scopes of one kind with the same sources have the same answer.
	type sources struct {
		kind                 ScopeKind
		before, after, actor string
	}
	for _, userID := range userIDs {
		checked := map[sources]bool{}
		for scopeID, scope := range before.Scopes {
			from := sources{scope.Kind, before.decidingScope(userID, scopeID).ID, after.decidingScope(userID, scopeID).ID, before.decidingScope(actorID, scopeID).ID}
			if checked[from] {
				continue
			}
			checked[from] = true
			// Removing a nearer assignment is a change of a project or folder.
			nearer := from.before != "" && from.before != before.WorkspaceID
			if actorID == before.OwnerID && from.after == before.WorkspaceID && !nearer {
				continue
			}
			had, own := rolesGrant(before.assigned(userID, from.before)), rolesGrant(before.assigned(actorID, from.actor))
			has := rolesGrant(after.assigned(userID, from.after))
			maps.DeleteFunc(has, func(g Grant, _ bool) bool { return !counts(scope.Kind, g) })
			if err := requireCovered(has, had, own); err != nil {
				return err
			}
		}
	}
	return nil
}
