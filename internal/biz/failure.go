package biz

import "fmt"

// Failure identifies an application failure independently of the transport.
// Its text is the error code clients receive.
type Failure string

func (f Failure) Error() string { return string(f) }

// The failures the business and data layers report. internal/server maps
// each to a response status; any other error is an internal error.
const (
	// NotFound reports that the addressed resource does not exist.
	NotFound Failure = "NOT_FOUND"
	// PushUnavailable rejects a browser that asks for push messages while the installation
	// has no key for them.
	PushUnavailable Failure = "PUSH_UNAVAILABLE"
	// InvalidPushEndpoint rejects an address for push messages that is no plain https one.
	InvalidPushEndpoint Failure = "INVALID_PUSH_ENDPOINT"
	// InvalidPushKeys rejects keys of a browser for which nothing can be encrypted.
	InvalidPushKeys Failure = "INVALID_PUSH_KEYS"
	// Unauthenticated rejects a request without a valid access token.
	Unauthenticated Failure = "AUTH_UNAUTHENTICATED"
	// Forbidden rejects a request the caller may not make.
	Forbidden Failure = "AUTH_FORBIDDEN"
	// NoIdentity rejects a sign-in when the user has no enabled identity that
	// the sign-in provider permits.
	NoIdentity Failure = "AUTH_NO_IDENTITY"
	// IdentityRequired rejects privileged work before the user chose which
	// identity the session acts under.
	IdentityRequired Failure = "AUTH_IDENTITY_REQUIRED"
	// IdentityUnavailable rejects the choice of an identity that the user does
	// not hold, that is disabled or that the sign-in provider does not permit.
	IdentityUnavailable Failure = "AUTH_IDENTITY_UNAVAILABLE"
	// InvalidCredentials rejects a sign-in with an unknown email or wrong password.
	InvalidCredentials Failure = "AUTH_INVALID_CREDENTIALS"
	// EmailNotVerified rejects a sign-in before the account proved its email
	// address, when verification is required.
	EmailNotVerified Failure = "AUTH_EMAIL_NOT_VERIFIED"
	// RegistrationClosed rejects a registration before the seed created the
	// first administrator, and while visitors need an invitation.
	RegistrationClosed Failure = "AUTH_REGISTRATION_CLOSED"
	// EmailDomainNotAllowed rejects a registration outside the approved domains.
	EmailDomainNotAllowed Failure = "AUTH_EMAIL_DOMAIN_NOT_ALLOWED"
	// LocalSignInDisabled rejects what leads to a sign-in with email and
	// password while the installation does not allow one.
	LocalSignInDisabled Failure = "AUTH_LOCAL_SIGN_IN_DISABLED"
	// ApprovedDomainsRequired rejects restricting registration to no domain.
	ApprovedDomainsRequired Failure = "APPROVED_DOMAINS_REQUIRED"
	// RegistrationModeUnavailable rejects a registration mode that the mail
	// configuration does not support.
	RegistrationModeUnavailable Failure = "REGISTRATION_MODE_UNAVAILABLE"
	// SignInProviderRequired stops disabling local sign-in while no active
	// Administrator could sign in through another provider.
	SignInProviderRequired Failure = "SIGN_IN_PROVIDER_REQUIRED"
	// InvitationUnavailable rejects issuing and accepting invitations outside
	// local mail mode.
	InvitationUnavailable Failure = "INVITATION_UNAVAILABLE"
	// WorkspaceChanged rejects an edit that started from an earlier state of the
	// workspace.
	WorkspaceChanged Failure = "WORKSPACE_CHANGED"
	// WorkspaceOwnerRequired rejects a workspace that an Administrator creates
	// without naming its owner.
	WorkspaceOwnerRequired Failure = "WORKSPACE_OWNER_REQUIRED"
	// WorkspaceOwnerIneligible rejects an owner without an account or an enabled
	// Staff identity. It does not say which.
	WorkspaceOwnerIneligible Failure = "WORKSPACE_OWNER_INELIGIBLE"
	// WorkspaceSlugReserved rejects an address the application uses itself.
	WorkspaceSlugReserved Failure = "WORKSPACE_SLUG_RESERVED"
	// WorkspaceSlugTaken rejects an address another workspace has or had.
	WorkspaceSlugTaken Failure = "WORKSPACE_SLUG_TAKEN"
	// WorkspaceOwnerProtected stops the owner of a workspace from being removed,
	// leaving, being deleted and losing the Staff identity.
	WorkspaceOwnerProtected Failure = "WORKSPACE_OWNER_PROTECTED"
	// WorkspaceSuccessorIneligible rejects a new owner who is not another member
	// with an enabled Staff identity.
	WorkspaceSuccessorIneligible Failure = "WORKSPACE_SUCCESSOR_INELIGIBLE"
	// WorkspaceMemberExists rejects an invitation for the address of a member.
	WorkspaceMemberExists Failure = "WORKSPACE_MEMBER_EXISTS"
	// WorkspaceInvitationClosed tells the invited user that the invitation was
	// accepted, revoked or expired.
	WorkspaceInvitationClosed Failure = "WORKSPACE_INVITATION_CLOSED"
	// RoleChanged rejects an edit that started from an earlier state of the role.
	RoleChanged Failure = "ROLE_CHANGED"
	// RoleInUse stops deleting a role that somebody holds.
	RoleInUse Failure = "ROLE_IN_USE"
	// AssignmentsChanged rejects a change that started from other roles than the
	// member holds at the scope now.
	AssignmentsChanged Failure = "ASSIGNMENTS_CHANGED"
	// PermissionUnavailable rejects adding a grant to a role before the product
	// has the action.
	PermissionUnavailable Failure = "PERMISSION_UNAVAILABLE"
	// DelegationExceeded rejects a change that would give somebody a grant that
	// the actor may not hand out in the same scope.
	DelegationExceeded Failure = "DELEGATION_EXCEEDED"
	// ProjectIdentifierTaken rejects an identifier that another project of the
	// workspace has or had.
	ProjectIdentifierTaken Failure = "PROJECT_IDENTIFIER_TAKEN"
	// ProjectChanged rejects an edit that started from an earlier state of the
	// project.
	ProjectChanged Failure = "PROJECT_CHANGED"
	// ProjectArchived rejects a change in a project that is set aside.
	ProjectArchived Failure = "PROJECT_ARCHIVED"
	// PublicSharingDisabled rejects a publication while the installation lets nobody read without an account.
	PublicSharingDisabled Failure = "PUBLIC_SHARING_DISABLED"
	// TreeChanged rejects a change that started from an earlier state of a folder
	// or list, and a place before something that the actor does not see there.
	TreeChanged Failure = "TREE_CHANGED"
	// MoveIntoDescendant stops moving a folder into itself or below.
	MoveIntoDescendant Failure = "MOVE_INTO_DESCENDANT"
	// MoveOutsideProject stops moving a folder or list to another project.
	MoveOutsideProject Failure = "MOVE_OUTSIDE_PROJECT"
	// RestoreParentUnavailable stops restoring something whose parent is in the
	// Trash too. The actor can name another parent.
	RestoreParentUnavailable Failure = "RESTORE_PARENT_UNAVAILABLE"
	// AmbiguousPlace rejects a query in more than one of a project, a folder and a list.
	AmbiguousPlace Failure = "AMBIGUOUS_PLACE"
	// MisplacedMyWork rejects My Work together with a project, a folder or a list as one place.
	MisplacedMyWork Failure = "MISPLACED_MY_WORK"
	// MisplacedGroupLimit rejects a limit for each group in a query without groups, for one
	// group and for a later page.
	MisplacedGroupLimit Failure = "MISPLACED_GROUP_LIMIT"
	// UnknownParent rejects a parent that is no folder the actor reaches in the
	// workspace. It does not say why.
	UnknownParent Failure = "UNKNOWN_PARENT"
	// PageChanged rejects a change that started from an earlier state of the page, and a
	// place before a page that the actor does not see there.
	PageChanged Failure = "PAGE_CHANGED"
	// PageVersionNamed rejects a name for what is on the page now when the latest version holds
	// that under another name.
	PageVersionNamed Failure = "PAGE_VERSION_NAMED"
	// PageVersionUnusable rejects the restoration of a version that a page cannot hold any more,
	// after the limit of its size was lowered or what it can contain was narrowed.
	PageVersionUnusable Failure = "PAGE_VERSION_UNUSABLE"
	// UnknownPagePlace rejects a place for a page that is no project, folder or page which
	// the actor can open. It does not say why.
	UnknownPagePlace Failure = "UNKNOWN_PAGE_PLACE"
	// PageTemplateChanged rejects an edit of a template of pages that changed after the edit
	// started.
	PageTemplateChanged Failure = "PAGE_TEMPLATE_CHANGED"
	// PageExportTooLarge stops an export whose file would be larger, or take longer to write,
	// than the installation allows.
	PageExportTooLarge Failure = "PAGE_EXPORT_TOO_LARGE"
	// PageExportBusy stops an export while as many are being written as the server allows.
	PageExportBusy Failure = "PAGE_EXPORT_BUSY"
	// UnknownPageTemplate rejects a page that starts from a template which its place does not
	// offer.
	UnknownPageTemplate Failure = "UNKNOWN_PAGE_TEMPLATE"
	// UnknownTemplatePage rejects a template from a page that the actor may not view.
	UnknownTemplatePage Failure = "UNKNOWN_TEMPLATE_PAGE"
	// OversizedPageTemplate rejects a page that starts from a template with more content than a
	// page can hold now.
	OversizedPageTemplate Failure = "OVERSIZED_PAGE_TEMPLATE"
	// UnreadableTemplateContent rejects a content for a template that the editor could not show.
	UnreadableTemplateContent Failure = "UNREADABLE_TEMPLATE_CONTENT"
	// OversizedTemplateContent rejects more content for a template than a page can hold.
	OversizedTemplateContent Failure = "OVERSIZED_TEMPLATE_CONTENT"
	// AmbiguousTemplateContent rejects an edit of a template that names a page and a content.
	AmbiguousTemplateContent Failure = "AMBIGUOUS_TEMPLATE_CONTENT"
	// InvalidPagePeople rejects people for a page that is not restricted, a person named
	// twice, and anybody but a member with an enabled Staff identity.
	InvalidPagePeople Failure = "INVALID_PAGE_PEOPLE"
	// ProjectLeadIneligible rejects a lead who is not a member with an enabled
	// Staff identity or who does not reach the project. It does not say which.
	ProjectLeadIneligible Failure = "PROJECT_LEAD_INELIGIBLE"
	// ProjectAssigneeIneligible rejects a default assignee as
	// ProjectLeadIneligible does a lead.
	ProjectAssigneeIneligible Failure = "PROJECT_ASSIGNEE_INELIGIBLE"
	// UnknownFeatures rejects settings that do not name every feature of a project
	// once.
	UnknownFeatures Failure = "UNKNOWN_FEATURES"
	// StatusCategoryChanged rejects an edit that started from an earlier state of the
	// category, and an order that started from another one.
	StatusCategoryChanged Failure = "STATUS_CATEGORY_CHANGED"
	// StatusCategoryNameTaken rejects a name that another category of the workspace
	// has.
	StatusCategoryNameTaken Failure = "STATUS_CATEGORY_NAME_TAKEN"
	// StatusCategoryLimit rejects one more category than a workspace can have.
	StatusCategoryLimit Failure = "STATUS_CATEGORY_LIMIT"
	// AmbiguousCategory rejects a category that would count in more than one way.
	AmbiguousCategory Failure = "AMBIGUOUS_CATEGORY"
	// IncompleteCategoryOrder rejects an order that does not name every category of
	// the workspace once.
	IncompleteCategoryOrder Failure = "INCOMPLETE_CATEGORY_ORDER"
	// StatusCategoryInUse stops deleting a category that a status is in.
	StatusCategoryInUse Failure = "STATUS_CATEGORY_IN_USE"
	// WorkItemTypeChanged rejects an edit that started from an earlier state of the
	// type, and an order that started from another one.
	WorkItemTypeChanged Failure = "WORK_ITEM_TYPE_CHANGED"
	// WorkItemTypeNameTaken rejects a name that another type of the workspace has.
	WorkItemTypeNameTaken Failure = "WORK_ITEM_TYPE_NAME_TAKEN"
	// WorkItemTypeInUse stops deleting a type that a work item has, and the only one that a
	// restricted project offers. The Trash counts too.
	WorkItemTypeInUse Failure = "WORK_ITEM_TYPE_IN_USE"
	// PriorityInUse stops deleting a priority that a work item has, also one in the Trash.
	PriorityInUse Failure = "WORK_ITEM_PRIORITY_IN_USE"
	// PriorityChanged rejects a change of priorities as WorkItemTypeChanged does for
	// types.
	PriorityChanged Failure = "WORK_ITEM_PRIORITY_CHANGED"
	// PriorityNameTaken rejects a name that another priority of the workspace has.
	PriorityNameTaken Failure = "WORK_ITEM_PRIORITY_NAME_TAKEN"
	// ChoiceLimit rejects one more type or priority than a workspace can have, one more label
	// than a project can, and one more template or saved view than a place can.
	ChoiceLimit Failure = "CHOICE_LIMIT"
	// IncompleteChoiceOrder rejects an order that does not name every type or priority of
	// the workspace once.
	IncompleteChoiceOrder Failure = "INCOMPLETE_CHOICE_ORDER"
	// InvalidTypeSelection rejects a restriction without a type or with one that the
	// workspace does not have, and types without a restriction.
	InvalidTypeSelection Failure = "INVALID_TYPE_SELECTION"
	// LabelChanged rejects an edit that started from an earlier state of the label.
	LabelChanged Failure = "LABEL_CHANGED"
	// EstimationScaleChanged rejects an edit that started from an earlier state of the
	// estimation scale.
	EstimationScaleChanged Failure = "ESTIMATION_SCALE_CHANGED"
	// EstimationScaleNameTaken rejects a name that another scale of the workspace has.
	EstimationScaleNameTaken Failure = "ESTIMATION_SCALE_NAME_TAKEN"
	// EstimationScaleInUse stops deleting a scale that a project has or whose values work
	// items have, also in the Trash.
	EstimationScaleInUse Failure = "ESTIMATION_SCALE_IN_USE"
	// CycleChanged rejects an edit that started from an earlier state of the cycle.
	CycleChanged Failure = "CYCLE_CHANGED"
	// CycleOwnerIneligible rejects an owner of a cycle who is not a member with an enabled
	// Staff identity or does not reach the project.
	CycleOwnerIneligible Failure = "CYCLE_OWNER_INELIGIBLE"
	// CyclesOverlap rejects dates that another cycle of the project has, unless the project
	// allows parallel cycles.
	CyclesOverlap Failure = "CYCLES_OVERLAP"
	// CycleAlreadyActive stops the start of a cycle while another one of the project is
	// active, unless the project allows parallel cycles.
	CycleAlreadyActive Failure = "CYCLE_ALREADY_ACTIVE"
	// UnknownSetItem rejects a work item for a cycle or module that its project does not have
	// or that the actor may not view.
	UnknownSetItem Failure = "UNKNOWN_SET_ITEM"
	// WorkItemInActiveCycle rejects a second active cycle for a work item. ActiveElsewhere
	// says which work items have one.
	WorkItemInActiveCycle Failure = "WORK_ITEM_IN_ACTIVE_CYCLE"
	// CycleNotPlanned stops the start and the deletion of a cycle that somebody started.
	CycleNotPlanned Failure = "CYCLE_NOT_PLANNED"
	// CycleClosed stops every change of a closed cycle.
	CycleClosed Failure = "CYCLE_CLOSED"
	// CycleNotActive stops the closure of a cycle that nobody started.
	CycleNotActive Failure = "CYCLE_NOT_ACTIVE"
	// CycleNotClosed stops the transfer of work from a cycle that is not closed, and a look at
	// its results.
	CycleNotClosed Failure = "CYCLE_NOT_CLOSED"
	// CycleAlreadyTransferred stops a second transfer of the unfinished work of a cycle to
	// another one.
	CycleAlreadyTransferred Failure = "CYCLE_ALREADY_TRANSFERRED"
	// InvalidCycleDestination rejects a cycle for unfinished work that is not one of the project,
	// is closed or does not start after the one that the work comes from.
	InvalidCycleDestination Failure = "INVALID_CYCLE_DESTINATION"
	// ParallelCyclesInUse stops the end of parallel cycles in a project while cycles overlap
	// or several are active.
	ParallelCyclesInUse Failure = "PARALLEL_CYCLES_IN_USE"
	// CommentChanged rejects an edit that started from an earlier text of the comment.
	CommentChanged Failure = "COMMENT_CHANGED"
	// TimeEntryChanged rejects a change that started from an earlier state of the time entry.
	TimeEntryChanged Failure = "TIME_ENTRY_CHANGED"
	// TimeTrackingDisabled stops new time and resumed timers in a project that does not track
	// time.
	TimeTrackingDisabled Failure = "TIME_TRACKING_DISABLED"
	// TimerAlreadyOpen stops a second running or paused timer of a person on one work item.
	TimerAlreadyOpen Failure = "TIMER_ALREADY_OPEN"
	// TimerAlreadyRunning stops a timer while another one of the person runs in the workspace.
	TimerAlreadyRunning Failure = "TIMER_ALREADY_RUNNING"
	// TimerNotRunning stops a pause of anything but a running timer.
	TimerNotRunning Failure = "TIMER_NOT_RUNNING"
	// TimerNotPaused stops resuming anything but a paused timer.
	TimerNotPaused Failure = "TIMER_NOT_PAUSED"
	// TimerNotStopped stops a correction of the times of an open timer.
	TimerNotStopped Failure = "TIMER_NOT_STOPPED"
	// InvalidTimeSpans rejects times of work that do not end after their start, overlap or lie
	// in the future.
	InvalidTimeSpans Failure = "INVALID_TIME_SPANS"
	// RecurringItemChanged rejects a change that started from an earlier state of the schedule.
	RecurringItemChanged Failure = "RECURRING_WORK_ITEM_CHANGED"
	// RecurringItemPaused stops another attempt to create a work item of a paused schedule.
	RecurringItemPaused Failure = "RECURRING_WORK_ITEM_PAUSED"
	// RecurrenceOver rejects a schedule without a date from now on.
	RecurrenceOver Failure = "RECURRENCE_OVER"
	// InvalidRecurrenceWeekdays rejects a pattern without the weekdays that it needs, or with
	// those that it does not use. So do the next ones for other members.
	InvalidRecurrenceWeekdays Failure = "INVALID_RECURRENCE_WEEKDAYS"
	InvalidRecurrenceDay      Failure = "INVALID_RECURRENCE_DAY"
	InvalidRecurrenceMonth    Failure = "INVALID_RECURRENCE_MONTH"
	InvalidRecurrenceInterval Failure = "INVALID_RECURRENCE_INTERVAL"
	InvalidRecurrenceUnit     Failure = "INVALID_RECURRENCE_UNIT"
	// InvalidTimeOfDay rejects a text that is no time of a day.
	InvalidTimeOfDay Failure = "INVALID_TIME_OF_DAY"
	// MissingItemTitle rejects a schedule whose work items would have no title.
	MissingItemTitle Failure = "MISSING_ITEM_TITLE"
	// InvalidReminderTime rejects a local time that does not exist in the calendar or whose
	// moment is over.
	InvalidReminderTime Failure = "INVALID_REMINDER_TIME"
	// UnknownReminderSource rejects a reminder about something that the actor may not view. It
	// does not tell whether it exists.
	UnknownReminderSource Failure = "UNKNOWN_REMINDER_SOURCE"
	// ReminderDelivered rejects a change of a reminder that arrived already.
	ReminderDelivered Failure = "REMINDER_DELIVERED"
	// CommentAssigneeIneligible rejects the assignment of a comment to anybody but a member with an
	// enabled Staff identity who may view the work item. It does not say why.
	CommentAssigneeIneligible Failure = "COMMENT_ASSIGNEE_INELIGIBLE"
	// UnknownPassage rejects a selection that leads to no text of the stored page.
	UnknownPassage Failure = "UNKNOWN_PASSAGE"
	// PassageLimit rejects a selection while as many threads or work items as possible are about the text of
	// the page.
	PassageLimit Failure = "PASSAGE_LIMIT"
	// UnknownThread rejects a reply to something that is not the start of a thread of the work
	// item or page.
	UnknownThread Failure = "UNKNOWN_THREAD"
	// UnavailableReference rejects a text that newly mentions somebody who cannot view the work
	// item, or that newly refers to something else than a complete file of it.
	// RefusedReferences says where.
	UnavailableReference Failure = "UNAVAILABLE_REFERENCE"
	// ModuleChanged rejects a change that started from an earlier state of the module.
	ModuleChanged Failure = "MODULE_CHANGED"
	// ModuleArchived stops every change of a module that is set aside, except its deletion and
	// its restoration.
	ModuleArchived Failure = "MODULE_ARCHIVED"
	// ModuleMemberIneligible rejects a member of a module who is not a member of the workspace
	// with an enabled Staff identity or does not reach the project.
	ModuleMemberIneligible Failure = "MODULE_MEMBER_INELIGIBLE"
	// InvalidModuleLink rejects a link of a module that is no http or https URL.
	InvalidModuleLink Failure = "INVALID_MODULE_LINK"
	// IntakeFormChanged rejects a change that started from an earlier state of the form.
	IntakeFormChanged Failure = "INTAKE_FORM_CHANGED"
	// IntakeFormArchived stops requests through a form that is set aside, and every change of it
	// except its restoration.
	IntakeFormArchived Failure = "INTAKE_FORM_ARCHIVED"
	// IntakeDestinationUnavailable stops requests through a form whose list is in the Trash or
	// purged, and the acceptance of a request into a list where the actor may not create work items.
	IntakeDestinationUnavailable Failure = "INTAKE_DESTINATION_UNAVAILABLE"
	// IntakeAttachmentRequired stops a request without a complete file through a form that
	// requires one.
	IntakeAttachmentRequired Failure = "INTAKE_ATTACHMENT_REQUIRED"
	// IntakeRequestChanged rejects a decision that started from an earlier state of the request.
	IntakeRequestChanged Failure = "INTAKE_REQUEST_CHANGED"
	// IntakeTransitionNotAllowed rejects a status to which none leads from the present one.
	IntakeTransitionNotAllowed Failure = "INTAKE_TRANSITION_NOT_ALLOWED"
	// IntakeDuplicateCycle rejects a duplicate of a request that repeats this one itself, at any distance.
	IntakeDuplicateCycle Failure = "INTAKE_DUPLICATE_CYCLE"
	// MissingIntakeMessage rejects a question or a rejection without words.
	MissingIntakeMessage Failure = "MISSING_INTAKE_MESSAGE"
	// MisplacedIntakeSnooze rejects a snooze without its end, and an end for another status.
	MisplacedIntakeSnooze Failure = "MISPLACED_INTAKE_SNOOZE"
	// MisplacedIntakeDuplicate rejects a duplicate unless it names either a request or a work item, and
	// either for another status.
	MisplacedIntakeDuplicate Failure = "MISPLACED_INTAKE_DUPLICATE"
	// UnavailableDuplicateRequest rejects a request that the actor may not read.
	UnavailableDuplicateRequest Failure = "UNAVAILABLE_DUPLICATE_REQUEST"
	// UnavailableDuplicateItem rejects a work item that the actor may not view.
	UnavailableDuplicateItem Failure = "UNAVAILABLE_DUPLICATE_ITEM"
	// UncreatableDestination rejects a list for an accepted request that the project lacks or in which
	// the actor may not create work items.
	UncreatableDestination Failure = "UNCREATABLE_DESTINATION"
	// TriageStatusChanged rejects a change that started from an earlier state of the status or the order.
	TriageStatusChanged Failure = "TRIAGE_STATUS_CHANGED"
	// TriageStatusNameTaken rejects the name of another triage status of the workspace.
	TriageStatusNameTaken Failure = "TRIAGE_STATUS_NAME_TAKEN"
	// IncompleteTriageOrder rejects an order that does not name every triage status once.
	IncompleteTriageOrder Failure = "INCOMPLETE_TRIAGE_ORDER"
	// UnavailableDestination rejects a list for a form that the project lacks or the actor does
	// not reach.
	UnavailableDestination Failure = "UNAVAILABLE_DESTINATION"
	// UnwantedAttachments rejects files for a form that asks for none.
	UnwantedAttachments Failure = "UNWANTED_ATTACHMENTS"
	// UnknownIntakeQuestion rejects an ID that the form does not ask, and one that a request
	// names twice.
	UnknownIntakeQuestion Failure = "UNKNOWN_INTAKE_QUESTION"
	// AmbiguousIntakeQuestion rejects a question unless it has either a type or a custom field.
	AmbiguousIntakeQuestion Failure = "AMBIGUOUS_INTAKE_QUESTION"
	// UnavailableQuestionField rejects a custom field that a form cannot ask for.
	UnavailableQuestionField Failure = "UNAVAILABLE_QUESTION_FIELD"
	// EstimationValueInUse stops deleting a value that a work item has, also one in the
	// Trash, and giving it another amount.
	EstimationValueInUse Failure = "ESTIMATION_VALUE_IN_USE"
	// UnknownEstimationValue rejects an ID that the scale does not have, and one that a
	// request names twice.
	UnknownEstimationValue Failure = "UNKNOWN_ESTIMATION_VALUE"
	// EstimationLabelTaken rejects a label that an earlier value of the scale has.
	EstimationLabelTaken Failure = "ESTIMATION_LABEL_TAKEN"
	// InvalidEstimationAmount rejects an amount that does not fit the kind of the scale or
	// is no decimal number from 0.
	InvalidEstimationAmount Failure = "INVALID_ESTIMATION_AMOUNT"
	// UnknownEstimationScale rejects a scale that the workspace does not have.
	UnknownEstimationScale Failure = "UNKNOWN_ESTIMATION_SCALE"
	// UnknownEstimate rejects a value that the scale of the project does not have, and any
	// value while the project does not estimate.
	UnknownEstimate Failure = "UNKNOWN_ESTIMATE"
	// LabelNameTaken rejects a name that another label of the project has.
	LabelNameTaken Failure = "LABEL_NAME_TAKEN"
	// CustomFieldChanged rejects an edit that started from an earlier state of the field.
	CustomFieldChanged Failure = "CUSTOM_FIELD_CHANGED"
	// CustomFieldKeyTaken rejects a key that another field of the workspace has.
	CustomFieldKeyTaken Failure = "CUSTOM_FIELD_KEY_TAKEN"
	// CustomFieldInUse stops deleting a field that a project or list enables, a work item
	// has a value in or a transition requires, and a configuration that a stored value does not fit. The
	// Trash counts too.
	CustomFieldInUse Failure = "CUSTOM_FIELD_IN_USE"
	// FieldConfigurationChanged rejects a change that started from other fields than
	// the project or list has now.
	FieldConfigurationChanged Failure = "FIELD_CONFIGURATION_CHANGED"
	// UnknownCustomField rejects a field that the workspace does not have or that the
	// actor may not view. It does not say which.
	UnknownCustomField Failure = "UNKNOWN_CUSTOM_FIELD"
	// InvalidFieldValue rejects what a custom field cannot hold.
	InvalidFieldValue Failure = "INVALID_FIELD_VALUE"
	// StandardFieldKey rejects a key under which every work item shows something.
	StandardFieldKey Failure = "STANDARD_FIELD_KEY"
	// InvalidFieldOptions rejects a select without options, and options of another type.
	InvalidFieldOptions Failure = "INVALID_FIELD_OPTIONS"
	// UnknownFieldOption rejects the ID of an option that the field does not have, or
	// that the request names twice.
	UnknownFieldOption Failure = "UNKNOWN_FIELD_OPTION"
	// FieldOptionNameTaken rejects a name that another option of the field has.
	FieldOptionNameTaken Failure = "FIELD_OPTION_NAME_TAKEN"
	// InvalidFieldCurrency rejects a currency field without a code of ISO 4217, and a
	// code for another type.
	InvalidFieldCurrency Failure = "INVALID_FIELD_CURRENCY"
	// InvalidFieldDecimals rejects decimals for a type that is no number.
	InvalidFieldDecimals Failure = "INVALID_FIELD_DECIMALS"
	// InvalidFieldMinimum rejects a smallest value that is no value of the field.
	InvalidFieldMinimum Failure = "INVALID_FIELD_MINIMUM"
	// InvalidFieldMaximum rejects a largest value as InvalidFieldMinimum does, and one
	// below the smallest.
	InvalidFieldMaximum Failure = "INVALID_FIELD_MAXIMUM"
	// FieldValueRequired rejects a work item without a value in a custom field that its list
	// requires.
	FieldValueRequired Failure = "FIELD_VALUE_REQUIRED"
	// WorkItemChanged rejects an edit that started from an earlier state of the work item.
	WorkItemChanged Failure = "WORK_ITEM_CHANGED"
	// RelationshipKindChanged rejects an edit that started from an earlier state of the kind.
	RelationshipKindChanged Failure = "RELATIONSHIP_KIND_CHANGED"
	// RelationshipKindNameTaken rejects a name that another kind of the workspace has in one
	// of its directions.
	RelationshipKindNameTaken Failure = "RELATIONSHIP_KIND_NAME_TAKEN"
	// RelationshipKindInUse stops deleting a kind that a relationship has, also of a work
	// item in the Trash, or that a transition requires.
	RelationshipKindInUse Failure = "RELATIONSHIP_KIND_IN_USE"
	// InvalidInverseName rejects a directional kind of relationship without a second name of
	// its own, and another one with any.
	InvalidInverseName Failure = "INVALID_INVERSE_NAME"
	// UnknownRelationshipKind rejects a kind of relationship that the workspace does not have.
	UnknownRelationshipKind Failure = "UNKNOWN_RELATIONSHIP_KIND"
	// UnavailableLinkedItem rejects a relationship to a work item that does not exist in the
	// workspace or that the actor may not view, and one to the work item itself. It does not
	// say which.
	UnavailableLinkedItem Failure = "UNAVAILABLE_LINKED_ITEM"
	// RelationshipExists rejects a relationship that the two work items have already.
	RelationshipExists Failure = "RELATIONSHIP_EXISTS"
	// RelationshipLimit rejects one more relationship of a work item that has as many as it can.
	RelationshipLimit Failure = "RELATIONSHIP_LIMIT"
	// AttachmentTypeNotAllowed rejects a file of a type that the installation does not take.
	AttachmentTypeNotAllowed Failure = "ATTACHMENT_TYPE_NOT_ALLOWED"
	// AttachmentTooLarge rejects a file above the limit of the installation.
	AttachmentTooLarge Failure = "ATTACHMENT_TOO_LARGE"
	// AttachmentQuotaExceeded rejects a file for which the workspace has no room.
	AttachmentQuotaExceeded Failure = "ATTACHMENT_QUOTA_EXCEEDED"
	// AttachmentLimit rejects one more file of a work item or page that has as many as it can, or as many as it
	// can from people who may not edit it.
	AttachmentLimit Failure = "ATTACHMENT_LIMIT"
	// AttachmentNotUploaded rejects the confirmation of a file that the storage does not have.
	// The upload can still follow.
	AttachmentNotUploaded Failure = "ATTACHMENT_NOT_UPLOADED"
	// AttachmentMismatch rejects a file with another size or type than announced, and ends its
	// reservation.
	AttachmentMismatch Failure = "ATTACHMENT_MISMATCH"
	// AttachmentExpired rejects the confirmation of an upload whose reservation ended, and
	// another link for it.
	AttachmentExpired Failure = "ATTACHMENT_EXPIRED"
	// AttachmentComplete rejects another link for a confirmed upload, and its cancellation.
	AttachmentComplete Failure = "ATTACHMENT_COMPLETE"
	// UnavailableParent rejects a parent that does not exist in the project of the work item or
	// that the actor may not view. It does not say which.
	UnavailableParent Failure = "UNAVAILABLE_PARENT"
	// ParentCycle rejects a parent that is the work item itself or below it.
	ParentCycle Failure = "WORK_ITEM_CYCLE"
	// UnknownRelationshipKey rejects a key that no kind of relationship of the workspace has.
	UnknownRelationshipKey Failure = "UNKNOWN_RELATIONSHIP_KEY"
	// ListWithoutWorkflow rejects a work item in a list without an effective workflow, so
	// that such a list never holds one and can always get its first workflow.
	ListWithoutWorkflow Failure = "LIST_WITHOUT_WORKFLOW"
	// InvalidInitialStatus rejects a status in which no work can start.
	InvalidInitialStatus Failure = "INVALID_INITIAL_STATUS"
	// UnavailableType rejects a type that the project does not offer.
	UnavailableType Failure = "UNAVAILABLE_TYPE"
	// UnknownPriority rejects a priority that the workspace does not have.
	UnknownPriority Failure = "UNKNOWN_PRIORITY"
	// UnknownLabel rejects a label that the project does not have.
	UnknownLabel Failure = "UNKNOWN_LABEL"
	// AssigneeIneligible rejects an assignee who is not a member with an enabled Staff
	// identity or who could not view the work item. It does not say which.
	AssigneeIneligible Failure = "ASSIGNEE_INELIGIBLE"
	// UnassignedPrimary rejects a primary assignee who is not one of the assignees.
	UnassignedPrimary Failure = "UNASSIGNED_PRIMARY"
	// InvalidStartDate rejects a start that is no date.
	InvalidStartDate Failure = "INVALID_START_DATE"
	// InvalidEndDate rejects an end of a cycle or schedule that is no date or is before the
	// start.
	InvalidEndDate Failure = "INVALID_END_DATE"
	// InvalidDueDate rejects a due date that is no date or before the start.
	InvalidDueDate Failure = "INVALID_DUE_DATE"
	// InvalidReviewLink rejects a review link that is no http or https URL.
	InvalidReviewLink Failure = "INVALID_REVIEW_LINK"
	// UnknownCursor rejects a cursor that does not lead to a page of this list.
	UnknownCursor Failure = "UNKNOWN_CURSOR"
	// WorkflowChanged rejects a change that started from an earlier state of the
	// workflow, its statuses, its transitions or their requirements.
	WorkflowChanged Failure = "WORKFLOW_CHANGED"
	// WorkflowNameTaken rejects a name that another workflow of the workspace has.
	WorkflowNameTaken Failure = "WORKFLOW_NAME_TAKEN"
	// WorkflowInUse stops deleting a workflow that a project or list names, also
	// one in the Trash.
	WorkflowInUse Failure = "WORKFLOW_IN_USE"
	// StatusNameTaken rejects a name that another status of the workflow has.
	StatusNameTaken Failure = "STATUS_NAME_TAKEN"
	// WorkflowStatusLimit rejects one more status than a workflow can have.
	WorkflowStatusLimit Failure = "WORKFLOW_STATUS_LIMIT"
	// IncompleteStatusOrder rejects an order that does not name every status of the
	// workflow once.
	IncompleteStatusOrder Failure = "INCOMPLETE_STATUS_ORDER"
	// UnknownWorkflow rejects the choice of a workflow that the workspace does not
	// have.
	UnknownWorkflow Failure = "UNKNOWN_WORKFLOW"
	// UnknownStatusCategory rejects a status in a category that the workspace does
	// not have.
	UnknownStatusCategory Failure = "UNKNOWN_STATUS_CATEGORY"
	// TransitionExists rejects a second edge between two statuses in one direction.
	TransitionExists Failure = "TRANSITION_EXISTS"
	// UnknownFromStatus rejects an edge from a status that the workflow does not have.
	UnknownFromStatus Failure = "UNKNOWN_FROM_STATUS"
	// UnknownToStatus rejects an edge to a status that the workflow does not have.
	UnknownToStatus Failure = "UNKNOWN_TO_STATUS"
	// TransitionToItself rejects an edge from a status to the same one.
	TransitionToItself Failure = "TRANSITION_TO_ITSELF"
	// WorkflowTransitionLimit rejects one more transition than a workflow can have.
	WorkflowTransitionLimit Failure = "WORKFLOW_TRANSITION_LIMIT"
	// ImpactChanged rejects a change whose impact is no longer the one that the actor
	// saw, as WorkflowImpact.Revision tells.
	ImpactChanged Failure = "IMPACT_CHANGED"
	// StatusReplacementRequired rejects a change that would leave a work item in a status
	// that its list no longer offers.
	StatusReplacementRequired Failure = "STATUS_REPLACEMENT_REQUIRED"
	// StatusEffectMismatch rejects a replacement that counts differently in reports than the
	// status of the work items, unless the actor holds ManageWorkflows.
	StatusEffectMismatch Failure = "STATUS_EFFECT_MISMATCH"
	// MoveMappingRequired rejects a move that leaves something open that its impact asks for.
	// UnmappedMove says what.
	MoveMappingRequired Failure = "MOVE_MAPPING_REQUIRED"
	// MoveHiddenSubItems stops a move to another project that would take a sub-item along that
	// the actor may not view.
	MoveHiddenSubItems Failure = "MOVE_HIDDEN_SUB_ITEMS"
	// WorkItemEditsRefused rejects one change of several work items. RefusedEdits says which of
	// them stop it, and why.
	WorkItemEditsRefused Failure = "WORK_ITEM_EDITS_REFUSED"
	// ItemLabelLimit and AssigneeLimit reject one more label or assignee than a work item can
	// have.
	ItemLabelLimit Failure = "ITEM_LABEL_LIMIT"
	AssigneeLimit  Failure = "ASSIGNEE_LIMIT"
	// WorkItemArchived rejects a change of a work item that is set aside.
	WorkItemArchived Failure = "WORK_ITEM_ARCHIVED"
	// HiddenSubItems stops a change that takes sub-items along when the actor may not view one
	// of them or lacks the right there. It does not say which.
	HiddenSubItems Failure = "WORK_ITEM_HIDDEN_SUB_ITEMS"
	// HiddenSubPages stops the deletion of a page when the actor may not view or not delete one
	// below it. It does not say which.
	HiddenSubPages Failure = "PAGE_HIDDEN_SUB_PAGES"
	// PageOwnerExcluded stops a page from going to a place where somebody else could not view it
	// although it, or one below it, is theirs.
	PageOwnerExcluded Failure = "PAGE_OWNER_EXCLUDED"
	// InvalidTypeReplacement rejects a replacement unless it leads from a type that a move
	// asks about to one that the project of the destination offers.
	InvalidTypeReplacement Failure = "INVALID_TYPE_REPLACEMENT"
	// WorkItemDraftChanged rejects an edit of a draft that changed after the edit started.
	WorkItemDraftChanged Failure = "WORK_ITEM_DRAFT_CHANGED"
	// WorkItemDraftUsed rejects a creation from a draft that the actor does not have, mostly
	// because a work item was created from it already.
	WorkItemDraftUsed Failure = "WORK_ITEM_DRAFT_USED"
	// WorkItemDraftLimit rejects more drafts than a member can have in a workspace.
	WorkItemDraftLimit Failure = "WORK_ITEM_DRAFT_LIMIT"
	// UnstorableValues rejects values of a draft, template or schedule that are too long together or
	// that PostgreSQL cannot keep.
	UnstorableValues Failure = "UNSTORABLE_VALUES"
	// WorkItemTemplateChanged rejects an edit of a template that changed after the edit
	// started.
	WorkItemTemplateChanged Failure = "WORK_ITEM_TEMPLATE_CHANGED"
	// SavedViewChanged rejects an edit of a saved view that changed after the edit started.
	SavedViewChanged Failure = "SAVED_VIEW_CHANGED"
	// SavedViewNotPublishable rejects the publication of a view that readers without an account cannot have, for
	// the reasons in ReachedView.PublicProblems.
	SavedViewNotPublishable Failure = "SAVED_VIEW_NOT_PUBLISHABLE"
	// AutomationRuleChanged rejects an edit of an automation rule that changed after the edit
	// started.
	AutomationRuleChanged Failure = "AUTOMATION_RULE_CHANGED"
	// ApprovalChanged rejects a change of an approval request whose latest submission is another one or
	// in another state than the change needs.
	ApprovalChanged Failure = "APPROVAL_CHANGED"
	// ApprovalOpen rejects a second pending request for the same transition of a work item.
	ApprovalOpen Failure = "APPROVAL_OPEN"
	// ApprovalStepNotOpen rejects a decision before the earlier steps are over.
	ApprovalStepNotOpen Failure = "APPROVAL_STEP_NOT_OPEN"
	// ApprovalDecided rejects a second decision of a reviewer in the same step.
	ApprovalDecided Failure = "APPROVAL_ALREADY_DECIDED"
	// UnavailableTransition is about a status to which the workflow does not lead from the present one.
	UnavailableTransition Failure = "UNAVAILABLE_TRANSITION"
	// UnknownApprovalStep is about a step that the submission does not have.
	UnknownApprovalStep Failure = "UNKNOWN_APPROVAL_STEP"
	// MisplacedReason is about a rejection without a reason and an approval with one.
	MisplacedReason Failure = "MISPLACED_REASON"
	// ReviewerIneligible is about somebody who asks for the approval, is no member with an enabled Staff
	// identity or may not view the work item, without telling which.
	ReviewerIneligible Failure = "REVIEWER_INELIGIBLE"
	// ReviewerRoleUnavailable is about a role that no reviewer holds where the work item is, whether it
	// exists or not.
	ReviewerRoleUnavailable Failure = "REVIEWER_ROLE_UNAVAILABLE"
	// ThresholdOutOfReach is about a step that needs more approvals than there are people who could
	// decide in it now.
	ThresholdOutOfReach Failure = "THRESHOLD_OUT_OF_REACH"
	// MissingGrant is about a part of an automation rule that its own grants do not cover.
	MissingGrant Failure = "MISSING_GRANT"
	// UnknownReference is about an ID in an automation rule that belongs to nothing in the
	// workspace, or to something that the actor may not see.
	UnknownReference Failure = "UNKNOWN_REFERENCE"
	// PersonalOperand is about the viewer in the filter of an automation rule, which has none.
	PersonalOperand Failure = "PERSONAL_OPERAND"
	// MalformedTrigger and MalformedAction are about one that lacks what its kind needs, or has
	// something that belongs to another kind.
	MalformedTrigger Failure = "MALFORMED_TRIGGER"
	MalformedAction  Failure = "MALFORMED_ACTION"
	// UntriggeringField is about a field whose change starts no automation rule.
	UntriggeringField Failure = "UNTRIGGERING_FIELD"
	// MisplacedExclusion rejects to exclude a place that is not below the one of the rule.
	MisplacedExclusion Failure = "MISPLACED_EXCLUSION"
	// ViewWithoutOwner rejects to end the sharing of a view whose owner left the workspace or
	// is deleted, because nobody could find it then.
	ViewWithoutOwner Failure = "VIEW_WITHOUT_OWNER"
	// SharedMyWork rejects a shared view in My Work, where everybody has their own.
	SharedMyWork Failure = "SHARED_MY_WORK"
	// UnstorableDefinition rejects the definition of a saved view that is too long or that
	// PostgreSQL cannot keep.
	UnstorableDefinition Failure = "UNSTORABLE_DEFINITION"
	// ParentInTemplate rejects a template or schedule with a parent.
	ParentInTemplate Failure = "PARENT_IN_TEMPLATE"
	// UnknownDraft rejects a form that starts from a draft that the actor does not have.
	UnknownDraft Failure = "UNKNOWN_DRAFT"
	// UnknownTemplate rejects a form that starts from a template that the list does not
	// offer.
	UnknownTemplate Failure = "UNKNOWN_TEMPLATE"
	// InvalidMoveTarget rejects a move of a work item to the list that it is in.
	InvalidMoveTarget Failure = "INVALID_MOVE_TARGET"
	// UnknownStatus rejects the preview for a status that the workflow does not have.
	UnknownStatus Failure = "UNKNOWN_STATUS"
	// InvalidRetirement rejects retiring a status that the workflow does not have, and a
	// replacement that it does not have or that is retired itself.
	InvalidRetirement Failure = "INVALID_RETIREMENT"
	// InvalidStatusReplacement rejects a replacement unless it leads from a status of the
	// former workflow to one of the next.
	InvalidStatusReplacement Failure = "INVALID_STATUS_REPLACEMENT"
	// MissingExpectedStatus rejects another status for a work item without the one that the
	// actor saw.
	MissingExpectedStatus Failure = "MISSING_EXPECTED_STATUS"
	// StatusChanged rejects a transition of a work item that left the status from which
	// the actor started.
	StatusChanged Failure = "STATUS_CHANGED"
	// TransitionRequirementsUnmet rejects a transition of a work item that lacks
	// something. UnmetRequirements says what.
	TransitionRequirementsUnmet Failure = "TRANSITION_REQUIREMENTS_UNMET"
	// ConfirmationRequired rejects a transition until the actor accepts that some
	// sub-items are not finished. UnconfirmedSubItems says which.
	ConfirmationRequired Failure = "TRANSITION_CONFIRMATION_REQUIRED"
	// OtherWorkflow rejects a check at a list that has another effective workflow.
	OtherWorkflow Failure = "OTHER_WORKFLOW"
	// UnknownSubItemStatus rejects a sub-item in a status that the workflow does not
	// have.
	UnknownSubItemStatus Failure = "UNKNOWN_SUB_ITEM_STATUS"
	// InvalidRequirementKey rejects a requirement whose key does not fit its kind, and a
	// custom field that the workspace does not have.
	InvalidRequirementKey Failure = "INVALID_REQUIREMENT_KEY"
	// InvalidRequirementName rejects a requirement whose name does not fit its kind.
	InvalidRequirementName Failure = "INVALID_REQUIREMENT_NAME"
	// UnknownTransition rejects a grant for an edge that the workflow does not have.
	UnknownTransition Failure = "UNKNOWN_TRANSITION"
	// UnknownGrantedRole rejects a grant for a role that the workspace does not have.
	UnknownGrantedRole Failure = "UNKNOWN_GRANTED_ROLE"
	// RoleGrantLimit rejects more grants than a role can have.
	RoleGrantLimit Failure = "ROLE_GRANT_LIMIT"
	// InvalidRefresh rejects a refresh token that cannot be rotated.
	InvalidRefresh Failure = "AUTH_INVALID_REFRESH_TOKEN"
	// InvalidToken rejects unknown, expired and already used single-use tokens.
	InvalidToken Failure = "AUTH_INVALID_TOKEN"
	// InvalidCurrentPassword rejects a password change whose current password is wrong.
	InvalidCurrentPassword Failure = "AUTH_INVALID_CURRENT_PASSWORD"
	// EmailTaken rejects an email address another account uses.
	EmailTaken Failure = "USER_EMAIL_TAKEN"
	// CannotDeleteSelf stops administrators from deleting their own account.
	CannotDeleteSelf Failure = "USER_CANNOT_DELETE_SELF"
	// PolicyReviewerIneligible is about somebody whom an ApprovalPolicy names and who is no member with an
	// enabled Staff identity, and PolicyRoleUnknown about a role that the workspace does not have.
	PolicyReviewerIneligible Failure = "POLICY_REVIEWER_INELIGIBLE"
	PolicyRoleUnknown        Failure = "POLICY_ROLE_UNKNOWN"
	// UnknownMaterialField is about a key that names no field that can be material.
	UnknownMaterialField Failure = "UNKNOWN_MATERIAL_FIELD"
	// MisplacedApprovalPolicy is about a required approval without a policy, and one with another kind of
	// requirement.
	MisplacedApprovalPolicy Failure = "MISPLACED_APPROVAL_POLICY"
	// StepsMissing is about an approval without steps, and StepsChosen about steps for a request whose
	// transition requires its own.
	StepsMissing Failure = "STEPS_MISSING"
	StepsChosen  Failure = "STEPS_CHOSEN"
	// ApprovalOutOfReach rejects a request whose transition requires more approvals in a step than there are
	// people who could decide now. Only who manages the workflow or the roles can help.
	ApprovalOutOfReach Failure = "APPROVAL_OUT_OF_REACH"
	// ApprovalAlreadyMet rejects a request while the work item has the approval that the transition requires.
	ApprovalAlreadyMet Failure = "APPROVAL_ALREADY_MET"
	// LastAdministrator stops a change that would leave no active Administrator.
	LastAdministrator Failure = "USER_LAST_ADMINISTRATOR"
	// UnknownRole rejects a role assignment naming a role that does not exist.
	UnknownRole Failure = "UNKNOWN_ROLE"
	// RoleNameTaken rejects a role name another role uses.
	RoleNameTaken Failure = "ROLE_NAME_TAKEN"
	// RoleProtected stops renaming or deleting a system role.
	RoleProtected Failure = "ROLE_PROTECTED"
	// UnknownFavorite rejects a favorite that does not exist or that the member
	// may not open. It does not say which.
	UnknownFavorite Failure = "UNKNOWN_FAVORITE"
	// UnknownTimeZone rejects a time zone that does not exist.
	UnknownTimeZone Failure = "UNKNOWN_TIME_ZONE"
	// UnknownPermission rejects a grant outside the permission catalog.
	UnknownPermission Failure = "UNKNOWN_PERMISSION"
	// RateLimited rejects a request over its throttle limit.
	RateLimited Failure = "RATE_LIMITED"
	// InvalidPeriodStart rejects a first day that is no date.
	InvalidPeriodStart Failure = "INVALID_PERIOD_START"
	// InvalidPeriodEnd rejects a last day that is no date, comes before the first one or makes the
	// period too long.
	InvalidPeriodEnd Failure = "INVALID_PERIOD_END"
	// TimesheetTooLarge stops a report that counts more than an installation allows.
	TimesheetTooLarge Failure = "TIMESHEET_TOO_LARGE"
	// TimesheetExportLimit stops one more export while too many of the person wait.
	TimesheetExportLimit Failure = "TIMESHEET_EXPORT_LIMIT"
	// TimesheetExportNotReady stops the download of a file that is not there, yet or at all.
	TimesheetExportNotReady Failure = "TIMESHEET_EXPORT_NOT_READY"
	// TimesheetExportOutdated stops the download of a file with something that its owner may no
	// longer view.
	TimesheetExportOutdated Failure = "TIMESHEET_EXPORT_OUTDATED"
	// Unavailable reports that a dependency the operation needs is down.
	Unavailable Failure = "SERVICE_UNAVAILABLE"
)

