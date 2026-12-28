package biz

import (
	"context"
	"time"
)

// WorkItems reaches the statuses of the stored work items inside one transaction. Every
// item in a list is in a status of the effective workflow of that list, also in the
// Trash, and one without a workflow holds none. Whatever changes the workflow of a list
// keeps this true.
type WorkItems interface {
	workItemCounter
	// ReplaceStatuses gives the work items that m names their new statuses. The history of
	// each records the names of both statuses, the actor and the time. Earlier entries stay
	// as they are. ReplaceStatuses returns the new ones, asks nobody for a grant and checks
	// no requirement. Call it with the users locked whom PeopleAround returns.
	ReplaceStatuses(ctx context.Context, m StatusMapping) ([]RecordedActivity, error)
}

type workItemCounter interface {
	// CountItems returns how many work items are in each status in the lists with
	// listIDs, those in the Trash included. It leaves out what would be 0.
	CountItems(ctx context.Context, workspaceID string, listIDs []string) ([]ItemCount, error)
}

// ItemCount is the number of work items of a list in one status.
type ItemCount struct {
	ListID, StatusID string
	Items            int
}

// StatusMapping moves the work items in some lists to other statuses.
type StatusMapping struct {
	WorkspaceID string
	ListIDs     []string
	// Statuses name each From once, and none of them as To of another.
	Statuses []MappedStatus
	ActorID  string
	At       time.Time
}

// MappedStatus is a status with the one that replaces it.
type MappedStatus struct{ From, To WorkflowStatus }
