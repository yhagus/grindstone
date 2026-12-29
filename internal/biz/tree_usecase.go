package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TreeUsecase shows and changes the folders and lists of projects. It returns
// NotFound to anyone who is not a member and for a project, folder or list that
// the actor does not reach, as Decision.Reaches describes, also when it is part of
// a path. Where the actor reaches it without the permission they need, it returns
// Forbidden.
type TreeUsecase struct {
	Repo TreeRepo
	// Catalog names what the actor may do.
	Catalog WorkspaceCatalog
	// Outbox announces the work items that move to other statuses.
	Outbox *Outbox
	Audit  *Auditor
}

// Tree returns everything that the actor finds in the workspace.
func (uc TreeUsecase) Tree(ctx context.Context, actor Actor, workspaceID string) (tree WorkspaceTree, err error) {
	err = uc.Repo.WithTreeSnapshot(ctx, func(r TreeSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		projects, err := r.AllProjects(ctx, workspace.ID)
		if err != nil {
			return err
		}
		access, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		nodes, err := r.Nodes(ctx, workspace.ID, "")
		if err != nil {
			return err
		}
		pages, err := r.Pages(ctx, workspace.ID)
		if err != nil {
			return err
		}
		found := newPageTree(actor.UserID, access, pages)
		tree = newActorTree(actor.UserID, uc.Catalog, access, projects, nodes, found.scopes()).whole()
		tree.Pages = found.below(tree)
		return nil
	})
	return tree, err
}

// Lists returns limit of the lists that the actor sees in the project at any depth
// after offset, in the order of the tree, and how many there are.
func (uc TreeUsecase) Lists(ctx context.Context, actor Actor, workspaceID, projectID string, offset, limit int) (page []ReachedNode, total int, err error) {
	err = uc.Repo.WithTreeSnapshot(ctx, func(r TreeSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		tree, project, err := uc.project(ctx, r, actor, workspace.ID, projectID)
		if err != nil {
			return err
		}
		if !tree.reaches(project.ID) {
			return NotFound
		}
		lists := tree.lists(project.ID)
		total = len(lists)
		start := min(offset, total)
		for _, n := range lists[start:min(start+limit, total)] {
			page = append(page, tree.reached(n))
		}
		return nil
	})
	return page, total, err
}

// Node returns the node of that kind with id.
func (uc TreeUsecase) Node(ctx context.Context, actor Actor, workspaceID string, kind NodeKind, id string) (found ReachedNode, err error) {
	err = uc.Repo.WithTreeSnapshot(ctx, func(r TreeSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		tree, _, n, err := uc.node(ctx, r, actor, workspace.ID, kind, id)
		if err != nil {
			return err
		}
		found = tree.reached(n)
		return nil
	})
	return found, err
}

// Workflow returns the effective workflow of the list with id. Whoever reaches the
// list may see it, because the work there depends on it, with the transitions that
// their own grants allow there.
func (uc TreeUsecase) Workflow(ctx context.Context, actor Actor, workspaceID, id string) (effective EffectiveWorkflow, err error) {
	err = uc.Repo.WithTreeSnapshot(ctx, func(r TreeSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		tree, project, list, err := uc.node(ctx, r, actor, workspace.ID, ListNode, id)
		if err != nil {
			return err
		}
		workflowID, source := project.effectiveWorkflowID(list)
		effective.Source = source
		if source == NoWorkflow {
			return nil
		}
		effective.Workflow, err = r.Workflow(ctx, workspace.ID, workflowID)
		if err != nil {
			return err
		}
		effective.Workflow = tree.access.readWorkflow(actor.UserID, list.ScopeID(), effective.Workflow)
		held := tree.access.Decide(actor.UserID, list.ScopeID()).grants
		effective.Granted = map[string][]GrantCondition{}
		for _, t := range effective.Workflow.Transitions {
			if conditions := held.transitionConditions(t.Target()); len(conditions) > 0 {
				effective.Granted[t.ID] = conditions
			}
		}
		return nil
	})
	if err != nil {
		return EffectiveWorkflow{}, err
	}
	return effective, nil
}

// WorkflowImpact returns what choosing the workflow with workflowID for the list with id
// would touch. An empty workflowID makes the list follow its project. WorkflowImpact
// changes nothing, needs UpdateList at the list and returns UnknownWorkflow.
func (uc TreeUsecase) WorkflowImpact(ctx context.Context, actor Actor, workspaceID, id, workflowID string) (impact WorkflowImpact, err error) {
	workflowID = strings.ToLower(workflowID)
	err = uc.Repo.WithTreeSnapshot(ctx, func(r TreeSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		tree, project, before, err := uc.node(ctx, r, actor, workspace.ID, ListNode, id)
		if err != nil {
			return err
		}
		if !tree.allows(before.ScopeID(), UpdateList) {
			return Forbidden
		}
		if err := requireWorkflow(ctx, r, workspace.ID, workflowID); err != nil {
			return err
		}
		after := before
		after.WorkflowID = workflowID
		affected, err := changeOverride(ctx, r, project, before, after)
		if err != nil {
			return err
		}
		impact, err = affected.preview(ctx, r, actor)
		return err
	})
	if err != nil {
		return WorkflowImpact{}, err
	}
	return impact, nil
}

