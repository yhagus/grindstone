package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"grindstone/internal/biz"
)

type problem struct {
	Details []detail `json:"details,omitempty"`
	Status  int      `json:"statusCode"`
	Code    string   `json:"errorCode"`
	Message string   `json:"message"`
}

// fieldFailures are the failures that concern fields of a request, with what the
// client is told about each. A failure has one entry per field.
var fieldFailures = []struct {
	failure        biz.Failure
	field, message string
}{
	{biz.UnknownRole, "roleIds", "Unknown role"},
	{biz.UnknownPermission, "permissions", "Unknown permission"},
	{biz.ApprovedDomainsRequired, "approvedDomains", "Add at least one domain"},
	{biz.WorkspaceOwnerRequired, "ownerEmail", "Name the owner"},
	{biz.UnknownFavorite, "favorites", "Unknown favorite"},
	{biz.InvalidDashboardProject, "projectId", "Choose a project only for project dashboards"},
	{biz.InvalidReportWeekday, "weekday", "Choose a weekday only for a weekly schedule"},
	{biz.InvalidReportSource, "reportId", "Choose either a saved report or a dashboard and widget"},
	{biz.InvalidWidget, "widgets", "Choose a saved report or a widget from this dashboard only once"},
	{biz.UnknownMeasure, "measure", "Choose a report measure"},
	{biz.UnexpectedReportCycle, "cycleId", "Leave the cycle empty for this measure"},
	{biz.ReportCycleRequired, "cycleId", "Choose a cycle"},
	{biz.ReportProjectRequired, "projectId", "Choose a project"},
	{biz.UnknownTimeZone, "timeZone", "Unknown time zone"},
	{biz.InvalidWebhookURL, "url", "Use HTTP or HTTPS without credentials, query or fragment"},
	{biz.InvalidWebhookStatus, "statusId", "Choose a workspace status for transitions only"},
	{biz.InvalidPushEndpoint, "endpoint", "Name the https address of the subscription"},
	{biz.InvalidPushKeys, "keys", "Name the keys of the subscription"},
	{biz.ProjectLeadIneligible, "leadId", "Name a member who can see the project"},
	{biz.ProjectAssigneeIneligible, "defaultAssigneeId", "Name a member who can see the project"},
	{biz.UnknownFeatures, "features", "Name every feature once"},
	{biz.UnstorableDefinition, "definition", "Save at most 64 KiB, and no NUL character"},
	{biz.ViewWithoutOwner, "visibility", "Nobody is left to whom the view could belong alone"},
	{biz.AmbiguousPlace, "projectId", "Name at most one of a project, a folder and a list"},
	{biz.AmbiguousPlace, "folderId", "Name at most one of a project, a folder and a list"},
	{biz.AmbiguousPlace, "listId", "Name at most one of a project, a folder and a list"},
	{biz.MisplacedMyWork, "inMyWork", "Name no project, folder or list with it"},
	{biz.SharedMyWork, "visibility", "A view in My Work is personal"},
	{biz.MisplacedGroupLimit, "groupLimit", "Name groupBy, and neither group nor cursor"},
	{biz.UnknownParent, "parentId", "Name a folder of the project that you can open"},
	{biz.UnknownPagePlace, "parentId", "Name a project, folder or page that you can open"},
	{biz.UnknownPageTemplate, "templateId", "Name a template of the workspace or of the project of the page"},
	{biz.UnknownTemplatePage, "pageId", "Name a page that you can open"},
	{biz.OversizedPageTemplate, "templateId", "The template has more content than a page can hold"},
	{biz.UnreadableTemplateContent, "content", "Send a document that the editor of pages can show"},
	{biz.OversizedTemplateContent, "content", "A page cannot hold that much"},
	{biz.AmbiguousTemplateContent, "content", "Send a page or a content, not both"},
	{biz.InvalidPagePeople, "people", "Name each member of the workspace once, and only for a restricted page"},
	{biz.AmbiguousCategory, "isStarted", "Set at most one of the flags"},
	{biz.AmbiguousCategory, "isCompleted", "Set at most one of the flags"},
	{biz.AmbiguousCategory, "isCancelled", "Set at most one of the flags"},
	{biz.StatusCategoryLimit, "name", "The workspace has as many categories as it can"},
	{biz.IncompleteCategoryOrder, "ids", "Name every category once"},
	{biz.ChoiceLimit, "name", "There is no room for one more"},
	{biz.IncompleteChoiceOrder, "ids", "Name every one once"},
	{biz.InvalidTypeSelection, "typeIds", "Name at least one type of the workspace for a restriction, and none without it"},
	{biz.UnknownEstimationValue, "id", "Name a value of the scale once, or leave the ID out for a new one"},
	{biz.EstimationLabelTaken, "label", "Give each value a label of its own"},
	{biz.InvalidEstimationAmount, "amount", "Name a decimal number from 0 for each value, and none for sizes. Custom values have amounts all or none"},
	{biz.UnknownEstimationScale, "scaleId", "Name a scale of the workspace, or nothing for none"},
	{biz.UnknownCustomField, "fieldId", "Name a field of the workspace that you may view"},
	{biz.InvalidFieldValue, "defaultValue", "Name a value that the field can hold here"},
	{biz.StandardFieldKey, "key", "Every work item has a field with this key"},
	{biz.InvalidFieldOptions, "config.options", "Name at least one option for a select, and none for another type"},
	{biz.UnknownFieldOption, "id", "Name an option of the field once, or leave the ID out for a new one"},
	{biz.FieldOptionNameTaken, "name", "Give each option a name of its own"},
	{biz.InvalidFieldCurrency, "config.currency", "Name an ISO 4217 code for a currency, and none for another type"},
	{biz.InvalidFieldDecimals, "config.decimals", "Only number, currency and percentage have decimals"},
	{biz.InvalidFieldMinimum, "config.min", "Name a decimal number that the field can hold. Other types have no limits"},
	{biz.InvalidFieldMaximum, "config.max", "Name a decimal number that the field can hold, not below the smallest. Other types have no limits"},
	{biz.InvalidInitialStatus, "statusId", "Name a status of the list in which work can start"},
	{biz.MissingExpectedStatus, "expectedStatusId", "Name the status that the work item had when you saw it"},
	{biz.UnavailableType, "typeId", "Name a type that the project offers"},
	{biz.UnknownPriority, "priorityId", "Name a priority of the workspace, or nothing for none"},
	{biz.UnknownEstimate, "estimateId", "Name a value of the scale with which the project estimates, or nothing for none"},
	{biz.UnknownLabel, "labelIds", "Name labels of the project"},
	{biz.AssigneeIneligible, "assignees", "Name members who can see the work item"},
	{biz.UnassignedPrimary, "assignees", "The primary assignee has to be one of them"},
	{biz.ItemLabelLimit, "labelIds", "A work item has up to 50 labels"},
	{biz.AssigneeLimit, "assignees", "A work item has up to 50 assignees"},
	{biz.InvalidStartDate, "startDate", "Write a date as YYYY-MM-DD"},
	{biz.InvalidEndDate, "endDate", "Write a date as YYYY-MM-DD, not before the start"},
	{biz.UnknownSetItem, "itemIds", "Name work items of the project that you may view"},
	{biz.InvalidCycleDestination, "destinationId", "Name a cycle of the project that is not closed and starts later"},
	{biz.CycleOwnerIneligible, "ownerId", "Name a member who can see the project"},
	{biz.ModuleMemberIneligible, "memberIds", "Name members who can see the project"},
	{biz.InvalidModuleLink, "url", "Name an http or https address"},
	{biz.InvalidDueDate, "dueDate", "Write a date as YYYY-MM-DD, not before the start"},
	{biz.InvalidReviewLink, "reviewLink", "Name an http or https address"},
	{biz.CommentAssigneeIneligible, "userId", "Name a member who can see what the comment is about"},
	{biz.UnknownThread, "threadId", "Name the comment that started a thread here"},
	{biz.UnknownPassage, "passage", "Select text that is stored on the page"},
	{biz.PassageLimit, "passage", "Too many discussions or work items are about selected text of this page"},
	{biz.InvalidTimeSpans, "intervals", "Name times that end after their start, do not overlap and are over"},
	{biz.InvalidPeriodStart, "from", "Write a date as YYYY-MM-DD"},
	{biz.InvalidPeriodEnd, "to", "Write a date as YYYY-MM-DD, not before the first day and at most 366 days with it"},
	{biz.RecurrenceOver, "endDate", "Name an end after the next date"},
	{biz.InvalidRecurrenceWeekdays, "recurrence.weekdays", "Name days for weekly and for custom weeks, and none for another pattern"},
	{biz.InvalidRecurrenceDay, "recurrence.day", "Name a day for monthly, quarterly and custom months, and none for another pattern"},
	{biz.InvalidRecurrenceMonth, "recurrence.quarterMonth", "Name a month for quarterly, and none for another pattern"},
	{biz.InvalidRecurrenceInterval, "recurrence.interval", "Name an interval for custom, and none for another pattern"},
	{biz.InvalidRecurrenceUnit, "recurrence.unit", "Name a unit for custom, and none for another pattern"},
	{biz.InvalidTimeOfDay, "timeOfDay", "Write a time as HH:MM"},
	{biz.MissingItemTitle, "title", "Name the work items"},
	{biz.InvalidReminderTime, "localTime", "Name a date and time that is yet to come"},
	{biz.UnknownReminderSource, "source", "Name a work item or a page that you can view, or a comment of it"},
	{biz.UnknownCursor, "cursor", "Name the nextCursor of a page"},
	{biz.InvalidInverseName, "inverseName", "Name the other direction of a directional kind differently, and leave it out for another one"},
	{biz.UnknownRelationshipKind, "kindId", "Name a kind of relationship of the workspace"},
	{biz.UnavailableLinkedItem, "itemId", "Name another work item of the workspace that you can see"},
	{biz.WorkItemDraftLimit, "values", "You have as many drafts as you can. Create or delete one first"},
	{biz.UnstorableValues, "values", "Save less text, and none with a NUL character"},
	{biz.ParentInTemplate, "parentId", "Templates and recurring work items have no parent"},
	{biz.UnknownDraft, "draftId", "Name one of your drafts"},
	{biz.UnknownTemplate, "templateId", "Name a template that the list offers"},
	{biz.UnavailableParent, "parentId", "Name a work item of the same project that you can see"},
	{biz.InvalidTypeReplacement, "typeReplacements", "Lead from a type in the preview to one that the project offers"},
	{biz.InvalidMoveTarget, "listId", "Name another list than the present one"},
	{biz.RelationshipLimit, "itemId", "One of the work items has as many relationships as it can"},
	{biz.UnknownRelationshipKey, "item.relationships", "Name kinds of relationships of the workspace"},
	{biz.WorkflowStatusLimit, "name", "The workflow has as many statuses as it can"},
	{biz.IncompleteStatusOrder, "ids", "Name every status once"},
	{biz.UnknownStatus, "statusIds", "Name statuses of the workflow"},
	{biz.InvalidRetirement, "statuses", "Name statuses of the workflow, each with a replacement that stays"},
	{biz.InvalidStatusReplacement, "statusReplacements", "Lead from a status of the former workflow to one of the next"},
	{biz.UnknownWorkflow, "workflowId", "Name a workflow of the workspace"},
	{biz.UnknownStatusCategory, "categoryId", "Name a category of the workspace"},
	{biz.UnknownFromStatus, "fromStatusId", "Name a status of the workflow"},
	{biz.UnknownToStatus, "toStatusId", "Name a status of the workflow"},
	{biz.TransitionToItself, "toStatusId", "Name another status than the first"},
	{biz.WorkflowTransitionLimit, "toStatusId", "The workflow has as many transitions as it can"},
	{biz.OtherWorkflow, "listId", "Name a list with this effective workflow"},
	{biz.UnknownSubItemStatus, "statusId", "Name a status of the workflow"},
	{biz.InvalidRequirementKey, "key", "Name what this kind of requirement is about, such as a custom field of the workspace, or nothing when it needs no key"},
	{biz.MisplacedApprovalPolicy, "approval", "Name the steps and material fields of an approval, and leave them out for another kind"},
	{biz.InvalidRequirementName, "name", "Only a custom field has a name, of up to 100 characters"},
	{biz.MalformedTrigger, "event", "Name what this kind of event needs and nothing else"},
	{biz.MisplacedExclusion, "projectId", "Name a place below that of the rule"},
	{biz.MisplacedExclusion, "folderId", "Name a place below that of the rule"},
	{biz.MisplacedExclusion, "listId", "Name a place below that of the rule"},
	{biz.UnknownTransition, "transitionId", "Name a transition of the workflow"},
	{biz.UnavailableDestination, "listId", "Name a list of the project that you can open"},
	{biz.UncreatableDestination, "listId", "Name a list of the project in which you may create work items"},
	{biz.MissingIntakeMessage, "message", "Say what is missing, or why you reject the request"},
	{biz.MisplacedIntakeSnooze, "snoozedUntil", "Name the end of a snooze, and none for another status"},
	{biz.MisplacedIntakeDuplicate, "duplicateRequestId", "Name either a request or a work item for a duplicate, and none for another status"},
	{biz.MisplacedIntakeDuplicate, "duplicateItemId", "Name either a request or a work item for a duplicate, and none for another status"},
	{biz.UnavailableDuplicateRequest, "duplicateRequestId", "Name another request that you can read"},
	{biz.UnavailableDuplicateItem, "duplicateItemId", "Name a work item that you can see"},
	{biz.IncompleteTriageOrder, "ids", "Name every status once"},
	{biz.UnwantedAttachments, "withAttachments", "The form asks for no files"},
	{biz.UnknownIntakeQuestion, "id", "Name a question of the form once, or leave the ID out for a new one"},
	{biz.AmbiguousIntakeQuestion, "type", "Name a type, or a field and neither a type nor a config"},
	{biz.UnavailableQuestionField, "fieldId", "Name once a field of the list that you may view, and that refers to no people or work items"},
	{biz.UnavailableTransition, "toStatusId", "Name a status to which the workflow leads from the present one"},
	{biz.UnknownApprovalStep, "step", "Name a step of the submission"},
	{biz.MisplacedReason, "reason", "Say why you reject it, and leave the reason out of an approval"},
	{biz.UnknownGrantedRole, "roleId", "Name a role of the workspace"},
	{biz.RoleGrantLimit, "conditions", "The role has as many grants as it can"},
}

