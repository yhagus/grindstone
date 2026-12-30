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
	CreateProject         = "project.create"
	UpdateProject         = "project.update"
	DeleteProject         = "project.delete"
	ViewFolder            = "folder.view"
	CreateFolder          = "folder.create"
	UpdateFolder          = "folder.update"
	DeleteFolder          = "folder.delete"
	CreateList            = "list.create"
	UpdateList            = "list.update"
	DeleteList            = "list.delete"
	PurgeTrash            = "trash.purge"
	ManageWorkflows       = "workflow.manage"
	ConfigureWorkItems    = "work_item.configure"
	ManageFields          = "field.manage"
	ManageCycles          = "cycle.manage"
	ManageModules         = "module.manage"
	ViewIntake            = "intake.view"
	SubmitIntake          = "intake.submit"
	ManageIntake          = "intake.manage"
	TriageIntake          = "intake.triage"
	PublishIntake         = "intake.publish"
	ViewAutomations       = "automation.view"
	ManageAutomations     = "automation.manage"
	ViewPage              = "page.view"
	CreatePage            = "page.create"
	CommentPage           = "page.comment"
	EditPage              = "page.edit"
	SharePage             = "page.share"
	DeletePage            = "page.delete"
	PublishPage           = "page.publish"
	PublishView           = "view.publish"
	CreateComment         = "comment.create"
	ModerateComments      = "comment.moderate"
	TrackTime             = "time_entry.create"
	ViewOthersTime        = "time_entry.view_others"
	EditOthersTime        = "time_entry.edit_others"
	ManageRecurringItems  = "recurring_work_item.manage"
	ExportTimesheets      = "timesheet.export"
	ExportWorkItems       = "work_item.export"
	CreateAttachment      = "attachment.create"
	RequestApproval       = "approval.request"
	ViewWorkItem          = "work_item.view"
	CreateWorkItem        = "work_item.create"
	ViewWorkItemField     = "work_item.view_field"
	EditWorkItemField     = "work_item.edit_field"
	EditItemRelationships = "work_item.edit_relationships"
	EditSubItems          = "work_item.edit_sub_items"
	ArchiveWorkItem       = "work_item.archive"
	DeleteWorkItem        = "work_item.delete"
	TransitionWorkItem    = "work_item.transition"
)

// GrantCondition limits a grant to some of the resources in its scope.
type GrantCondition string

const (
	ConditionAll          GrantCondition = "ALL"
	ConditionCreatedByMe  GrantCondition = "CREATED_BY_ME"
	ConditionAssignedToMe GrantCondition = "ASSIGNED_TO_ME"
)

// everyCondition holds the conditions in the order in which clients see them.
var everyCondition = []GrantCondition{ConditionAll, ConditionCreatedByMe, ConditionAssignedToMe}

// orderedConditions returns those of conditions that exist, once and in the order of
// everyCondition, never nil.
func orderedConditions(conditions []GrantCondition) []GrantCondition {
	ordered := []GrantCondition{}
	for _, c := range everyCondition {
		if slices.Contains(conditions, c) {
			ordered = append(ordered, c)
		}
	}
	return ordered
}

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
	fieldTarget    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	transitionPair = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}:[A-Za-z0-9_-]{1,64}$`)
)

func (r TargetRule) permits(target string) bool {
	switch r {
	case OptionalTarget:
		return target == "" || fieldTarget.MatchString(target)
	case RequiredTarget:
		return transitionPair.MatchString(target)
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
	conditional := everyCondition
	whole := []ResourceKind{WorkspaceResource}
	projects := []ResourceKind{WorkspaceResource, ProjectResource}
	scopes := []ResourceKind{WorkspaceResource, ProjectResource, FolderResource}
	items := append(slices.Clone(scopes), WorkItemResource)
	return WorkspaceCatalog{
		{Name: UpdateWorkspace, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: ManageWorkspaceRoles, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: InviteMembers, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: RemoveMembers, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: AssignWorkspaceRoles, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: CreateProject, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: UpdateProject, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: DeleteProject, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: ViewFolder, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: CreateFolder, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: UpdateFolder, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: DeleteFolder, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: CreateList, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: UpdateList, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: DeleteList, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: PurgeTrash, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: ManageWorkflows, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: ConfigureWorkItems, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: ManageFields, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: ManageCycles, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: ManageModules, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: ViewIntake, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: SubmitIntake, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: ManageIntake, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: TriageIntake, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: PublishIntake, Conditions: always, Target: NoTarget, On: projects, Available: true},
		{Name: ViewAutomations, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: ManageAutomations, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: ViewPage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: CreatePage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: CommentPage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: EditPage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: SharePage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: DeletePage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: PublishPage, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: PublishView, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: CreateComment, Conditions: always, Target: NoTarget, On: items, Available: true},
		{Name: ModerateComments, Conditions: always, Target: NoTarget, On: items, Available: true},
		{Name: TrackTime, Conditions: always, Target: NoTarget, On: items, Available: true},
		{Name: ViewOthersTime, Conditions: always, Target: NoTarget, On: items, Available: true},
		{Name: EditOthersTime, Conditions: always, Target: NoTarget, On: items, Available: true},
		{Name: ManageRecurringItems, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: ExportTimesheets, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: ExportWorkItems, Conditions: always, Target: NoTarget, On: whole, Available: true},
		{Name: CreateAttachment, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: RequestApproval, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: ViewWorkItem, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: ViewWorkItemField, Conditions: conditional, Target: OptionalTarget, On: items, Available: true},
		{Name: EditWorkItemField, Conditions: conditional, Target: OptionalTarget, On: items, Available: true},
		{Name: CreateWorkItem, Conditions: always, Target: NoTarget, On: scopes, Available: true},
		{Name: EditItemRelationships, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: EditSubItems, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: ArchiveWorkItem, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: DeleteWorkItem, Conditions: conditional, Target: NoTarget, On: items, Available: true},
		{Name: TransitionWorkItem, Conditions: conditional, Target: RequiredTarget, On: items, Available: true},
	}
}

// permission returns the entry behind g. known is false when the catalog has none
// that allows the condition and the target of g.
func (c WorkspaceCatalog) permission(g Grant) (p WorkspacePermission, known bool) {
	i := slices.IndexFunc(c, func(p WorkspacePermission) bool { return p.Name == g.Permission })
	if i < 0 {
		return WorkspacePermission{}, false
	}
	return c[i], slices.Contains(c[i].Conditions, g.Condition) && c[i].Target.permits(g.Target)
}

// countsIn reports whether g allows anything on a scope of that kind or in it. A
// grant to manage roles, for example, only counts in the whole workspace.
func (c WorkspaceCatalog) countsIn(kind ScopeKind, g Grant) bool {
	return slices.ContainsFunc(c, func(p WorkspacePermission) bool {
		return p.Name == g.Permission && slices.Contains(p.On, ResourceKind(kind))
	})
}

// requireAddable returns UnknownGrant when one of grants is not in the catalog
// and PermissionUnavailable when one that before lacks is not available yet.
func (c WorkspaceCatalog) requireAddable(before, grants []Grant) error {
	held := newGrantSet(before)
	unavailable := false
	for _, g := range grants {
		p, known := c.permission(g)
		if !known {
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
