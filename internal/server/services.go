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
	System             *service.SystemService
	Jobs               *service.JobService
	Settings           *service.SettingsService
	Invitations        *service.InvitationService
	Webhooks           *service.WebhookService
	PersonalTokens     *service.PersonalTokenService
	Workspaces         *service.WorkspaceService
	Memberships        *service.MembershipService
	WorkspaceRoles     *service.WorkspaceRoleService
	Projects           *service.ProjectService
	Trees              *service.TreeService
	Pages              *service.PageService
	PublicPages        *service.PublicPageService
	PublicViews        *service.PublicViewService
	PublicIntake       *service.PublicIntakeService
	PageAttachments    *service.PageAttachmentService
	PageTemplates      *service.PageTemplateService
	PageVersions       *service.PageVersionService
	Trash              *service.TrashService
	StatusCategories   *service.StatusCategoryService
	TriageStatuses     *service.TriageStatusService
	WorkItemTypes      *service.WorkItemTypeService
	WorkItemPriorities *service.WorkItemPriorityService
	Relationships      *service.RelationshipService
	Attachments        *service.AttachmentService
	Comments           *service.CommentService
	TimeEntries        *service.TimeEntryService
	Timesheets         *service.TimesheetService
	FileExports        *service.FileExportService
	PageComments       *service.PageCommentService
	Inbox              *service.InboxService
	Reminders          *service.ReminderService
	Notifications      *service.NotificationSettingsService
	Push               *service.PushService
	Storage            *service.StorageService
	WorkItemMoves      *service.WorkItemMoveService
	WorkItemDrafts     *service.WorkItemDraftService
	SavedViews         *service.SavedViewService
	Search             *service.SearchService
	Automations        *service.AutomationService
	Approvals          *service.ApprovalService
	WorkItemTemplates  *service.WorkItemTemplateService
	RecurringWorkItems *service.RecurringWorkItemService
	RelationshipKinds  *service.RelationshipKindService
	EstimationScales   *service.EstimationScaleService
	Analytics          *service.AnalyticsService
	Progress           *service.ProgressService
	Cycles             *service.CycleService
	Modules            *service.ModuleService
	IntakeForms        *service.IntakeFormService
	IntakeRequests     *service.IntakeRequestService
	IntakeReviews      *service.IntakeReviewService
	IntakeAttachments  *service.IntakeAttachmentService
	ProjectWorkItems   *service.ProjectWorkItemService
	CustomFields       *service.CustomFieldService
	FieldActivations   *service.FieldActivationService
	WorkItems          *service.WorkItemService
	Workflows          *service.WorkflowService
	Navigations        *service.NavigationService
	WorkItemDisplays   *service.WorkItemDisplayService
	Preferences        *service.PreferencesService
}