// entryLists are the paths of the lists in a request that a biz.RefusedEntry is about.
var entryLists = map[biz.EntryKind]string{
	biz.StatusEntry:          "statuses",
	biz.GrantChangeEntry:     "changes",
	biz.RequirementEntry:     "requirements",
	biz.OptionEntry:          "config.options",
	biz.EstimationValueEntry: "values",
	biz.ActivationEntry:      "fields",
	biz.SubItemEntry:         "item.children",
	biz.ModuleLinkEntry:      "links",
	biz.EditedItemEntry:      "items",
	biz.IntakeQuestionEntry:  "questions",
}

// asViolations returns err, or what it says about fields of the request.
func asViolations(err error) error {
	// It wraps UnknownPermission, which concerns another field.
	if _, ok := errors.AsType[biz.UnknownGrant](err); ok {
		return violations{"grants": {"Unknown permission, condition or target"}}
	}
	prefix := ""
	// An entry can have a list of its own, such as a question with options.
	for refused, ok := errors.AsType[biz.RefusedEntry](err); ok; refused, ok = errors.AsType[biz.RefusedEntry](refused.Err) {
		prefix += fmt.Sprintf("%s.%d.", entryLists[refused.Kind], refused.Index)
	}
	if _, ok := errors.AsType[biz.RefusedTemplateValues](err); ok {
		prefix = "values."
	}
	if _, ok := errors.AsType[biz.RefusedDefinition](err); ok {
		prefix = "definition."
	}
	if _, ok := errors.AsType[biz.RefusedChanges](err); ok {
		prefix = "changes."
	}
	found := violations{}
	if refused, ok := errors.AsType[biz.RefusedValues](err); ok {
		addRefusedValues(found, prefix+"customFields", refused)
	}
	if refused, ok := errors.AsType[biz.RefusedAnswers](err); ok {
		for id, failure := range refused {
			found.add("answers."+id, answerFailures[failure])
		}
	}
	if refused, ok := errors.AsType[biz.RefusedMoveValues](err); ok {
		addRefusedValues(found, "fieldValues", biz.RefusedValues(refused))
	}
	if refused, ok := errors.AsType[biz.RefusedQuery](err); ok {
		for _, p := range refused {
			found.add(prefix+p.Position(), queryFailures[p.Failure])
		}
	}
	if refused, ok := errors.AsType[biz.RefusedReferences](err); ok {
		if refused.Mentions {
			found.add(prefix+refused.Field, "Mention people who can see the work item")
		}
		if refused.Attachments {
			found.add(prefix+refused.Field, "Refer to completed files of the work item")
		}
	}
	for _, f := range fieldFailures {
		if errors.Is(err, f.failure) {
			found.add(prefix+f.field, f.message)
		}
	}
	if len(found) > 0 {
		return found
	}
	return err
}