// The failures in a RefusedQuery.
const (
	// UnknownQueryField rejects a key that names no field, and one that the viewer may view
	// nowhere. It does not say which.
	UnknownQueryField Failure = "UNKNOWN_QUERY_FIELD"
	// UnsupportedOperator rejects an operator that the field does not have.
	UnsupportedOperator Failure = "UNSUPPORTED_OPERATOR"
	// WrongOperandCount rejects more or fewer operands than the operator needs.
	WrongOperandCount Failure = "WRONG_OPERAND_COUNT"
	// InvalidOperand rejects what the field cannot be compared with, such as an option that
	// it does not have.
	InvalidOperand Failure = "INVALID_OPERAND"
	// MalformedExpression rejects a node without exactly one member, and an empty group.
	MalformedExpression Failure = "MALFORMED_EXPRESSION"
	// ExpressionTooDeep rejects a group inside as many others as there can be.
	ExpressionTooDeep Failure = "EXPRESSION_TOO_DEEP"
	// ExpressionTooLarge rejects more conditions than an expression can have.
	ExpressionTooLarge Failure = "EXPRESSION_TOO_LARGE"
	// UnsortableField and UngroupableField reject a field that has no order or no groups.
	UnsortableField  Failure = "UNSORTABLE_FIELD"
	UngroupableField Failure = "UNGROUPABLE_FIELD"
	// UnknownGroup rejects a value that no group of the field can have, and one without
	// groups.
	UnknownGroup Failure = "UNKNOWN_GROUP"
	// MalformedSchedule rejects a WorkItemSchedule with neither days nor Undated, or with both.
	MalformedSchedule Failure = "MALFORMED_SCHEDULE"
	// InvalidScheduleDay rejects an end of a WorkItemSchedule that is missing or no day.
	InvalidScheduleDay Failure = "INVALID_SCHEDULE_DAY"
	// ReversedSchedule and ScheduleTooLong reject a last day before the first one, and one too
	// far behind it.
	ReversedSchedule Failure = "REVERSED_SCHEDULE"
	ScheduleTooLong  Failure = "SCHEDULE_TOO_LONG"
)