// load returns what the actor may see of the nodes of projects. projectID is empty
// for those of the whole workspace.
func (uc TreeUsecase) load(ctx context.Context, r treeReader, actor Actor, workspaceID, projectID string, projects []Project) (actorTree, error) {
	access, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return actorTree{}, err
	}
	nodes, err := r.Nodes(ctx, workspaceID, projectID)
	if err != nil {
		return actorTree{}, err
	}
	return newActorTree(actor.UserID, uc.Catalog, access, projects, nodes, nil), nil
}

// project returns the project with its tree, whether the actor reaches it or not.
func (uc TreeUsecase) project(ctx context.Context, r treeReader, actor Actor, workspaceID, id string) (actorTree, Project, error) {
	p, err := r.Project(ctx, workspaceID, id)
	if err != nil {
		return actorTree{}, Project{}, err
	}
	tree, err := uc.load(ctx, r, actor, workspaceID, p.ID, []Project{p})
	return tree, p, err
}

// node returns the node of that kind, which the actor reaches, with its project and
// the tree of that. Everything that addresses a folder or list finds it here.
func (uc TreeUsecase) node(ctx context.Context, r treeReader, actor Actor, workspaceID string, kind NodeKind, id string) (actorTree, Project, Node, error) {
	n, err := r.Node(ctx, workspaceID, kind, id)
	if err != nil {
		return actorTree{}, Project{}, Node{}, err
	}
	tree, project, err := uc.project(ctx, r, actor, workspaceID, n.ProjectID)
	if err != nil {
		return actorTree{}, Project{}, Node{}, err
	}
	if !tree.sees(n) {
		return actorTree{}, Project{}, Node{}, NotFound
	}
	return tree, project, n, nil
}

// NewNode describes a folder or list to create.
type NewNode struct {
	Kind       NodeKind
	Name, Icon string
	// ParentID is a folder of the project, or empty for its root.
	ParentID string
	// WorkflowID gives a list a workflow of its own. It is empty for none.
	WorkflowID string
}

// Create adds a folder or list to the project, last among those with the same
// parent. It needs the permission to create the kind at the parent. A role at a
// folder is enough there, even when the actor finds the project only as a path.
// Create returns UnknownParent unless the parent is a folder of the project that
// the actor reaches, and ProjectArchived. A workflow of its own also needs the
// permission to update the list there, and has to be one of the workspace, or Create
// returns UnknownWorkflow.
func (uc TreeUsecase) Create(ctx context.Context, actor Actor, workspaceID, projectID string, n NewNode) (_ ReachedNode, err error) {
	does := n.Kind.operations()
	details := map[string]any{"project_id": strings.ToLower(projectID), "name": n.Name, "parent_id": strings.ToLower(n.ParentID)}
	n.WorkflowID = strings.ToLower(n.WorkflowID)
	if n.WorkflowID != "" {
		details["workflow_id"] = n.WorkflowID
	}
	event := AuditEvent{Action: does.auditCreate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return ReachedNode{}, err
	}
	var saved ReachedNode
	err = uc.Repo.WithTreeTransaction(ctx, func(w TreeWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		tree, project, err := uc.project(ctx, w, actor, workspace.ID, projectID)
		if err != nil {
			return err
		}
		created := Node{ID: id.String(), WorkspaceID: workspace.ID, ProjectID: project.ID, Kind: n.Kind,
			ParentID: strings.ToLower(n.ParentID), Name: n.Name, Icon: n.Icon, WorkflowID: n.WorkflowID, CreatedBy: actor.UserID}
		if _, found := tree.folder(created.ParentID); !found {
			if !tree.reaches(project.ID) {
				return NotFound
			}
			if created.ParentID != "" {
				return UnknownParent
			}
		}
		if !tree.allows(created.HolderID(), does.create) || n.WorkflowID != "" && !tree.allows(created.HolderID(), does.update) {
			return Forbidden
		}
		if err := project.requireActive(); err != nil {
			return err
		}
		if err := requireWorkflow(ctx, w, workspace.ID, created.WorkflowID); err != nil {
			return err
		}
		if err := w.InsertNode(ctx, created); err != nil {
			return err
		}
		saved, err = uc.stored(ctx, w, actor, created)
		return err
	})
	if err != nil {
		return ReachedNode{}, err
	}
	details[string(n.Kind)+"_id"] = saved.ID
	return saved, nil
}

