package biz

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// triageTransitions are the statuses to which a decision leads from each one. A snoozed request has
// to be resumed and a closed one reopened before anything else happens to it, and nothing leads away from
// TriageAccepted, because the work item is there. AcceptIntakeRequest alone leads to it.
var triageTransitions = map[TriageKind][]TriageKind{
	TriageSubmitted:        {TriageUnderReview, TriageNeedsInformation, TriageSnoozed, TriageDuplicate, TriageRejected, TriageAccepted},
	TriageUnderReview:      {TriageSubmitted, TriageNeedsInformation, TriageSnoozed, TriageDuplicate, TriageRejected, TriageAccepted},
	TriageNeedsInformation: {TriageSubmitted, TriageUnderReview, TriageSnoozed, TriageDuplicate, TriageRejected, TriageAccepted},
	TriageSnoozed:          {TriageUnderReview},
	TriageDuplicate:        {TriageUnderReview},
	TriageRejected:         {TriageUnderReview},
}

// leadsTo reports whether a request in k can come to the status next.
func (k TriageKind) leadsTo(next TriageKind) bool { return slices.Contains(triageTransitions[k], next) }

// IntakeEventKind says what happened to a request in its review.
type IntakeEventKind string

const (
	IntakeMoved IntakeEventKind = "moved"
	// IntakeAsked is a question to the author, and IntakeAnswered their answer to it.
	IntakeAsked    IntakeEventKind = "asked"
	IntakeAnswered IntakeEventKind = "answered"
	IntakeSnoozed  IntakeEventKind = "snoozed"
	// IntakeResumed is the end of a snooze by a reviewer, and IntakeExpired the one by the time.
	IntakeResumed         IntakeEventKind = "resumed"
	IntakeExpired         IntakeEventKind = "expired"
	IntakeMarkedDuplicate IntakeEventKind = "marked_duplicate"
	IntakeRejected        IntakeEventKind = "rejected"
	IntakeReopened        IntakeEventKind = "reopened"
	IntakeAccepted        IntakeEventKind = "accepted"
	// intakeMessaged is any other message. It changes no status, so the history goes without it.
	intakeMessaged IntakeEventKind = "messaged"
)

// eventBetween returns what a reviewer does who takes a request from one status to the other.
func eventBetween(from, to TriageKind) IntakeEventKind {
	switch {
	case to == TriageNeedsInformation:
		return IntakeAsked
	case to == TriageSnoozed:
		return IntakeSnoozed
	case to == TriageDuplicate:
		return IntakeMarkedDuplicate
	case to == TriageRejected:
		return IntakeRejected
	case to == TriageAccepted:
		return IntakeAccepted
	case from == TriageSnoozed:
		return IntakeResumed
	case from == TriageDuplicate || from == TriageRejected:
		return IntakeReopened
	default:
		return IntakeMoved
	}
}

// maxIntakeHistory is how many entries of a history a reader gets.
const maxIntakeHistory = 200

// IntakeEvent is an entry in the history of a request. That tells about its review alone: the work
// item of an accepted request has a history of its own.
type IntakeEvent struct {
	ID            string
	Kind          IntakeEventKind
	Before, After TriageKind
	// Actor is empty for IntakeExpired and once the account is deleted.
	Actor NamedReference
	// Message is the question or the reason. Whoever reads the request reads it, its author included.
	Message string
	// SnoozedUntil is nil unless the kind is IntakeSnoozed.
	SnoozedUntil *time.Time
	CreatedAt    time.Time
}

// IntakeMessage is a part of the discussion between the reviewers of a request and its author.
//
// It is no Comment. A comment belongs to somebody who may view a work item or a page, and it brings
// threads, mentions, reactions, assignments, subscriptions and conversions, each of which would need a rule of
// its own for an author who sees nothing else of the project. This discussion has two sides and one order.
type IntakeMessage struct {
	ID string
	// Author is empty once the account is deleted.
	Author NamedReference
	Body   string
	// Question is set when a reviewer asked the author of the request for information with it.
	Question  bool
	CreatedAt time.Time
}

