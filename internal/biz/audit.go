package biz

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
)

// AuditAction names an audited security operation.
type AuditAction string

// Audited operations.
const (
	AuditLogin                       AuditAction = "auth.login"
	AuditRefresh                     AuditAction = "auth.refresh"
	AuditRefreshReuse                AuditAction = "auth.refresh_reuse"
	AuditIdentitySelect              AuditAction = "auth.identity_select"
	AuditAccessDenied                AuditAction = "auth.access_denied"
	AuditSessionRevoke               AuditAction = "session.revoke"
	AuditSessionRevokeOthers         AuditAction = "session.revoke_others"
	AuditPasswordChange              AuditAction = "password.change"
	AuditPasswordResetRequest        AuditAction = "password.reset_request"
	AuditPasswordReset               AuditAction = "password.reset"
	AuditRoleCreate                  AuditAction = "role.create"
	AuditRoleUpdate                  AuditAction = "role.update"
	AuditRoleDelete                  AuditAction = "role.delete"
	AuditUserCreate                  AuditAction = "user.create"
	AuditUserUpdate                  AuditAction = "user.update"
	AuditUserDelete                  AuditAction = "user.delete"
	AuditUserIdentityUpdate          AuditAction = "user.identity_update"
	AuditGeneralUpdate               AuditAction = "settings.general_update"
	AuditAdmissionUpdate             AuditAction = "settings.admission_update"
	AuditPublicSharingUpdate         AuditAction = "settings.public_sharing_update"
	AuditInvitationIssue             AuditAction = "invitation.issue"
	AuditInvitationRevoke            AuditAction = "invitation.revoke"
	AuditInvitationAccept            AuditAction = "invitation.accept"
	AuditWorkspaceCreate             AuditAction = "workspace.create"
	AuditWorkspaceUpdate             AuditAction = "workspace.update"
	AuditWorkspaceMemberRemove       AuditAction = "workspace.member_remove"
	AuditWorkspaceLeave              AuditAction = "workspace.leave"
	AuditWorkspaceInvitationIssue    AuditAction = "workspace.invitation_issue"
	AuditWorkspaceInvitationWithdraw AuditAction = "workspace.invitation_withdraw"
	AuditWorkspaceInvitationAccept   AuditAction = "workspace.invitation_accept"
	AuditWorkspaceTransferOwnership  AuditAction = "workspace.transfer_ownership"
	AuditWorkspaceRoleCreate         AuditAction = "workspace.role_create"
	AuditWorkspaceRoleDuplicate      AuditAction = "workspace.role_duplicate"
	AuditWorkspaceRoleUpdate         AuditAction = "workspace.role_update"
	AuditWorkspaceRoleDelete         AuditAction = "workspace.role_delete"
	AuditWorkspaceAssignmentsReplace AuditAction = "workspace.assignments_replace"
	AuditProjectCreate               AuditAction = "project.create"
	AuditProjectUpdate               AuditAction = "project.update"
	AuditProjectArchive              AuditAction = "project.archive"
	AuditProjectUnarchive            AuditAction = "project.unarchive"
	AuditProjectDelete               AuditAction = "project.delete"
	AuditFolderCreate                AuditAction = "folder.create"
	AuditFolderUpdate                AuditAction = "folder.update"
	AuditFolderMove                  AuditAction = "folder.move"
	AuditFolderRestrict              AuditAction = "folder.restrict"
	AuditFolderDelete                AuditAction = "folder.delete"
	AuditListCreate                  AuditAction = "list.create"
	AuditListUpdate                  AuditAction = "list.update"
	AuditListMove                    AuditAction = "list.move"
	AuditListDelete                  AuditAction = "list.delete"
	AuditPageCreate                  AuditAction = "page.create"
	AuditPageUpdate                  AuditAction = "page.update"
	AuditPageMove                    AuditAction = "page.move"
	AuditPageShare                   AuditAction = "page.share"
	AuditPageDelete                  AuditAction = "page.delete"
	AuditPagePublish                 AuditAction = "page.publish"
	AuditPageWithdraw                AuditAction = "page.withdraw"
	AuditPageAttach                  AuditAction = "page.attach"
	AuditPageTemplateCreate          AuditAction = "page_template.create"
	AuditPageTemplateUpdate          AuditAction = "page_template.update"
	AuditPageTemplateDelete          AuditAction = "page_template.delete"
	AuditPageVersionCreate           AuditAction = "page.version_create"
	AuditPageVersionRename           AuditAction = "page.version_rename"
	AuditPageVersionRestore          AuditAction = "page.version_restore"
	AuditPageVersionDelete           AuditAction = "page.version_delete"
	AuditPageVersionSettingsUpdate   AuditAction = "page.version_settings_update"
	AuditStatusCategoryCreate        AuditAction = "status_category.create"
	AuditStatusCategoryUpdate        AuditAction = "status_category.update"
	AuditStatusCategoryReorder       AuditAction = "status_category.reorder"
	AuditStatusCategoryDelete        AuditAction = "status_category.delete"
	AuditWorkItemTypeCreate          AuditAction = "work_item_type.create"
	AuditWorkItemTypeUpdate          AuditAction = "work_item_type.update"
	AuditWorkItemTypeReorder         AuditAction = "work_item_type.reorder"
	AuditWorkItemTypeDelete          AuditAction = "work_item_type.delete"
	AuditPriorityCreate              AuditAction = "work_item_priority.create"
	AuditPriorityUpdate              AuditAction = "work_item_priority.update"
	AuditPriorityReorder             AuditAction = "work_item_priority.reorder"
	AuditPriorityDelete              AuditAction = "work_item_priority.delete"
	AuditEstimationScaleCreate       AuditAction = "estimation_scale.create"
	AuditEstimationScaleUpdate       AuditAction = "estimation_scale.update"
	AuditEstimationScaleDelete       AuditAction = "estimation_scale.delete"
	AuditProjectTypesSelect          AuditAction = "project.work_item_types_select"
	AuditProjectEstimationSelect     AuditAction = "project.estimation_select"
	AuditProjectCycleSettings        AuditAction = "project.cycle_settings"
	AuditCycleCreate                 AuditAction = "cycle.create"
	AuditCycleUpdate                 AuditAction = "cycle.update"
	AuditCycleDelete                 AuditAction = "cycle.delete"
	AuditCycleStart                  AuditAction = "cycle.start"
	AuditCycleClose                  AuditAction = "cycle.close"
	AuditCycleTransfer               AuditAction = "cycle.transfer"
	AuditCycleAddItems               AuditAction = "cycle.add_items"
	AuditCycleRemoveItem             AuditAction = "cycle.remove_item"
	AuditIntakeFormCreate            AuditAction = "intake_form.create"
	AuditIntakeFormUpdate            AuditAction = "intake_form.update"
	AuditIntakeFormArchive           AuditAction = "intake_form.archive"
	AuditIntakeFormUnarchive         AuditAction = "intake_form.unarchive"
	AuditIntakeRequestCreate         AuditAction = "intake_request.create"
	AuditIntakeRequestSubmit         AuditAction = "intake_request.submit"
	AuditIntakeRequestAttach         AuditAction = "intake_request.attach"
	AuditIntakeRequestTriage         AuditAction = "intake_request.triage"
	AuditIntakeRequestAccept         AuditAction = "intake_request.accept"
	AuditIntakeRequestReply          AuditAction = "intake_request.reply"
	AuditIntakeRequestWake           AuditAction = "intake_request.wake"
	AuditTriageStatusUpdate          AuditAction = "triage_status.update"
	AuditTriageStatusReorder         AuditAction = "triage_status.reorder"
	AuditModuleCreate                AuditAction = "module.create"
	AuditModuleUpdate                AuditAction = "module.update"
	AuditModuleArchive               AuditAction = "module.archive"
	AuditModuleUnarchive             AuditAction = "module.unarchive"
	AuditModuleDelete                AuditAction = "module.delete"
	AuditModuleAddItems              AuditAction = "module.add_items"
	AuditModuleRemoveItem            AuditAction = "module.remove_item"
	AuditLabelCreate                 AuditAction = "label.create"
	AuditLabelUpdate                 AuditAction = "label.update"
	AuditLabelDelete                 AuditAction = "label.delete"
	AuditWorkItemCreate              AuditAction = "work_item.create"
	AuditWorkItemUpdate              AuditAction = "work_item.update"
	AuditWorkItemLink                AuditAction = "work_item.link"
	AuditWorkItemUnlink              AuditAction = "work_item.unlink"
	AuditWorkItemAttach              AuditAction = "work_item.attach"
	AuditCommentCreate               AuditAction = "comment.create"
	AuditCommentUpdate               AuditAction = "comment.update"
	AuditCommentDelete               AuditAction = "comment.delete"
	AuditCommentReact                AuditAction = "comment.react"
	AuditCommentPin                  AuditAction = "comment.pin"
	AuditCommentResolve              AuditAction = "comment.resolve"
	AuditCommentAssign               AuditAction = "comment.assign"
	AuditCommentConvert              AuditAction = "comment.convert"
	AuditTimeEntryCreate             AuditAction = "time_entry.create"
	AuditTimerStart                  AuditAction = "time_entry.start"
	AuditTimerPause                  AuditAction = "time_entry.pause"
	AuditTimerResume                 AuditAction = "time_entry.resume"
	AuditTimerStop                   AuditAction = "time_entry.stop"
	AuditTimeEntryUpdate             AuditAction = "time_entry.update"
	AuditTimeEntryDelete             AuditAction = "time_entry.delete"
	AuditApprovalRequest             AuditAction = "approval.request"
	AuditApprovalResubmit            AuditAction = "approval.resubmit"
	AuditApprovalWithdraw            AuditAction = "approval.withdraw"
	AuditApprovalDecide              AuditAction = "approval.decide"
	AuditWorkItemChangeParent        AuditAction = "work_item.change_parent"
	AuditWorkItemMove                AuditAction = "work_item.move"
	AuditWorkItemArchive             AuditAction = "work_item.archive"
	AuditWorkItemUnarchive           AuditAction = "work_item.unarchive"
	AuditWorkItemDelete              AuditAction = "work_item.delete"
	AuditTemplateCreate              AuditAction = "work_item_template.create"
	AuditTemplateUpdate              AuditAction = "work_item_template.update"
	AuditTemplateDelete              AuditAction = "work_item_template.delete"
	AuditRecurringItemCreate         AuditAction = "recurring_work_item.create"
	AuditRecurringItemUpdate         AuditAction = "recurring_work_item.update"
	AuditRecurringItemPause          AuditAction = "recurring_work_item.pause"
	AuditRecurringItemResume         AuditAction = "recurring_work_item.resume"
	AuditRecurringItemDelete         AuditAction = "recurring_work_item.delete"
	AuditRecurringItemRetry          AuditAction = "recurring_work_item.retry"
	AuditTimesheetExport             AuditAction = "timesheet.export"
	AuditSavedViewCreate             AuditAction = "saved_view.create"
	AuditSavedViewUpdate             AuditAction = "saved_view.update"
	AuditSavedViewDelete             AuditAction = "saved_view.delete"
	AuditSavedViewPublish            AuditAction = "saved_view.publish"
	AuditSavedViewWithdraw           AuditAction = "saved_view.withdraw"
	AuditIntakeFormPublish           AuditAction = "intake_form.publish"
	AuditIntakeFormWithdraw          AuditAction = "intake_form.withdraw"
	AuditAutomationRuleCreate        AuditAction = "automation_rule.create"
	AuditAutomationRuleUpdate        AuditAction = "automation_rule.update"
	AuditAutomationRuleDelete        AuditAction = "automation_rule.delete"
	AuditAutomationRuleExclude       AuditAction = "automation_rule.exclude"
	AuditAutomationRuleInclude       AuditAction = "automation_rule.include"
	AuditRelationshipKindCreate      AuditAction = "relationship_kind.create"
	AuditRelationshipKindUpdate      AuditAction = "relationship_kind.update"
	AuditRelationshipKindDelete      AuditAction = "relationship_kind.delete"
	AuditCustomFieldCreate           AuditAction = "custom_field.create"
	AuditCustomFieldUpdate           AuditAction = "custom_field.update"
	AuditCustomFieldDelete           AuditAction = "custom_field.delete"
	AuditProjectFieldsUpdate         AuditAction = "project.fields_update"
	AuditListFieldsUpdate            AuditAction = "list.fields_update"
	AuditWorkflowCreate              AuditAction = "workflow.create"
	AuditWorkflowUpdate              AuditAction = "workflow.update"
	AuditWorkflowDelete              AuditAction = "workflow.delete"
	AuditWorkflowStatusCreate        AuditAction = "workflow_status.create"
	AuditWorkflowStatusUpdate        AuditAction = "workflow_status.update"
	AuditWorkflowStatusReorder       AuditAction = "workflow_status.reorder"
	AuditWorkflowStatusRetire        AuditAction = "workflow_status.retire"
	AuditWorkflowTransitionCreate    AuditAction = "workflow_transition.create"
	AuditWorkflowTransitionRequire   AuditAction = "workflow_transition.requirements_update"
	AuditWorkflowTransitionDelete    AuditAction = "workflow_transition.delete"
	AuditTransitionGrantsUpdate      AuditAction = "workflow_transition.grants_update"
	AuditTrashRestore                AuditAction = "trash.restore"
	AuditTrashPurge                  AuditAction = "trash.purge"
	AuditTrashExpire                 AuditAction = "trash.expire"
	AuditTrashSettingsUpdate         AuditAction = "trash.settings_update"
)