// EntryKind names a list of a request whose entries can be refused one by one.
type EntryKind string

const (
	// StatusEntry is a status of a new workflow.
	StatusEntry EntryKind = "status"
	// GrantChangeEntry is one of several changes of grants.
	GrantChangeEntry EntryKind = "change"
	// RequirementEntry is one of several requirements to store.
	RequirementEntry EntryKind = "requirement"
	// OptionEntry is an option of a custom field.
	OptionEntry EntryKind = "option"
	// EstimationValueEntry is a value of an estimation scale.
	EstimationValueEntry EntryKind = "estimation value"
	// ActivationEntry is what a project or list decides about one custom field.
	ActivationEntry EntryKind = "activation"
	// SubItemEntry is a sub-item of a proposed work item.
	SubItemEntry EntryKind = "sub-item"
	// ModuleLinkEntry is a link of a module.
	ModuleLinkEntry EntryKind = "module link"
	// IntakeQuestionEntry is a question of an intake form.
	IntakeQuestionEntry EntryKind = "intake question"
	// EditedItemEntry is one of several work items to change.
	EditedItemEntry EntryKind = "item"
)

// RefusedEntry is what is wrong with one entry of a list in a request.
type RefusedEntry struct {
	Kind EntryKind
	// Index is the place of the entry in the list, from 0.
	Index int
	// Err is a Failure, or several joined.
	Err error
}

