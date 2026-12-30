package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TriageKind is what a triage status means for the review of an intake request, whatever its name says.
type TriageKind string

const (
	TriageSubmitted        TriageKind = "submitted"
	TriageUnderReview      TriageKind = "under_review"
	TriageNeedsInformation TriageKind = "needs_information"
	TriageSnoozed          TriageKind = "snoozed"
	TriageDuplicate        TriageKind = "duplicate"
	TriageRejected         TriageKind = "rejected"
	// TriageAccepted is final.
	TriageAccepted TriageKind = "accepted"
)

// TriageStatus is how a workspace names one kind. There is exactly one of each, so a request that
// changes its kind always has a status, and a rename is all that a member can do about one.
type TriageStatus struct {
	ID, WorkspaceID, Name, Color string
	Kind                         TriageKind
	// UpdatedAt is later after every change of the name or color. Another place in the order leaves
	// it as it is.
	UpdatedAt time.Time
}

// triageStatusReader reads the statuses of a workspace.
type triageStatusReader interface {
	// TriageStatuses returns all statuses of the workspace in their order.
	TriageStatuses(ctx context.Context, workspaceID string) ([]TriageStatus, error)
}

// triageSeeder stores the triage statuses with which a workspace starts.
type triageSeeder interface {
	// AddTriageStatuses stores those of statuses whose kind their workspace lacks, in their order.
	AddTriageStatuses(ctx context.Context, statuses []TriageStatus) error
}

// seedTriageStatuses gives the workspace, which is locked or new, a status of every kind. One that is
// there stays as the members customized it. The migration that added the statuses gave the same ones
// to the workspaces of that time.
func seedTriageStatuses(ctx context.Context, w triageSeeder, workspaceID string) error {
	statuses := []TriageStatus{
		{Kind: TriageSubmitted, Name: "Submitted", Color: "#0091ff"},
		{Kind: TriageUnderReview, Name: "Under Review", Color: "#3451b2"},
		{Kind: TriageNeedsInformation, Name: "Needs Information", Color: "#ffc53d"},
		{Kind: TriageSnoozed, Name: "Snoozed", Color: "#646464"},
		{Kind: TriageDuplicate, Name: "Duplicate", Color: "#8e4ec6"},
		{Kind: TriageRejected, Name: "Rejected", Color: "#c62a2f"},
		{Kind: TriageAccepted, Name: "Accepted", Color: "#299764"},
	}
	for i := range statuses {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		statuses[i].ID, statuses[i].WorkspaceID = id.String(), workspaceID
	}
	return w.AddTriageStatuses(ctx, statuses)
}

// TriageStatusWriter changes triage statuses inside one transaction, with the workspace locked.
type TriageStatusWriter interface {
	workspaceLocker
	triageStatusReader
	// TriageStatus returns the status with id of the workspace, or NotFound.
	TriageStatus(ctx context.Context, workspaceID, id string) (TriageStatus, error)
	// UpdateTriageStatus stores the name and color of s and makes its UpdatedAt later. It returns
	// TriageStatusNameTaken when another status of the workspace has the name.
	UpdateTriageStatus(ctx context.Context, s TriageStatus) error
	// ArrangeTriageStatuses gives the statuses the order of ids, which name every one of the workspace.
	ArrangeTriageStatuses(ctx context.Context, workspaceID string, ids []string) error
}

// TriageStatusRepo stores the triage statuses of workspaces.
type TriageStatusRepo interface {
	memberWorkspaceReader
	triageStatusReader
	WithTriageStatusTransaction(context.Context, func(TriageStatusWriter) error) error
}

// TriageStatusUsecase shows the triage statuses of a workspace to its members and lets those who hold
// ManageIntake in the whole workspace change them. To anyone who is no member its operations return
// NotFound, and to a member without the permission Forbidden.
type TriageStatusUsecase struct {
	Repo  TriageStatusRepo
	Audit *Auditor
}

// Statuses returns all statuses of the workspace in their order.
func (uc TriageStatusUsecase) Statuses(ctx context.Context, actor Actor, workspaceID string) ([]TriageStatus, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	return uc.Repo.TriageStatuses(ctx, workspace.ID)
}

// TriageStatusPatch holds the changes of a status. Nil leaves a field as it is.
type TriageStatusPatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From        time.Time
	Name, Color *string
}

// Update applies patch to the status with id. It returns TriageStatusChanged when the status is no
// longer as the patch started from, and TriageStatusNameTaken.
func (uc TriageStatusUsecase) Update(ctx context.Context, actor Actor, workspaceID, id string, patch TriageStatusPatch) (_ TriageStatus, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: AuditTriageStatusUpdate, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"status_id": id}}
	if patch.Name != nil {
		event.Details["name"] = *patch.Name
	}
	if patch.Color != nil {
		event.Details["color"] = *patch.Color
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved TriageStatus
	err = uc.manage(ctx, actor, workspaceID, func(w TriageStatusWriter, workspaceID string) error {
		s, err := w.TriageStatus(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		if !sameRevision(patch.From, s.UpdatedAt) {
			return TriageStatusChanged
		}
		replace(&s.Name, patch.Name)
		replace(&s.Color, patch.Color)
		if err := w.UpdateTriageStatus(ctx, s); err != nil {
			return err
		}
		saved, err = w.TriageStatus(ctx, workspaceID, id)
		return err
	})
	if err != nil {
		return TriageStatus{}, err
	}
	return saved, nil
}

// Arrange gives the statuses the order of ids and returns them. It returns TriageStatusChanged unless
// their order is expected now, and IncompleteTriageOrder unless ids name every status once.
func (uc TriageStatusUsecase) Arrange(ctx context.Context, actor Actor, workspaceID string, ids, expected []string) (_ []TriageStatus, err error) {
	ids, expected = loweredIDs(ids), loweredIDs(expected)
	event := AuditEvent{Action: AuditTriageStatusReorder, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"status_ids": ids}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var arranged []TriageStatus
	err = uc.manage(ctx, actor, workspaceID, func(w TriageStatusWriter, workspaceID string) error {
		statuses, err := w.TriageStatuses(ctx, workspaceID)
		if err != nil {
			return err
		}
		current := make([]string, len(statuses))
		for i, s := range statuses {
			current[i] = s.ID
		}
		if !slices.Equal(current, expected) {
			return TriageStatusChanged
		}
		if !nameEachOnce(ids, current) {
			return IncompleteTriageOrder
		}
		if err := w.ArrangeTriageStatuses(ctx, workspaceID, ids); err != nil {
			return err
		}
		arranged, err = w.TriageStatuses(ctx, workspaceID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return arranged, nil
}

// manage runs change with the workspace locked, if the actor may manage its intake.
func (uc TriageStatusUsecase) manage(ctx context.Context, actor Actor, workspaceID string, change func(w TriageStatusWriter, workspaceID string) error) error {
	return uc.Repo.WithTriageStatusTransaction(ctx, func(w TriageStatusWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, workspaceID, ManageIntake)
		if err != nil {
			return err
		}
		return change(w, workspace.ID)
	})
}