// valueFailures are what the client is told about a value of a custom field.
var valueFailures = map[biz.Failure]string{
	biz.FieldValueRequired: "Fill in this field",
	biz.InvalidFieldValue:  "Name a value that the field can hold here",
	biz.Forbidden:          "You may not fill in this field. Send null to leave it out",
}

// answerFailures are what the client is told about an answer in an intake request.
var answerFailures = map[biz.Failure]string{
	biz.FieldValueRequired:    "Answer this question",
	biz.InvalidFieldValue:     "Give an answer that the question can take",
	biz.UnknownIntakeQuestion: "Name a question of the form",
}

// addRefusedValues names each custom field below the member of the request that holds the
// values, except those that the caller may not view.
func addRefusedValues(found violations, member string, refused biz.RefusedValues) {
	for key, failure := range refused {
		if key == "" {
			found.add(member, "Fill in a field that you may not view")
		} else {
			found.add(member+"."+key, valueFailures[failure])
		}
	}
}

// queryFailures are what the client is told about a part of a query.
var queryFailures = map[biz.Failure]string{
	biz.UnknownQueryField:        "Name a field that you may view",
	biz.UnsupportedOperator:      "Name an operator that the field supports",
	biz.WrongOperandCount:        "Name as many operands as the operator needs",
	biz.InvalidOperand:           "Name a value that the field can be compared with",
	biz.MalformedExpression:      "Name exactly one of all, any and condition, with at least one entry",
	biz.ExpressionTooDeep:        "Put a condition into at most 5 groups",
	biz.ExpressionTooLarge:       "Name at most 100 conditions",
	biz.UnsortableField:          "Name a field that has an order",
	biz.UngroupableField:         "Name a field that has groups",
	biz.UnknownGroup:             "Name the value of a group of the field in groupBy",
	biz.UnknownRelationshipKind:  "Name a directional kind of relationship of the workspace",
	biz.MalformedSchedule:        "Name either from and to, or undated as true",
	biz.InvalidScheduleDay:       "Name a day as YYYY-MM-DD",
	biz.ReversedSchedule:         "Name a day that is not before from",
	biz.MissingGrant:             "Add the grants that this needs",
	biz.UnknownReference:         "Name something of the workspace that you may see",
	biz.PersonalOperand:          "Name a person, because a rule has no viewer",
	biz.MalformedTrigger:         "Name what this kind of trigger needs and nothing else",
	biz.MalformedAction:          "Name what this kind of action needs and nothing else",
	biz.UntriggeringField:        "Name a field that can start a rule",
	biz.MisplacedExclusion:       "Name one project, folder or list below the place of the rule",
	biz.ReviewerIneligible:       "Name somebody else who can see the work item",
	biz.ReviewerRoleUnavailable:  "Name a role that somebody else holds where the work item is",
	biz.ThresholdOutOfReach:      "Name at most as many approvals as there are people who can decide",
	biz.StepsMissing:             "Name at least one step",
	biz.StepsChosen:              "Leave the steps out, because the transition brings its own",
	biz.PolicyReviewerIneligible: "Name a member of the workspace",
	biz.PolicyRoleUnknown:        "Name a role of the workspace",
	biz.UnknownMaterialField:     "Name a field that a form for the work item edits, such as a custom field of the workspace",
	biz.ScheduleTooLong:          "Name at most 400 days, from and to included",
}

