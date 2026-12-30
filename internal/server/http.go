package server

import (
	"bytes"
	"encoding/json"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v3/transport"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	authv1 "grindstone/api/auth/v1"
	healthv1 "grindstone/api/health/v1"
	invitationv1 "grindstone/api/invitation/v1"
	publicv1 "grindstone/api/public/v1"
	rolev1 "grindstone/api/role/v1"
	settingsv1 "grindstone/api/settings/v1"
	storagev1 "grindstone/api/storage/v1"
	workspacev1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
	"grindstone/internal/service"
)

// NewHTTPServer serves services at addr, giving each request timeout to
// finish. observer runs outermost, then the guard's browser controls. live takes
// over the connections that ask for live updates.
func NewHTTPServer(addr string, timeout time.Duration, services Services, docsEnabled bool, guard Guard, observer Observer, live *Live) *khttp.Server {
	health, auth, roles := services.Health, services.Auth, services.Roles
	missing := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { encodeError(w, r, biz.NotFound) })
	srv := khttp.NewServer(
		khttp.Address(addr), khttp.Timeout(timeout), khttp.Filter(append([]khttp.FilterFunc{observer.http}, guard.filters()...)...), khttp.Middleware(observer.operation, guard.clientAddress, guard.throttle, authorize(auth.Auth, services.PersonalTokens.Tokens), validate), khttp.ErrorEncoder(encodeError), khttp.ResponseEncoder(encodeResponse),
		khttp.RequestDecoder(decodeBody), khttp.RequestVarsDecoder(decodeVars), khttp.RequestQueryDecoder(decodeQuery),
		khttp.NotFoundHandler(missing), khttp.MethodNotAllowedHandler(missing),
	)
	rolev1.RegisterRoleServiceHTTPServer(srv, roles)
	rolev1.RegisterPermissionServiceHTTPServer(srv, &service.PermissionService{})
	authv1.RegisterAuthServiceHTTPServer(srv, auth)
	authv1.RegisterPreferencesServiceHTTPServer(srv, services.Preferences)
	authv1.RegisterPushServiceHTTPServer(srv, services.Push)
	authv1.RegisterUserServiceHTTPServer(srv, services.Users)
	authv1.RegisterSessionServiceHTTPServer(srv, &service.SessionService{Auth: auth.Auth})
	settingsv1.RegisterSystemServiceHTTPServer(srv, services.System)
	settingsv1.RegisterJobServiceHTTPServer(srv, services.Jobs)
	settingsv1.RegisterSettingsServiceHTTPServer(srv, services.Settings)
	storagev1.RegisterStorageServiceHTTPServer(srv, services.Storage)
	invitationv1.RegisterInvitationServiceHTTPServer(srv, services.Invitations)
	workspacev1.RegisterWebhookServiceHTTPServer(srv, services.Webhooks)
	workspacev1.RegisterPersonalTokenServiceHTTPServer(srv, services.PersonalTokens)
	workspacev1.RegisterServiceAccountServiceHTTPServer(srv, services.Memberships)
	workspacev1.RegisterWorkspaceServiceHTTPServer(srv, services.Workspaces)
	workspacev1.RegisterMembershipServiceHTTPServer(srv, services.Memberships)
	workspacev1.RegisterProjectServiceHTTPServer(srv, services.Projects)
	workspacev1.RegisterTreeServiceHTTPServer(srv, services.Trees)
	workspacev1.RegisterPageServiceHTTPServer(srv, services.Pages)
	publicv1.RegisterPublicPageServiceHTTPServer(srv, services.PublicPages)
	publicv1.RegisterPublicViewServiceHTTPServer(srv, services.PublicViews)
	publicv1.RegisterPublicIntakeServiceHTTPServer(srv, services.PublicIntake)
	workspacev1.RegisterPageAttachmentServiceHTTPServer(srv, services.PageAttachments)
	workspacev1.RegisterPageTemplateServiceHTTPServer(srv, services.PageTemplates)
	workspacev1.RegisterPageVersionServiceHTTPServer(srv, services.PageVersions)
	workspacev1.RegisterTrashServiceHTTPServer(srv, services.Trash)
	workspacev1.RegisterStatusCategoryServiceHTTPServer(srv, services.StatusCategories)
	workspacev1.RegisterWorkItemTypeServiceHTTPServer(srv, services.WorkItemTypes)
	workspacev1.RegisterWorkItemPriorityServiceHTTPServer(srv, services.WorkItemPriorities)
	workspacev1.RegisterEstimationScaleServiceHTTPServer(srv, services.EstimationScales)
	workspacev1.RegisterAnalyticsServiceHTTPServer(srv, services.Analytics)
	workspacev1.RegisterReportingDashboardServiceHTTPServer(srv, services.Analytics)
	workspacev1.RegisterProgressServiceHTTPServer(srv, services.Progress)
	workspacev1.RegisterCycleServiceHTTPServer(srv, services.Cycles)
	workspacev1.RegisterModuleServiceHTTPServer(srv, services.Modules)
	workspacev1.RegisterIntakeFormServiceHTTPServer(srv, services.IntakeForms)
	workspacev1.RegisterIntakeRequestServiceHTTPServer(srv, services.IntakeRequests)
	workspacev1.RegisterIntakeReviewServiceHTTPServer(srv, services.IntakeReviews)
	workspacev1.RegisterTriageStatusServiceHTTPServer(srv, services.TriageStatuses)
	workspacev1.RegisterIntakeAttachmentServiceHTTPServer(srv, services.IntakeAttachments)
	workspacev1.RegisterRelationshipKindServiceHTTPServer(srv, services.RelationshipKinds)
	workspacev1.RegisterProjectWorkItemServiceHTTPServer(srv, services.ProjectWorkItems)
	workspacev1.RegisterCustomFieldServiceHTTPServer(srv, services.CustomFields)
	workspacev1.RegisterFieldActivationServiceHTTPServer(srv, services.FieldActivations)
	workspacev1.RegisterWorkItemServiceHTTPServer(srv, services.WorkItems)
	workspacev1.RegisterRelationshipServiceHTTPServer(srv, services.Relationships)
	workspacev1.RegisterAttachmentServiceHTTPServer(srv, services.Attachments)
	workspacev1.RegisterCommentServiceHTTPServer(srv, services.Comments)
	workspacev1.RegisterTimeEntryServiceHTTPServer(srv, services.TimeEntries)
	workspacev1.RegisterTimesheetServiceHTTPServer(srv, services.Timesheets)
	workspacev1.RegisterFileExportServiceHTTPServer(srv, services.FileExports)
	workspacev1.RegisterPageCommentServiceHTTPServer(srv, services.PageComments)
	workspacev1.RegisterInboxServiceHTTPServer(srv, services.Inbox)
	workspacev1.RegisterReminderServiceHTTPServer(srv, services.Reminders)
	workspacev1.RegisterNotificationSettingsServiceHTTPServer(srv, services.Notifications)
	workspacev1.RegisterWorkItemDraftServiceHTTPServer(srv, services.WorkItemDrafts)
	workspacev1.RegisterSavedViewServiceHTTPServer(srv, services.SavedViews)
	workspacev1.RegisterSearchServiceHTTPServer(srv, services.Search)
	workspacev1.RegisterAutomationServiceHTTPServer(srv, services.Automations)
	workspacev1.RegisterApprovalServiceHTTPServer(srv, services.Approvals)
	workspacev1.RegisterWorkItemTemplateServiceHTTPServer(srv, services.WorkItemTemplates)
	workspacev1.RegisterRecurringWorkItemServiceHTTPServer(srv, services.RecurringWorkItems)
	workspacev1.RegisterWorkItemMoveServiceHTTPServer(srv, services.WorkItemMoves)
	workspacev1.RegisterWorkflowServiceHTTPServer(srv, services.Workflows)
	workspacev1.RegisterNavigationServiceHTTPServer(srv, services.Navigations)
	workspacev1.RegisterWorkItemDisplayServiceHTTPServer(srv, services.WorkItemDisplays)
	workspacev1.RegisterWorkspaceRoleServiceHTTPServer(srv, services.WorkspaceRoles)
	healthv1.RegisterHealthServiceHTTPServer(srv, health)
	srv.Handle(livePath, live.handler(guard, observer))
	srv.Handle(pageLivePath, live.pageHandler(guard, observer))
	if docsEnabled {
		registerDocs(srv)
	}
	if observer.ExposeMetrics {
		srv.Handle("/metrics", observer.metrics())
	}
	return srv
}