// ReachedIntakeRequest is a request as one user may see it, with what they may do about it.
type ReachedIntakeRequest struct {
	IntakeRequest
	// DuplicateRequest, DuplicateItem and WorkItem are empty for what the request does not have, for
	// what the user may not see and for what is deleted. Nothing tells the three apart.
	DuplicateRequest IntakeRequestReference
	DuplicateItem    ItemReference
	WorkItem         ItemReference
	// Next are the statuses that the user can give the request now.
	Next []TriageKind
	// CanReply reports whether they can write in the discussion.
	CanReply bool
	// AnswerRights are what the user may do with the custom fields of the answers, by the ID of the field. It is nil for
	// whoever does not decide about the request, and has no entry for a field that is deleted.
	AnswerRights map[string]FieldRights
}

// FieldRights are what somebody may do with a custom field of a work item.
type FieldRights struct{ View, Edit bool }

// IntakeRequestReference names a request.
type IntakeRequestReference struct{ ID, ProjectID, Title string }

func (q IntakeRequest) reference() IntakeRequestReference {
	return IntakeRequestReference{q.ID, q.ProjectID, q.Title}
}

// describeIntakeRequest returns q, which the actor may read, with everything else that they may know.
func describeIntakeRequest(ctx context.Context, r intakeQueueReader, actor Actor, q IntakeRequest) (ReachedIntakeRequest, error) {
	shown, err := showDestinations(ctx, r, actor, q.WorkspaceID, q)
	if err != nil {
		return ReachedIntakeRequest{}, err
	}
	reached := ReachedIntakeRequest{IntakeRequest: shown[0]}
	if linked := named(q.DuplicateItemID, q.WorkItemID); len(linked) > 0 {
		visible, err := r.ItemReferences(ctx, actor, q.WorkspaceID, linked)
		if err != nil {
			return ReachedIntakeRequest{}, err
		}
		for _, i := range visible {
			if i.ID == q.WorkItemID {
				reached.WorkItem = i
			} else {
				reached.DuplicateItem = i
			}
		}
	}
	if q.DuplicateRequestID != "" {
		repeated, err := reachSubmittedRequest(ctx, r, actor, q.WorkspaceID, q.DuplicateRequestID)
		if err != nil && !errors.Is(err, NotFound) {
			return ReachedIntakeRequest{}, err
		}
		reached.DuplicateRequest = repeated.reference()
	}
	if !q.submitted() {
		return reached, nil
	}
	p, err := r.Project(ctx, q.WorkspaceID, q.ProjectID)
	if err != nil || p.requireActive() != nil {
		return reached, err
	}
	reviews, err := triages(ctx, r, actor, q)
	if reviews {
		reached.Next = triageTransitions[q.Status.Kind]
		if reached.AnswerRights, err = q.answerRights(ctx, r, actor); err != nil {
			return ReachedIntakeRequest{}, err
		}
	}
	reached.CanReply = reviews || q.SubmittedBy.ID == actor.UserID
	return reached, err
}

// answerRights returns the ReachedIntakeRequest.AnswerRights of the actor, who decides about q: those on a work item that they
// create in the destination, or in the project when they do not reach that.
func (q IntakeRequest) answerRights(ctx context.Context, r intakeQueueReader, actor Actor) (map[string]FieldRights, error) {
	defined, err := r.CustomFields(ctx, q.WorkspaceID)
	if err != nil {
		return nil, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, q.WorkspaceID)
	if err != nil {
		return nil, err
	}
	// The scope of a project has its ID.
	item := Resource{Kind: WorkItemResource, ScopeID: q.ProjectID, CreatorID: actor.UserID}
	if state.Decide(actor.UserID, q.DestinationScopeID).Reaches() {
		item.ScopeID, item.ListID = q.DestinationScopeID, q.Destination.ID
	}
	decision, fields, rights := state.DecideOn(actor.UserID, item), fieldsByID(defined), map[string]FieldRights{}
	for _, answer := range q.Answers {
		if field, found := fields[answer.Question.FieldID]; found {
			rights[field.ID] = FieldRights{View: decision.Permits(Action{Permission: ViewWorkItemField, Target: field.Key}),
				Edit: decision.Permits(Action{Permission: EditWorkItemField, Target: field.Key})}
		}
	}
	return rights, nil
}

