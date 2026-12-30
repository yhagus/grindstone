package biz

import "context"

// workItemReader reads one work item. One in the Trash does not exist for it. It does not
// ask whether the caller may see it.
type workItemReader interface {
	// WorkItem returns the work item with id of the workspace, or NotFound.
	WorkItem(ctx context.Context, workspaceID, id string) (WorkItem, error)
}

// transitionsReader reads where work items can go.
type transitionsReader interface {
	// TransitionsFrom returns the transitions of the workspace that lead from one of the
	// statuses, without their requirements, in the order of the statuses that they lead to.
	TransitionsFrom(ctx context.Context, workspaceID string, statusIDs []string) ([]Transition, error)
}

// itemDetailReader reads what a user may do with a work item.
type itemDetailReader interface {
	fieldActivationReader
	itemReferenceReader
	transitionsReader
	textReferenceReader
	subscriptionReader
	conversionReader
	scheduleSourceReader
	acceptedRequestReader
	passageReader
	visiblePageReader
}

// itemPlaceReader reads the lists of work items and what work items there can be.
type itemPlaceReader interface {
	fieldPlaceReader
	workflowReader
	workItemSettingsReader
}

// WorkItemSnapshot reads work items and what decides access to them at one moment.
type WorkItemSnapshot interface {
	memberWorkspaceReader
	staffReader
	navigationReader
	itemPlaceReader
	itemValuesReader
	itemDetailReader
	workItemReader
	relationshipReader
	itemLinkReader
	hierarchyReader
	movedItemReader
	startReader
	attachmentReader
	commentReader
	timeEntryReader
	PageAccessReader
	PageUpdateReader
	workItemQueryReader
	approvalReader
	// WorkItemAt returns the work item with a current or former key, whose identifier is
	// written in capitals, or NotFound.
	WorkItemAt(ctx context.Context, workspaceID, identifier string, number int) (WorkItem, error)
	// VisibleWorkItems returns limit of the work items that match and that the actor may
	// view after offset, the newest first, and how many there are.
	VisibleWorkItems(ctx context.Context, actor Actor, workspaceID string, matching WorkItemFilter, offset, limit int) ([]WorkItem, int, error)
	activityReader
}

// WorkItemRepo stores work items with their keys and their history.
type WorkItemRepo interface {
	WithWorkItemSnapshot(context.Context, func(WorkItemSnapshot) error) error
	WithWorkItemTransaction(context.Context, func(WorkItemWriter) error) error
}

// WorkItemWriter changes work items inside one transaction. Call its methods with the
// workspace locked.
type WorkItemWriter interface {
	peopleLocker
	itemPlaceReader
	itemValuesReader
	itemDetailReader
	workItemReader
	relationshipWriter
	hierarchyWriter
	branchReader
	itemArchiver
	workItemMover
	navigationReader
	draftEnder
	attachmentWriter
	commentWriter
	timeEntryWriter
	PageAccessReader
	PageUpdateReader
	passageWriter
	subscriptionWriter
	staffReader
	approvalWriter
	// InsertWorkItem stores i under the next key of its project, which nobody had before.
	// It ignores the key of i and its custom fields. Its creator assigned the assignees.
	InsertWorkItem(ctx context.Context, i WorkItem) error
	// UpdateWorkItem stores the status of i and what EditWorkItemField can change, except
	// custom fields, and makes UpdatedAt later. Call it with the users locked whom
	// PeopleAround returns, and those newly assigned. These were assigned by the user with
	// editorID, which is empty for an automation.
	UpdateWorkItem(ctx context.Context, i WorkItem, editorID string) error
	// SaveFieldValues makes the values of each work item, all of the workspace, its only ones
	// in the custom fields that it names. Lock the users to whom they refer first, as for
	// UpdateWorkItem.
	SaveFieldValues(ctx context.Context, workspaceID string, changes ...ChangedValues) error
	activityRecorder
}