// creations are the operations that answer 201 although others answer a POST
// with the same view and 200.
var creations = []string{workspacev1.OperationWorkspaceServiceCreateWorkspace, workspacev1.OperationProjectServiceCreateProject,
	workspacev1.OperationTreeServiceCreateFolder, workspacev1.OperationTreeServiceCreateList, workspacev1.OperationPageServiceCreatePage, workspacev1.OperationPageVersionServiceCreatePageVersion, workspacev1.OperationWorkflowServiceCreateWorkflow,
	workspacev1.OperationWorkItemServiceCreateWorkItem, workspacev1.OperationCommentServiceConvertComment, workspacev1.OperationTimeEntryServiceCreateTimeEntry, workspacev1.OperationPageCommentServiceConvertPageComment, workspacev1.OperationTimeEntryServiceStartTimer, workspacev1.OperationRecurringWorkItemServiceCreateRecurringWorkItem, workspacev1.OperationTimesheetServiceCreateTimesheetExport, workspacev1.OperationPageCommentServiceCreatePageWorkItem, workspacev1.OperationCycleServiceCreateCycle, workspacev1.OperationModuleServiceCreateModule, workspacev1.OperationAttachmentServiceCreateAttachment, workspacev1.OperationPageAttachmentServiceCreatePageAttachment,
	workspacev1.OperationIntakeFormServiceCreateIntakeForm, workspacev1.OperationIntakeRequestServiceCreateIntakeRequest, workspacev1.OperationIntakeAttachmentServiceCreateIntakeAttachment,
	workspacev1.OperationSavedViewServiceCreateSavedView, workspacev1.OperationSavedViewServiceDuplicateSavedView}