// stored returns n as it is now, with what the actor may do there.
func (uc TreeUsecase) stored(ctx context.Context, w TreeWriter, actor Actor, n Node) (ReachedNode, error) {
	tree, _, saved, err := uc.node(ctx, w, actor, n.WorkspaceID, n.Kind, n.ID)
	if err != nil {
		return ReachedNode{}, err
	}
	return tree.reached(saved), nil
}

// NodePatch holds the changes of a folder or list. Nil leaves a field as it is.
type NodePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From       time.Time
	Name, Icon *string
	// WorkflowID is only for a list. Empty makes it follow its project.
	WorkflowID *string
	WorkflowSwitch
}

// Update applies patch to the node of that kind with id. It needs the permission
// to update the kind at Node.ScopeID, and returns TreeChanged when the node is no
// longer as the patch started from, UnknownWorkflow for a workflow that the
// workspace does not have, and what WorkflowSwitch describes.
func (uc TreeUsecase) Update(ctx context.Context, actor Actor, workspaceID string, kind NodeKind, id string, patch NodePatch) (ReachedNode, error) {
	patch.WorkflowID = lowered(patch.WorkflowID)
	details := map[string]any{}
	for key, value := range map[string]*string{"name": patch.Name, "icon": patch.Icon, "workflow_id": patch.WorkflowID} {
		if value != nil {
			details[key] = *value
		}
	}
	patch.describe(details)
	return uc.change(ctx, actor, workspaceID, kind, id, nodeChange{
		from: patch.From, action: kind.operations().auditUpdate, permission: kind.operations().update, details: details,
		reachesOthers: patch.WorkflowID != nil || patch.asked(),
		apply: func(w TreeWriter, tree actorTree, before Node) error {
			after := before
			replace(&after.Name, patch.Name)
			replace(&after.Icon, patch.Icon)
			replace(&after.WorkflowID, patch.WorkflowID)
			if after.WorkflowID != before.WorkflowID || patch.asked() {
				if err := requireWorkflow(ctx, w, before.WorkspaceID, after.WorkflowID); err != nil {
					return err
				}
				affected, err := changeOverride(ctx, w, tree.project(before), before, after)
				if err != nil {
					return err
				}
				if err := patch.follow(ctx, w, uc.Outbox, actor, affected, details); err != nil {
					return err
				}
			}
			return w.UpdateNode(ctx, after)
		},
	})
}

// nodeChange is a change of one folder or list.
type nodeChange struct {
	// from is the UpdatedAt of the state that the change started from.
	from   time.Time
	action AuditAction
	// permission is needed at Node.ScopeID.
	permission string
	// reachesOthers is true for a change that also touches the neighbors of the node or its
	// work items.
	reachesOthers bool
	// details go to the audit trail, with the IDs of the node and its project.
	details map[string]any
	// permit checks what the change needs besides permission, and is nil when that is
	// nothing. It runs before the state is compared with from, and apply after it.
	permit, apply func(TreeWriter, actorTree, Node) error
}

// change makes c on the node of that kind with id and records it. It returns
// ProjectArchived when the project is set aside.
func (uc TreeUsecase) change(ctx context.Context, actor Actor, workspaceID string, kind NodeKind, id string, c nodeChange) (_ ReachedNode, err error) {
	id = strings.ToLower(id)
	c.details[string(kind)+"_id"] = id
	event := AuditEvent{Action: c.action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: c.details}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved ReachedNode
	err = uc.Repo.WithTreeTransaction(ctx, func(w TreeWriter) error {
		lock := func() (Workspace, error) { return LockForChange(ctx, w, actor, workspaceID) }
		if c.reachesOthers {
			lock = func() (Workspace, error) { return lockAround(ctx, w, actor, workspaceID, id) }
		}
		workspace, err := lock()
		if err != nil {
			return err
		}
		tree, project, n, err := uc.node(ctx, w, actor, workspace.ID, kind, id)
		if err != nil {
			return err
		}
		c.details["project_id"] = n.ProjectID
		if !tree.allows(n.ScopeID(), c.permission) {
			return Forbidden
		}
		if c.permit != nil {
			if err := c.permit(w, tree, n); err != nil {
				return err
			}
		}
		if err := project.requireActive(); err != nil {
			return err
		}
		if !sameRevision(c.from, n.UpdatedAt) {
			return TreeChanged
		}
		if err := c.apply(w, tree, n); err != nil {
			return err
		}
		saved, err = uc.stored(ctx, w, actor, n)
		return err
	})
	if err != nil {
		return ReachedNode{}, err
	}
	return saved, nil
}