// AuditOutcome says whether an audited operation succeeded.
type AuditOutcome string

const (
	AuditSuccess AuditOutcome = "success"
	AuditFailure AuditOutcome = "failure"
)

// Kinds of audit event targets.
const (
	TargetUser       = "user"
	TargetRole       = "role"
	TargetSession    = "session"
	TargetSettings   = "settings"
	TargetInvitation = "invitation"
	TargetWorkspace  = "workspace"
)

// AuditContext is who made a request and how to find it in other telemetry.
// Every field may be empty.
type AuditContext struct {
	ActorID, SessionID, IP, RequestID, TraceID string
}

// AuditEvent records one security operation. It never holds credentials,
// raw tokens or links: Details carry only values such as permission names,
// role IDs, field names and counts.
type AuditEvent struct {
	ID         string
	OccurredAt time.Time
	Action     AuditAction
	Outcome    AuditOutcome
	// Reason is the failure code of a failed operation.
	Reason string
	AuditContext
	TargetType, TargetID string
	Details              map[string]any
}

// AuditRepo keeps audit events for investigation.
type AuditRepo interface {
	AppendAudit(ctx context.Context, e AuditEvent) error
}

// auditWriteTimeout bounds the store write that follows an audited operation.
const auditWriteTimeout = 5 * time.Second

