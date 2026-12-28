package server

import "grindstone/internal/service"

// Services holds the application services that every transport serves. To add
// a service, add its field here, construct it in cmd/server/main.go and
// register it in NewHTTPServer and, in dual-transport projects, NewGRPCServer.
type Services struct {
	Health             *service.HealthService
	Auth               *service.AuthService
	Users              *service.UserService
	Roles              *service.RoleService
	Settings           *service.SettingsService
	Invitations        *service.InvitationService
	Workspaces         *service.WorkspaceService
	Memberships        *service.MembershipService
	WorkspaceRoles     *service.WorkspaceRoleService
	Projects           *service.ProjectService
	Trees              *service.TreeService
	Trash              *service.TrashService
	StatusCategories   *service.StatusCategoryService
	WorkItemTypes      *service.WorkItemTypeService
	WorkItemPriorities *service.WorkItemPriorityService
	Relationships      *service.RelationshipService
	Attachments        *service.AttachmentService
	Storage            *service.StorageService
	WorkItemMoves      *service.WorkItemMoveService
	WorkItemDrafts     *service.WorkItemDraftService
	SavedViews         *service.SavedViewService
	WorkItemTemplates  *service.WorkItemTemplateService
	RelationshipKinds  *service.RelationshipKindService
	ProjectWorkItems   *service.ProjectWorkItemService
	CustomFields       *service.CustomFieldService
	FieldActivations   *service.FieldActivationService
	WorkItems          *service.WorkItemService
	Workflows          *service.WorkflowService
	Navigations        *service.NavigationService
	WorkItemDisplays   *service.WorkItemDisplayService
	Preferences        *service.PreferencesService
}