// FolderRestriction says whether a folder is to be restricted.
type FolderRestriction struct {
	// From is the UpdatedAt of the state that the change started from.
	From       time.Time
	Restricted bool
}

// Restrict restricts the folder with id to those who hold roles in it, or lets
// people inherit there again, as setRestricted describes. It needs
// AssignWorkspaceRoles at the folder. It returns TreeChanged when the folder is no
// longer as the change started from. A folder that is as asked already stays
// unchanged.
func (uc TreeUsecase) Restrict(ctx context.Context, actor Actor, workspaceID, id string, to FolderRestriction) (ReachedNode, error) {
	details := map[string]any{"restricted": to.Restricted}
	return uc.change(ctx, actor, workspaceID, FolderNode, id, nodeChange{
		from: to.From, action: AuditFolderRestrict, permission: AssignWorkspaceRoles, details: details,
		apply: func(w TreeWriter, tree actorTree, n Node) error {
			if tree.restricted(n) == to.Restricted {
				return nil
			}
			copied, err := setRestricted(ctx, w, uc.Catalog, actor.UserID, n.WorkspaceID, n.ID, to.Restricted)
			if err != nil {
				return err
			}
			if len(copied) > 0 {
				details["copied_role_ids"] = copied
			}
			// The folder has a new revision, although its own fields stay.
			return w.UpdateNode(ctx, n)
		},
	})
}

// NodePlace is where to move a node.
type NodePlace struct {
	// From is the UpdatedAt of the state that the move started from.
	From time.Time
	// ParentID is a folder of the same project, or empty for its root.
	ParentID string
	// BeforeID is the node there that follows the moved one. When it is empty, the
	// moved one is last.
	BeforeID string
}

// Move puts the node of that kind with id at another place in its project, with
// everything in it. Inherited access follows the place, and roles assigned in a
// folder or below stay. This is no delegation, so requireDelegable has no part in
// it.
//
// Move needs the permission to update the kind at the node and at the scope it
// leaves, and to create it at another parent. It returns UnknownParent unless the
// parent is a folder that the actor reaches, and MoveOutsideProject when that is in
// another project. It returns TreeChanged when the node is no longer as the move
// started from and when the actor does not see BeforeID at the destination, and
// MoveIntoDescendant when the parent is the node itself or below it.
func (uc TreeUsecase) Move(ctx context.Context, actor Actor, workspaceID string, kind NodeKind, id string, to NodePlace) (ReachedNode, error) {
	to.ParentID, to.BeforeID = strings.ToLower(to.ParentID), strings.ToLower(to.BeforeID)
	does := kind.operations()
	details := map[string]any{"parent_id": to.ParentID}
	if to.BeforeID != "" {
		details["before_id"] = to.BeforeID
	}
	return uc.change(ctx, actor, workspaceID, kind, id, nodeChange{
		from: to.From, action: does.auditMove, permission: does.update, reachesOthers: true, details: details,
		permit: func(w TreeWriter, tree actorTree, n Node) error {
			details["former_parent_id"] = n.ParentID
			if !tree.allows(n.HolderID(), does.update) {
				return Forbidden
			}
			if to.ParentID == n.ParentID {
				return nil
			}
			return uc.requireDestination(ctx, w, tree, n, to.ParentID, does.create)
		},
		apply: func(w TreeWriter, tree actorTree, n Node) error {
			if parent, inFolder := tree.nodes[to.ParentID]; inFolder && tree.contains(n, parent) {
				return MoveIntoDescendant
			}
			moved := n
			moved.ParentID = to.ParentID
			siblings, err := tree.arrange(moved, to.BeforeID)
			if err != nil {
				return err
			}
			return w.PlaceNode(ctx, moved, siblings)
		},
	})
}

// requireDestination returns nil when the actor holds permission at the folder with
// parentID, in the project of n. An empty parentID stands for the root, and is
// Forbidden when the actor does not reach the project, because n tells them that it
// exists.
func (uc TreeUsecase) requireDestination(ctx context.Context, w TreeWriter, tree actorTree, n Node, parentID, permission string) error {
	scopeID := n.ProjectID
	if parentID != "" {
		scopeID = parentID
		if _, found := tree.folder(parentID); !found {
			parent, err := w.Node(ctx, n.WorkspaceID, FolderNode, parentID)
			switch {
			case errors.Is(err, NotFound):
				return UnknownParent
			case err != nil:
				return err
			case parent.ProjectID != n.ProjectID && tree.sees(parent):
				return MoveOutsideProject
			default:
				return UnknownParent
			}
		}
	}
	if !tree.reaches(scopeID) || !tree.allows(scopeID, permission) {
		return Forbidden
	}
	return nil
}