// triages reports whether the actor, who may read q, decides about it.
func triages(ctx context.Context, r accessReader, actor Actor, q IntakeRequest) (bool, error) {
	state, err := r.ActorAccess(ctx, actor, q.WorkspaceID, q.ProjectID)
	if err != nil {
		return false, err
	}
	return state.Decide(actor.UserID, q.ProjectID).Allows(TriageIntake), nil
}

// requireTriage returns Forbidden unless the actor, who may read q, decides about it.
func requireTriage(ctx context.Context, r accessReader, actor Actor, q IntakeRequest) error {
	allowed, err := triages(ctx, r, actor, q)
	if err == nil && !allowed {
		return Forbidden
	}
	return err
}

// reachSubmittedRequest is reachIntakeRequest for a request under review. Before the submission there is
// none, so it returns NotFound to the author too.
func reachSubmittedRequest(ctx context.Context, r interface {
	accessReader
	intakeRequestReader
}, actor Actor, workspaceID, id string) (IntakeRequest, error) {
	q, err := reachIntakeRequest(ctx, r, actor, workspaceID, id)
	if err == nil && !q.submitted() {
		return IntakeRequest{}, NotFound
	}
	return q, err
}

// TriageDecision describes another status for a request.
type TriageDecision struct {
	// From is the UpdatedAt of the request that the reviewer saw.
	From time.Time
	// To is any status except TriageAccepted.
	To TriageKind
	// Message is the question for TriageNeedsInformation and otherwise the reason. It can be empty except
	// for that and for TriageRejected.
	Message string
	// SnoozedUntil is for TriageSnoozed alone.
	SnoozedUntil *time.Time
	// One of the two is for TriageDuplicate: what the request repeats.
	DuplicateRequestID, DuplicateItemID string
}

// requireComplete returns, joined, MissingIntakeMessage, MisplacedIntakeSnooze and MisplacedIntakeDuplicate.
func (d TriageDecision) requireComplete() error {
	var refused error
	if d.Message == "" && (d.To == TriageNeedsInformation || d.To == TriageRejected) {
		refused = MissingIntakeMessage
	}
	if (d.SnoozedUntil != nil) != (d.To == TriageSnoozed) {
		refused = errors.Join(refused, MisplacedIntakeSnooze)
	}
	wanted := 0
	if d.To == TriageDuplicate {
		wanted = 1
	}
	if len(named(d.DuplicateRequestID, d.DuplicateItemID)) != wanted {
		refused = errors.Join(refused, MisplacedIntakeDuplicate)
	}
	return refused
}

// requireDuplicate returns UnavailableDuplicateRequest or UnavailableDuplicateItem unless the actor may see
// what d names, and IntakeDuplicateCycle when that is q or repeats it itself.
func (d TriageDecision) requireDuplicate(ctx context.Context, r IntakeReviewWriter, actor Actor, q IntakeRequest) error {
	if d.DuplicateItemID != "" {
		visible, err := r.ItemReferences(ctx, actor, q.WorkspaceID, []string{d.DuplicateItemID})
		if err == nil && len(visible) == 0 {
			return UnavailableDuplicateItem
		}
		return err
	}
	if d.DuplicateRequestID == "" {
		return nil
	}
	repeated, err := reachSubmittedRequest(ctx, r, actor, q.WorkspaceID, d.DuplicateRequestID)
	if errors.Is(err, NotFound) {
		return UnavailableDuplicateRequest
	}
	if err != nil {
		return err
	}
	chain, err := r.RepeatedIntakeRequests(ctx, q.WorkspaceID, repeated.ID)
	if err == nil && slices.Contains(chain, q.ID) {
		return IntakeDuplicateCycle
	}
	return err
}

// Acceptance describes the work item that a request becomes. What it leaves out comes from the request.
type Acceptance struct {
	// From is the UpdatedAt of the request that the reviewer saw.
	From time.Time
	// Title is nil for that of the request.
	Title *string
	// ListID is empty for the destination of the request.
	ListID string
	// StatusID and Description are those of a NewWorkItem.
	StatusID, Description *string
	// CustomFields are values by the key of a custom field. They count instead of the answers for the
	// same fields, and nil leaves an answer out. That is always a choice of the reviewer: without an entry an answer that they may
	// not fill in stops the acceptance.
	CustomFields map[string]FieldValue
}

