package biz

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The permissions of a workspace that its own operations check. Roles of the
// installation use the separate permissionCatalog.
const (
	UpdateWorkspace      = "workspace.update"
	ManageWorkspaceRoles = "workspace.manage_roles"
	InviteMembers        = "membership.invite"
	RemoveMembers        = "membership.remove"
	AssignWorkspaceRoles = "membership.assign_roles"
)

// The permissions of what a workspace contains.
const (
	ViewFolder            = "folder.view"
	ViewPage              = "page.view"
	ViewWorkItem          = "work_item.view"
	ViewWorkItemField     = "work_item.view_field"
	EditWorkItemField     = "work_item.edit_field"
	EditItemRelationships = "work_item.edit_relationships"
	EditSubItems          = "work_item.edit_sub_items"
	TransitionWorkItem    = "work_item.transition"
)

// GrantCondition limits a grant to some of the resources in its scope.
type GrantCondition string

const (
	ConditionAll          GrantCondition = "ALL"
	ConditionCreatedByMe  GrantCondition = "CREATED_BY_ME"
	ConditionAssignedToMe GrantCondition = "ASSIGNED_TO_ME"
)

// TargetRule says whether a grant of a permission names one target.
type TargetRule string

const (
	NoTarget TargetRule = "NONE"
	// OptionalTarget is the key of one field. Without it a grant covers every field.
	OptionalTarget TargetRule = "OPTIONAL"
	// RequiredTarget is one transition, "<from status>:<to status>".
	RequiredTarget TargetRule = "REQUIRED"
)

var (
	fieldTarget      = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	transitionTarget = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}:[A-Za-z0-9_-]{1,64}$`)
)

func (r TargetRule) permits(target string) bool {
	switch r {
	case OptionalTarget:
		return target == "" || fieldTarget.MatchString(target)
	case RequiredTarget:
		return transitionTarget.MatchString(target)
	default:
		return target == ""
	}
}

// Grant allows an action on the resources in the scope of an assignment.
type Grant struct {
	Permission string
	Condition  GrantCondition
	// Target is empty for every target, or names one as TargetRule describes.
	Target string
}

func (g Grant) compare(other Grant) int {
	return strings.Compare(g.Permission+"\x00"+string(g.Condition)+"\x00"+g.Target,
		other.Permission+"\x00"+string(other.Condition)+"\x00"+other.Target)
}

// String describes g for the audit trail.
func (g Grant) String() string {
	return strings.TrimSpace(g.Permission + " " + string(g.Condition) + " " + g.Target)
}

func grantDetails(grants []Grant) []string {
	details := make([]string, len(grants))
	for i, g := range grants {
		details[i] = g.String()
	}
	return details
}

// distinctGrants returns grants in order, each once.
func distinctGrants(grants []Grant) []Grant {
	sorted := slices.SortedFunc(slices.Values(grants), Grant.compare)
	return slices.Compact(sorted)
}

// UnknownGrant is UnknownPermission for a grant of a workspace role, which
// clients send under another name than the permissions of the installation.
type UnknownGrant struct{ Grant Grant }

func (e UnknownGrant) Error() string { return fmt.Sprintf("unknown grant %q", e.Grant) }
func (e UnknownGrant) Unwrap() error { return UnknownPermission }

// WorkspacePermission is an action that roles of a workspace can grant.
type WorkspacePermission struct {
	Name       string
	Conditions []GrantCondition
	Target     TargetRule
	// On lists the kinds of resources that the action is taken on. A grant at a
	// scope reaches everything in it, so actions on contents name every scope.
	On []ResourceKind
	// Available is false until the product has the action. Nobody can add such a
	// permission to a role, but presets hold it already.
	Available bool
}

// Group returns the part of the catalog that p belongs to, such as "folder".
func (p WorkspacePermission) Group() string {
	group, _, _ := strings.Cut(p.Name, ".")
	return group
}

// WorkspaceCatalog lists what roles of workspaces can grant.
type WorkspaceCatalog []WorkspacePermission

// NewWorkspaceCatalog returns the catalog of the product.
func NewWorkspaceCatalog() WorkspaceCatalog {
	always := []GrantCondition{ConditionAll}
	conditional := []GrantCondition{ConditionAll, ConditionCreatedByMe, ConditionAssignedToMe}
	whole := []ResourceKind{WorkspaceResource}
	scopes := []ResourceKind{WorkspaceResource, ProjectResource, FolderResource}
	items := append(slices.Clone(scopes), WorkItemResource)
	return WorkspaceCatalog{
		{Name: UpdateWorkspace, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: ManageWorkspaceRoles, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: InviteMembers, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: RemoveMembers, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: AssignWorkspaceRoles, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: ViewFolder, Conditions: always, Target: NoTarget, On: scopes},
		{Name: "folder.create", Conditions: always, Target: NoTarget, On: scopes},
		{Name: "folder.delete", Conditions: always, Target: NoTarget, On: scopes},
		{Name: ViewPage, Conditions: always, Target: NoTarget, On: scopes},
		{Name: "page.create", Conditions: always, Target: NoTarget, On: scopes},
		{Name: "comment.create", Conditions: always, Target: NoTarget, On: items},
		{Name: ViewWorkItem, Conditions: conditional, Target: NoTarget, On: items},
		{Name: ViewWorkItemField, Conditions: conditional, Target: OptionalTarget, On: items},
		{Name: EditWorkItemField, Conditions: conditional, Target: OptionalTarget, On: items},
		{Name: "work_item.create", Conditions: always, Target: NoTarget, On: scopes},
		{Name: EditItemRelationships, Conditions: conditional, Target: NoTarget, On: items},
		{Name: EditSubItems, Conditions: conditional, Target: NoTarget, On: items},
		{Name: TransitionWorkItem, Conditions: conditional, Target: RequiredTarget, On: items},
	}
}

// requireAddable returns UnknownGrant when one of grants is not in the catalog
// and PermissionUnavailable when one that before lacks is not available yet.
func (c WorkspaceCatalog) requireAddable(before, grants []Grant) error {
	permissions := make(map[string]WorkspacePermission, len(c))
	for _, p := range c {
		permissions[p.Name] = p
	}
	held := newGrantSet(before)
	unavailable := false
	for _, g := range grants {
		p, known := permissions[g.Permission]
		if !known || !slices.Contains(p.Conditions, g.Condition) || !p.Target.permits(g.Target) {
			return UnknownGrant{g}
		}
		unavailable = unavailable || !p.Available && !held[g]
	}
	if unavailable {
		return PermissionUnavailable
	}
	return nil
}

// grantSet looks grants up without regard to their number.
type grantSet map[Grant]bool

func newGrantSet(grants []Grant) grantSet {
	set := make(grantSet, len(grants))
	for _, g := range grants {
		set[g] = true
	}
	return set
}

// covers reports whether one grant of s allows all that g does. Several narrow
// conditions together never cover ConditionAll.
func (s grantSet) covers(g Grant) bool {
	return s[g] ||
		s[Grant{g.Permission, ConditionAll, g.Target}] ||
		s[Grant{g.Permission, g.Condition, ""}] ||
		s[Grant{g.Permission, ConditionAll, ""}]
}