func describe(err error) problem {
	err = asViolations(err)
	var fields violations
	if errors.As(err, &fields) {
		return problem{fields.details(), 400, "VALIDATION_FAILED", fields.Error()}
	}
	var failure biz.Failure
	errors.As(err, &failure)
	p := problem{Code: string(failure)}
	if unmet, ok := errors.AsType[biz.UnmetRequirements](err); ok {
		p.Details = requirementDetails(unmet)
	}
	if unconfirmed, ok := errors.AsType[biz.UnconfirmedSubItems](err); ok {
		p.Details = []detail{{Field: "confirmed", Errors: []string{"Accept the unfinished sub-items"}, UnfinishedSubItems: describeItems(unconfirmed.Unfinished)}}
	}
	if elsewhere, ok := errors.AsType[biz.ActiveElsewhere](err); ok {
		p.Details = []detail{{Field: "cycleId", Errors: []string{"Take the work items out of their active cycle first"}, ConflictingItems: describeItems(elsewhere.Items)}}
	}
	if refused, ok := errors.AsType[biz.RefusedEdits](err); ok {
		p.Details = refusedEditDetails(refused)
	}
	if unmapped, ok := errors.AsType[biz.UnmappedMove](err); ok {
		p.Details = unmappedDetails(unmapped)
	}
	switch failure {
	case badRequest, biz.InvalidToken, biz.InvalidCurrentPassword, biz.AttachmentTypeNotAllowed, biz.AttachmentTooLarge:
		p.Status, p.Message = 400, "Bad request"
	case biz.Unauthenticated, biz.InvalidCredentials, biz.InvalidRefresh:
		p.Status, p.Message = 401, "Unauthorized"
	case biz.Forbidden, biz.NoIdentity, biz.IdentityRequired, biz.IdentityUnavailable, biz.EmailNotVerified, biz.RegistrationClosed,
		biz.EmailDomainNotAllowed, biz.LocalSignInDisabled, biz.DelegationExceeded:
		p.Status, p.Message = 403, "Forbidden"
	case biz.NotFound:
		p.Status, p.Message = 404, "Not found"
	case biz.JobChanged, biz.EmailTaken, biz.RoleNameTaken, biz.CannotDeleteSelf, biz.LastAdministrator, biz.RoleProtected,
		biz.RegistrationModeUnavailable, biz.SignInProviderRequired, biz.InvitationUnavailable, biz.PushUnavailable,
		biz.WorkspaceChanged, biz.WorkspaceOwnerIneligible, biz.WorkspaceSlugReserved, biz.WorkspaceSlugTaken,
		biz.WorkspaceOwnerProtected, biz.WorkspaceMemberExists, biz.WorkspaceInvitationClosed,
		biz.WorkspaceSuccessorIneligible, biz.RoleChanged, biz.RoleInUse, biz.AssignmentsChanged,
		biz.PermissionUnavailable, biz.ProjectIdentifierTaken, biz.ProjectChanged, biz.ProjectArchived, biz.PublicSharingDisabled,
		biz.TreeChanged, biz.PageChanged, biz.PageOwnerExcluded, biz.HiddenSubPages, biz.PageTemplateChanged, biz.PageVersionNamed, biz.PageVersionUnusable, biz.PageExportTooLarge, biz.MoveIntoDescendant, biz.MoveOutsideProject, biz.RestoreParentUnavailable,
		biz.StatusCategoryChanged, biz.StatusCategoryNameTaken, biz.StatusCategoryInUse,
		biz.WorkItemTypeChanged, biz.WorkItemTypeNameTaken, biz.WorkItemTypeInUse, biz.PriorityInUse, biz.PriorityChanged, biz.PriorityNameTaken,
		biz.RelationshipKindChanged, biz.RelationshipKindNameTaken, biz.RelationshipKindInUse, biz.RelationshipExists, biz.ParentCycle, biz.WorkItemArchived, biz.HiddenSubItems,
		biz.EstimationScaleChanged, biz.EstimationScaleNameTaken, biz.EstimationScaleInUse, biz.EstimationValueInUse,
		biz.CycleChanged, biz.CyclesOverlap, biz.CycleAlreadyActive, biz.CycleNotPlanned, biz.CycleClosed, biz.CycleNotActive, biz.CycleNotClosed, biz.CycleAlreadyTransferred, biz.WorkItemInActiveCycle, biz.ParallelCyclesInUse,
		biz.IntakeFormChanged, biz.IntakeFormArchived, biz.IntakeDestinationUnavailable, biz.IntakeAttachmentRequired,
		biz.IntakeRequestChanged, biz.IntakeTransitionNotAllowed, biz.IntakeDuplicateCycle, biz.TriageStatusChanged, biz.TriageStatusNameTaken,
		biz.ModuleChanged, biz.ModuleArchived, biz.CommentChanged, biz.ReminderDelivered,
		biz.TimeEntryChanged, biz.TimeTrackingDisabled, biz.TimerAlreadyOpen, biz.TimerAlreadyRunning, biz.TimerNotRunning, biz.TimerNotPaused, biz.TimerNotStopped, biz.RecurringItemChanged, biz.RecurringItemPaused,
		biz.ExportLimit, biz.ExportNotReady, biz.ExportOutdated,
		biz.TimesheetTooLarge, biz.TimesheetExportLimit, biz.TimesheetExportNotReady, biz.TimesheetExportOutdated,
		biz.LabelChanged, biz.LabelNameTaken, biz.WorkItemChanged, biz.ListWithoutWorkflow, biz.WorkItemDraftChanged, biz.WorkItemDraftUsed, biz.WorkItemTemplateChanged, biz.SavedViewChanged, biz.DashboardChanged, biz.SavedViewNotPublishable, biz.AutomationRuleChanged, biz.ApprovalChanged, biz.ApprovalOpen, biz.ApprovalStepNotOpen, biz.ApprovalDecided, biz.ApprovalOutOfReach, biz.ApprovalAlreadyMet, biz.StatusEffectMismatch,
		biz.CustomFieldChanged, biz.CustomFieldKeyTaken, biz.CustomFieldInUse, biz.FieldConfigurationChanged,
		biz.WorkflowChanged, biz.WorkflowNameTaken, biz.WorkflowInUse, biz.StatusNameTaken, biz.TransitionExists, biz.ImpactChanged, biz.StatusReplacementRequired, biz.MoveMappingRequired, biz.MoveHiddenSubItems, biz.WorkItemEditsRefused,
		biz.AttachmentQuotaExceeded, biz.AttachmentLimit, biz.AttachmentNotUploaded, biz.AttachmentMismatch, biz.AttachmentExpired, biz.AttachmentComplete,
		biz.WebhookPending, biz.StatusChanged, biz.TransitionRequirementsUnmet, biz.ConfirmationRequired:
		p.Status, p.Message = 409, "Conflict"
	case biz.RateLimited:
		p.Status, p.Message = 429, "Too many requests"
	case biz.Unavailable, biz.PageExportBusy:
		p.Status, p.Message = 503, "Service unavailable"
	default:
		p.Status, p.Code, p.Message = 500, "INTERNAL_ERROR", "Internal server error"
	}
	return p
}