// IntakeReviewReader reads the review of requests at one moment.
type IntakeReviewReader interface {
	IntakeRequestReader
	// IntakeMessages returns limit messages about the request after offset, the oldest first, and how
	// many there are.
	IntakeMessages(ctx context.Context, workspaceID, requestID string, offset, limit int) ([]IntakeMessage, int, error)
	// IntakeEvents returns the last limit entries in the history of the request, the newest first.
	IntakeEvents(ctx context.Context, workspaceID, requestID string, limit int) ([]IntakeEvent, error)
}

// IntakeReviewWriter changes the review of requests inside one transaction, with the workspace locked.
type IntakeReviewWriter interface {
	WorkItemWriter
	intakeQueueReader
	// LockWorkspaceForCleanup locks the workspace as LockWorkspace does, in nobody's name.
	LockWorkspaceForCleanup(ctx context.Context, id string) error
	// IntakeRequestWorkspace returns the ID of the workspace with the request, or NotFound.
	IntakeRequestWorkspace(ctx context.Context, id string) (string, error)
	// RepeatedIntakeRequests returns the ID of the request and those of all that it repeats, directly or
	// through others, also of projects in the Trash.
	RepeatedIntakeRequests(ctx context.Context, workspaceID, id string) ([]string, error)
	// SaveIntakeReview stores the kind of the status of q, the end of its snooze, what it repeats and its
	// work item, and makes its UpdatedAt later.
	SaveIntakeReview(ctx context.Context, q IntakeRequest) error
	InsertIntakeEvent(ctx context.Context, q IntakeRequest, e IntakeEvent) error
	InsertIntakeMessage(ctx context.Context, q IntakeRequest, m IntakeMessage) error
}

// IntakeReviewRepo stores the review of requests.
type IntakeReviewRepo interface {
	WithIntakeReviewReader(context.Context, func(IntakeReviewReader) error) error
	WithIntakeReviewTransaction(context.Context, func(IntakeReviewWriter) error) error
	// DueIntakeSnoozes returns the IDs of up to limit requests whose snooze is over, in order and after the
	// ID after, which is empty at first. It leaves out those of projects that are archived or in the Trash.
	DueIntakeSnoozes(ctx context.Context, after string, limit int) ([]string, error)
}

// IntakeReviewedEvent is the kind of the outbox events about the review of requests.
const IntakeReviewedEvent = "intake.reviewed"

// intakeReviewPayload is the content of an IntakeReviewedEvent.
type intakeReviewPayload struct {
	WorkspaceID string          `json:"workspaceId"`
	RequestID   string          `json:"requestId"`
	Kind        IntakeEventKind `json:"kind"`
	ActorID     string          `json:"actorId"`
}

// newReviewID returns a new UUIDv7 and the present moment as PostgreSQL stores it.
func newReviewID() (string, time.Time, error) {
	id, err := uuid.NewV7()
	return id.String(), time.Now().UTC().Truncate(time.Microsecond), err
}

// canonical returns d with its IDs as PostgreSQL writes them.
func (d TriageDecision) canonical() TriageDecision {
	d.DuplicateRequestID, d.DuplicateItemID = strings.ToLower(d.DuplicateRequestID), strings.ToLower(d.DuplicateItemID)
	return d
}

// acceptedRequestReader reads from which intake requests work items came.
type acceptedRequestReader interface {
	accessReader
	intakeRequestReader
	// AcceptedIntakeRequest returns the ID of the request that became the work item, or an empty one. It does
	// not ask whether anybody may read the request.
	AcceptedIntakeRequest(ctx context.Context, workspaceID, itemID string) (string, error)
}

// sourceRequest returns the request that became i, or an empty reference without one and when the actor may not
// read it.
func (i ReachedWorkItem) sourceRequest(ctx context.Context, r acceptedRequestReader, actor Actor) (IntakeRequestReference, error) {
	id, err := r.AcceptedIntakeRequest(ctx, i.WorkspaceID, i.ID)
	if err != nil || id == "" {
		return IntakeRequestReference{}, err
	}
	q, err := reachSubmittedRequest(ctx, r, actor, i.WorkspaceID, id)
	if errors.Is(err, NotFound) {
		return IntakeRequestReference{}, nil
	}
	return q.reference(), err
}