func encodeResponse(w http.ResponseWriter, r *http.Request, value any) error {
	switch value.(type) {
	case *workspacev1.RevokeIncomingWebhookResponse, *workspacev1.RedeliverWebhookEventResponse, *workspacev1.DisableWebhookResponse, *workspacev1.RevokeServiceAccountResponse, *workspacev1.RevokePersonalTokenResponse,
		*workspacev1.DeleteReportScheduleResponse, *workspacev1.DeleteDashboardResponse, *workspacev1.DeleteReportResponse, *authv1.DeleteUserResponse, *authv1.RevokeUserSessionResponse, *rolev1.DeleteRoleResponse, *invitationv1.RevokeInvitationResponse, *workspacev1.RemoveMemberResponse, *workspacev1.LeaveWorkspaceResponse, *workspacev1.WithdrawWorkspaceInvitationResponse, *workspacev1.DeleteWorkspaceRoleResponse, *workspacev1.DeleteProjectResponse, *workspacev1.DeleteFolderResponse, *workspacev1.DeleteListResponse, *workspacev1.DeleteWorkItemResponse, *workspacev1.DeletePageResponse, *workspacev1.CancelPageUploadResponse, *workspacev1.CancelIntakeUploadResponse, *workspacev1.DeletePageTemplateResponse, *workspacev1.DeletePageVersionResponse, *workspacev1.VisitPageResponse, *workspacev1.RestoreDeletionResponse, *workspacev1.PurgeDeletionResponse, *workspacev1.DeleteStatusCategoryResponse, *workspacev1.DeleteWorkItemTypeResponse, *workspacev1.DeleteWorkItemPriorityResponse, *workspacev1.DeleteEstimationScaleResponse, *workspacev1.DeleteCycleResponse, *workspacev1.RemoveCycleItemResponse, *workspacev1.DeleteModuleResponse, *workspacev1.RemoveModuleItemResponse, *workspacev1.DeleteRelationshipKindResponse, *workspacev1.DeleteRelationshipResponse, *workspacev1.DeleteWorkItemDraftResponse, *workspacev1.DeleteWorkItemTemplateResponse, *workspacev1.DeleteRecurringWorkItemResponse, *workspacev1.CancelUploadResponse, *workspacev1.DeleteCommentResponse, *workspacev1.DeleteTimeEntryResponse, *workspacev1.DeletePageCommentResponse, *workspacev1.CancelReminderResponse, *workspacev1.DeleteSavedViewResponse, *workspacev1.DeleteAutomationRuleResponse, *workspacev1.DeleteLabelResponse, *workspacev1.DeleteCustomFieldResponse, *workspacev1.DeleteWorkflowResponse, *workspacev1.DeleteWorkflowTransitionResponse, *authv1.LogoutResponse, *authv1.SavePushSubscriptionResponse, *authv1.DeletePushSubscriptionResponse, *authv1.RevokeOtherSessionsResponse, *authv1.RevokeMySessionResponse, *authv1.VerifyEmailResponse, *authv1.ResetPasswordResponse, *authv1.ChangePasswordResponse:
		w.WriteHeader(http.StatusNoContent)
		_, err := w.Write(nil)
		return err
	case *authv1.ResendVerificationResponse, *authv1.ForgotPasswordResponse:
		w.WriteHeader(http.StatusAccepted)
		_, err := w.Write(nil)
		return err
	}
	if file, ok := value.(*workspacev1.ExportPageResponse); ok {
		return encodeFile(w, file.ContentType, file.FileName, file.Content)
	}
	msg := value.(proto.Message)
	data, err := (protojson.MarshalOptions{EmitUnpopulated: true}).Marshal(msg)
	if err != nil {
		return err
	}
	if data, err = unwrapLists(msg.ProtoReflect().Descriptor(), data); err != nil {
		return err
	}
	// Only non-paginated list responses use bare arrays.
	fields := msg.ProtoReflect().Descriptor().Fields()
	if fields.Len() == 1 && fields.Get(0).Name() == "items" && fields.Get(0).IsList() {
		var wrapper struct{ Items json.RawMessage }
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return err
		}
		data = wrapper.Items
	}
	w.Header().Set("Content-Type", "application/json")
	switch value.(type) {
	case *workspacev1.IssueIncomingWebhookResponse, *workspacev1.CreateWebhookResponse, *workspacev1.IssueServiceAccountResponse, *workspacev1.IssuePersonalTokenResponse:
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusCreated)
	case *workspacev1.RotateWebhookResponse, *workspacev1.DashboardView, *workspacev1.ListDashboardsResponse, *workspacev1.AttachmentUpload, *workspacev1.AttachmentDownload, *workspacev1.TimesheetDownload:
		// Whoever has the link in it can use it, so no proxy or browser keeps the reply.
		w.Header().Set("Cache-Control", "no-store")
	}
	switch value.(type) {
	case *workspacev1.ReportScheduleView, *workspacev1.DashboardSummary, *workspacev1.ReportSummary, *workspacev1.FileExportView, *rolev1.RoleView, *authv1.UserView, *invitationv1.IssueInvitationResponse, *workspacev1.WorkspaceInvitationView, *workspacev1.WorkspaceRoleView, *workspacev1.StatusCategoryView, *workspacev1.WorkItemTypeView, *workspacev1.WorkItemPriorityView, *workspacev1.EstimationScaleView, *workspacev1.RelationshipKindView, *workspacev1.RelationshipView, *workspacev1.LabelView, *workspacev1.CustomFieldView, *workspacev1.CommentView, *workspacev1.IntakeMessageView, *workspacev1.Reminder, *workspacev1.WorkItemDraftView, *workspacev1.WorkItemTemplateView, *workspacev1.PageTemplateView, *workspacev1.AutomationRule, *workspacev1.ApprovalRequestView:
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		}
	case *workspacev1.WorkspaceView, *workspacev1.ProjectView, *workspacev1.NodeView, *workspacev1.PageView, *workspacev1.PageVersionView, *workspacev1.SavedView, *workspacev1.WorkflowView, *workspacev1.WorkItemView, *workspacev1.CycleView, *workspacev1.ModuleView, *workspacev1.IntakeFormView, *workspacev1.IntakeRequestView, *workspacev1.AttachmentUpload, *workspacev1.TimeEntryView, *workspacev1.RecurringWorkItemView, *workspacev1.TimesheetExportView:
		// Other operations answer a POST with something that exists already.
		if tr, ok := transport.FromServerContext(r.Context()); ok && slices.Contains(creations, tr.Operation()) {
			w.WriteHeader(http.StatusCreated)
		}
	}
	_, err = w.Write(data)
	return err
}