// requirementDetails names each unmet requirement in words and as the client can show it
// in its own language.
func requirementDetails(unmet biz.UnmetRequirements) []detail {
	details := make([]detail, len(unmet.Requirements))
	for i, r := range unmet.Requirements {
		var message string
		switch {
		case r.Hidden:
			message = "Fill in a field that you may not view"
		case r.Kind == biz.RequiredField:
			message = "Fill in the field " + r.Key
		case r.Kind == biz.RequiredCustomField:
			message = "Fill in " + r.Name
		case r.Kind == biz.RequiredRelationship:
			message = "Add a relationship of the kind " + r.Key
		case r.Kind == biz.RequiredReviewLink:
			message = "Add a link to the review"
		case r.Kind == biz.ChildrenFinished:
			message = "Finish all sub-items"
		case r.Kind == biz.RequiredApproval:
			message = "Get the approval of the reviewers"
		}
		details[i] = detail{Field: "statusId", Errors: []string{message},
			Requirement: &unmetRequirement{ID: r.ID, Kind: string(r.Kind), Key: r.Key, Name: r.Name, IsHidden: r.Hidden}}
		if r.Kind == biz.ChildrenFinished {
			details[i].UnfinishedSubItems = describeItems(unmet.Unfinished)
		}
		if r.Kind == biz.RequiredApproval {
			details[i].Requirement.ApprovalState = string(unmet.Approval)
		}
	}
	return details
}