// Auditor logs and stores audit events. A nil *Auditor records nothing.
type Auditor struct {
	Repo AuditRepo
	// Logger receives every event; nil means slog.Default().
	Logger *slog.Logger
	// Context reads the actor and request correlation of a request context.
	// It may be nil.
	Context func(context.Context) AuditContext
}

// Result records e with the outcome of err: success when err is nil,
// otherwise failure with err's failure code. Fields of e's AuditContext that
// are empty are filled from the request. Recording never fails the
// operation: a store error is logged.
func (a *Auditor) Result(ctx context.Context, e AuditEvent, err error) {
	if a == nil {
		return
	}
	e.Outcome = AuditSuccess
	if err != nil {
		e.Outcome, e.Reason = AuditFailure, failureCode(err)
	}
	a.record(ctx, e)
}

func (a *Auditor) record(ctx context.Context, e AuditEvent) {
	logger := a.Logger
	if logger == nil {
		logger = slog.Default()
	}
	id, err := uuid.NewV7()
	if err != nil {
		logger.ErrorContext(ctx, "audit event lost", "action", string(e.Action), "error", err)
		return
	}
	e.ID, e.OccurredAt = id.String(), time.Now().UTC()
	if a.Context != nil {
		e.AuditContext = fill(e.AuditContext, a.Context(ctx))
	}
	logger.LogAttrs(ctx, slog.LevelInfo, "audit", auditAttrs(e)...)
	if a.Repo == nil {
		return
	}
	// Store the event even when the client has gone away.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), auditWriteTimeout)
	defer cancel()
	if err := a.Repo.AppendAudit(ctx, e); err != nil {
		logger.ErrorContext(ctx, "audit event not stored", "audit_id", e.ID, "action", string(e.Action), "error", err)
	}
}