// encodeFile replies with a file that a browser saves under name. What is in it depends on the caller, so
// no proxy or browser keeps it.
func encodeFile(w http.ResponseWriter, contentType, name string, content []byte) error {
	h := w.Header()
	h.Set("Content-Type", contentType)
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Length", strconv.Itoa(len(content)))
	_, err := w.Write(content)
	return err
}

// unwrapLists replaces each list wrapper in the JSON of a message with a bare array, as
// requests write it. A wrapper lets a reply leave a list out instead of showing it empty.
func unwrapLists(desc protoreflect.MessageDescriptor, data []byte) ([]byte, error) {
	if !holdsListWrapper(desc, map[protoreflect.FullName]bool{}) {
		return data, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return json.Marshal(unwrapped(desc, value))
}

// holdsListWrapper reports whether a message has a list wrapper at any depth. known are the
// messages that were looked at already.
func holdsListWrapper(desc protoreflect.MessageDescriptor, known map[protoreflect.FullName]bool) bool {
	if known[desc.FullName()] {
		return false
	}
	known[desc.FullName()] = true
	for i := range desc.Fields().Len() {
		if child := ownMessage(desc.Fields().Get(i)); child != nil && (listWrapper(child) || holdsListWrapper(child, known)) {
			return true
		}
	}
	return false
}

// ownMessage returns the message in a field, or nil for a scalar, a map and what Protobuf
// itself defines.
func ownMessage(fd protoreflect.FieldDescriptor) protoreflect.MessageDescriptor {
	if fd.Message() == nil || fd.IsMap() || fd.Message().ParentFile().Package() == "google.protobuf" {
		return nil
	}
	return fd.Message()
}

func unwrapped(desc protoreflect.MessageDescriptor, value any) any {
	object, ok := value.(map[string]any)
	if !ok {
		return value
	}
	for key, member := range object {
		child := ownMessage(desc.Fields().ByJSONName(key))
		if child == nil {
			continue
		}
		if listWrapper(child) {
			wrapper, _ := member.(map[string]any)
			member = wrapper["values"]
			child = ownMessage(child.Fields().Get(0))
		}
		if items, isList := member.([]any); isList && child != nil {
			for i, item := range items {
				items[i] = unwrapped(child, item)
			}
		} else if child != nil {
			member = unwrapped(child, member)
		}
		object[key] = member
	}
	return object
}