// unmappedDetails names each member of the request that has to decide something.
func unmappedDetails(unmapped biz.UnmappedMove) []detail {
	open := violations{}
	if unmapped.Statuses {
		open.add("statusReplacements", "Name a replacement for each status in the preview")
	}
	if unmapped.Types {
		open.add("typeReplacements", "Name a replacement for each type in the preview")
	}
	for _, key := range unmapped.Fields {
		open.add("fieldValues."+key, "Name a value for the work items that lack one")
	}
	if unmapped.HiddenField {
		open.add("fieldValues", "The destination requires a value in a field that you may not view")
	}
	if unmapped.Loss {
		open.add("acceptDiscarded", "Accept what the work items lose")
	}
	return open.details()
}

// editFailures are what the client is told about a work item that stops a change of several,
// where the failure has no details of its own.
var editFailures = map[string]string{
	string(biz.NotFound):         "Name a work item that you can see",
	string(biz.Forbidden):        "You may not make this change here",
	string(biz.StatusChanged):    "The status changed after you saw it",
	string(biz.WorkItemChanged):  "The work item changed after you saw it",
	string(biz.ProjectArchived):  "The project is archived",
	string(biz.WorkItemArchived): "The work item is archived",
}

// refusedEditDetails says of each work item in the request that stops the change what
// describe would say of it alone.
func refusedEditDetails(refused biz.RefusedEdits) []detail {
	var details []detail
	for _, entry := range refused {
		at, p := fmt.Sprintf("%s.%d", entryLists[entry.Kind], entry.Index), describe(entry)
		if len(p.Details) == 0 {
			p.Details = []detail{{Field: at, Errors: []string{cmp.Or(editFailures[p.Code], p.Message)}}}
		}
		for _, d := range p.Details {
			if d.Field != at && !strings.HasPrefix(d.Field, at+".") {
				d.Field = at + "." + d.Field
			}
			d.Code = p.Code
			details = append(details, d)
		}
	}
	return details
}

func describeItems(s biz.KnownItems) *knownItems {
	described := &knownItems{Items: make([]knownItem, len(s.Visible)), Total: s.Total, HiddenCount: s.Hidden}
	for i, item := range s.Visible {
		described.Items[i] = knownItem(item)
	}
	return described
}

// respond describes err for a response and logs an internal error, the one
// kind whose cause the response hides, so operators can find it by the
// request's correlation fields.
func respond(ctx context.Context, err error) problem {
	p := describe(err)
	if p.Status == http.StatusInternalServerError {
		slog.ErrorContext(ctx, "internal error", "error", err)
	}
	return p
}

// retryExportAfter is how many seconds a client waits after PAGE_EXPORT_BUSY. Most exports take less.
const retryExportAfter = "5"

func encodeError(w http.ResponseWriter, r *http.Request, err error) {
	p := respond(r.Context(), err)
	w.Header().Set("Content-Type", "application/json")
	if p.Code == string(biz.PageExportBusy) {
		w.Header().Set("Retry-After", retryExportAfter)
	}
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p) // the status is sent; the client went away
}