// fill returns own with its empty fields taken from request.
func fill(own, request AuditContext) AuditContext {
	pick := func(a, b string) string {
		if a != "" {
			return a
		}
		return b
	}
	return AuditContext{
		ActorID:   pick(own.ActorID, request.ActorID),
		SessionID: pick(own.SessionID, request.SessionID),
		IP:        pick(own.IP, request.IP),
		RequestID: pick(own.RequestID, request.RequestID),
		TraceID:   pick(own.TraceID, request.TraceID),
	}
}

// failureCode returns err's application failure code, hiding other errors'
// text, which may carry data.
func failureCode(err error) string {
	if f, ok := errors.AsType[Failure](err); ok {
		return string(f)
	}
	return "INTERNAL"
}

// auditAttrs lists e's non-empty fields as log attributes, leaving the
// request and trace IDs to the logger, which adds them from the context.
// Details form a group so the logger's redaction also applies to their keys.
func auditAttrs(e AuditEvent) []slog.Attr {
	attrs := []slog.Attr{slog.String("audit_id", e.ID), slog.String("action", string(e.Action)), slog.String("outcome", string(e.Outcome))}
	for _, f := range []struct{ key, value string }{
		{"reason", e.Reason}, {"actor_id", e.ActorID}, {"session_id", e.SessionID},
		{"target_type", e.TargetType}, {"target_id", e.TargetID}, {"ip", e.IP},
	} {
		if f.value != "" {
			attrs = append(attrs, slog.String(f.key, f.value))
		}
	}
	if len(e.Details) > 0 {
		var details []any
		for _, k := range slices.Sorted(maps.Keys(e.Details)) {
			details = append(details, slog.Any(k, e.Details[k]))
		}
		attrs = append(attrs, slog.Group("details", details...))
	}
	return attrs
}