func (e RefusedEntry) Error() string { return fmt.Sprintf("%s %d: %s", e.Kind, e.Index, e.Err) }
func (e RefusedEntry) Unwrap() error { return e.Err }

// UnmetRequirements is TransitionRequirementsUnmet with what the work item lacks, as
// the actor may read it.
type UnmetRequirements struct {
	Requirements []Requirement
	// Approval is as in TransitionCheck. It is also empty for who may not view the work item.
	Approval ApprovalStanding
	// Unfinished are what a requirement of the kind ChildrenFinished is about, if there is one.
	Unfinished KnownItems
}

func (e UnmetRequirements) Error() string {
	return fmt.Sprintf("%s: %v", TransitionRequirementsUnmet, e.Requirements)
}
func (e UnmetRequirements) Unwrap() error { return TransitionRequirementsUnmet }

// UnconfirmedSubItems is ConfirmationRequired with the sub-items that are not finished, as the
// actor may know them.
type UnconfirmedSubItems struct{ Unfinished KnownItems }

func (e UnconfirmedSubItems) Error() string {
	return fmt.Sprintf("%s: %d unfinished", ConfirmationRequired, e.Unfinished.Total+e.Unfinished.Hidden)
}
func (e UnconfirmedSubItems) Unwrap() error { return ConfirmationRequired }

// ActiveElsewhere is WorkItemInActiveCycle with the work items that another active cycle
// has, as the actor may know them.
type ActiveElsewhere struct{ Items KnownItems }

func (e ActiveElsewhere) Error() string {
	return fmt.Sprintf("%s: %d work items", WorkItemInActiveCycle, e.Items.Total+e.Items.Hidden)
}
func (e ActiveElsewhere) Unwrap() error { return WorkItemInActiveCycle }
