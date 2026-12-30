package biz

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// IntakeRequest is what somebody asked for through a form. It keeps its own copy of everything that
// the form said, so nothing changes that after the submission. IntakeReviewUsecase changes the rest.
type IntakeRequest struct {
	ID, WorkspaceID, ProjectID, Title string
	// Form has the name of the form at the time of the request.
	Form NamedReference
	// Destination is the list for which the request was made, with its name then. Its ID is empty
	// once the list is purged.
	Destination NamedReference
	// DestinationScopeID is the scope that decides who reaches the list, or the one from the time
	// of the request once the list is purged.
	DestinationScopeID string
	Answers            []IntakeAnswer
	// Attachments is what the form said about files.
	Attachments AttachmentRule
	// SubmittedBy is empty once the account is deleted, and for an Anonymous request.
	SubmittedBy NamedReference
	// Anonymous is set when somebody without an account made the request through a published form.
	Anonymous bool
	// DraftToken is the secret of whoever makes an Anonymous request, and empty once it is submitted. They have no other way
	// to name the request, so keep it out of the log and of every reply to members.
	DraftToken string
	CreatedAt  time.Time
	// SubmittedAt is nil while the author still sends files. Only they find the request until then.
	SubmittedAt *time.Time
	// Status is TriageSubmitted before the review, also without a submission.
	Status TriageStatus
	// UpdatedAt is later after every change of the status, so it tells two states of the review apart.
	UpdatedAt time.Time
	// SnoozedUntil is nil unless the status is TriageSnoozed.
	SnoozedUntil *time.Time
	// DuplicateRequestID and DuplicateItemID name what a TriageDuplicate repeats. One of them is set until
	// that is purged.
	DuplicateRequestID, DuplicateItemID string
	// WorkItemID is the work item that a TriageAccepted request became, empty once that is purged.
	WorkItemID string
}

func (q IntakeRequest) submitted() bool { return q.SubmittedAt != nil }

// IntakeAnswer is a question as the author read it, with their answer.
type IntakeAnswer struct {
	// Question has no Default.
	Question IntakeQuestion
	// Value is nil for none.
	Value FieldValue
}

// RefusedAnswers is what is wrong with the answers of a request, by the IDs of the questions:
// FieldValueRequired, InvalidFieldValue or UnknownIntakeQuestion.
type RefusedAnswers map[string]Failure

func (e RefusedAnswers) Error() string {
	refused := make([]string, 0, len(e))
	for _, id := range slices.Sorted(maps.Keys(e)) {
		refused = append(refused, fmt.Sprintf("%s: %s", id, e[id]))
	}
	return strings.Join(refused, "; ")
}

// answerQuestions returns the answers in raw, which are by the ID of a question, to those of questions
// that are asked. A question that raw does not name gets its default, and nil in raw is no answer. It
// returns RefusedAnswers for everything that is wrong.
func answerQuestions(ctx context.Context, questions []AskedQuestion, raw map[string]FieldValue) ([]IntakeAnswer, error) {
	given := make(map[string]FieldValue, len(raw))
	for id, value := range raw {
		given[strings.ToLower(id)] = value
	}
	refused, answers := RefusedAnswers{}, []IntakeAnswer{}
	for _, q := range questions {
		if !q.Asked {
			continue
		}
		answer, named := given[q.ID]
		if !named {
			answer = q.Default
		}
		delete(given, q.ID)
		value, err := q.value(ctx, answer)
		switch {
		case errors.Is(err, InvalidFieldValue):
			refused[q.ID] = InvalidFieldValue
		case err != nil:
			return nil, err
		case value == nil && q.Required:
			refused[q.ID] = FieldValueRequired
		}
		q.Default = nil
		answers = append(answers, IntakeAnswer{Question: q.IntakeQuestion, Value: value})
	}
	for id := range given {
		refused[id] = UnknownIntakeQuestion
	}
	if len(refused) > 0 {
		return nil, refused
	}
	return answers, nil
}

// intakeRequestReader reads single requests.
type intakeRequestReader interface {
	// IntakeRequest returns the request with id of the workspace, submitted or not, or NotFound. One
	// of a project in the Trash does not exist for it.
	IntakeRequest(ctx context.Context, workspaceID, id string) (IntakeRequest, error)
}

// reachIntakeRequest returns the request with id. It returns NotFound unless the actor made it or,
// once it is submitted, holds ViewIntake in the project.
func reachIntakeRequest(ctx context.Context, r interface {
	accessReader
	intakeRequestReader
}, actor Actor, workspaceID, id string) (IntakeRequest, error) {
	q, err := r.IntakeRequest(ctx, workspaceID, strings.ToLower(id))
	if err != nil {
		return IntakeRequest{}, err
	}
	if q.SubmittedBy.ID == actor.UserID {
		return q, nil
	}
	if !q.submitted() {
		return IntakeRequest{}, NotFound
	}
	if _, err := requireIntake(ctx, r, actor, workspaceID, q.ProjectID, ViewIntake); err != nil {
		if errors.Is(err, Forbidden) {
			err = NotFound
		}
		return IntakeRequest{}, err
	}
	return q, nil
}

// showDestinations returns requests without the destinations that the actor does not reach.
func showDestinations(ctx context.Context, r navigationReader, actor Actor, workspaceID string, requests ...IntakeRequest) ([]IntakeRequest, error) {
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	shown := slices.Clone(requests)
	for i, q := range shown {
		if !state.Decide(actor.UserID, q.DestinationScopeID).Reaches() {
			shown[i].Destination = NamedReference{}
		}
	}
	return shown, nil
}

// readIntakeRequest is reachIntakeRequest for a reply.
func readIntakeRequest(ctx context.Context, r intakeQueueReader, actor Actor, workspaceID, id string) (ReachedIntakeRequest, error) {
	q, err := reachIntakeRequest(ctx, r, actor, workspaceID, id)
	if err != nil {
		return ReachedIntakeRequest{}, err
	}
	return describeIntakeRequest(ctx, r, actor, q)
}

// IntakeRequestQuery selects requests of a project.
type IntakeRequestQuery struct {
	// FormID and SubmittedBy are empty for any.
	FormID, SubmittedBy string
	// Statuses are the kinds of which the status is one, empty for any.
	Statuses []TriageKind
	// Title is text that the title has, whatever the case, and empty for any title.
	Title string
	// Unsubmitted chooses the requests that wait for their files, instead of the submitted ones.
	Unsubmitted   bool
	Offset, Limit int
}

// intakeQueueReader reads the requests of projects and what decides access to them.
type intakeQueueReader interface {
	intakeFormReader
	intakeRequestReader
	itemReferenceReader
	// IntakeRequests returns the requests of the project that q selects, the newest first
	// and without their answers, and how many there are.
	IntakeRequests(ctx context.Context, workspaceID, projectID string, q IntakeRequestQuery) ([]IntakeRequest, int, error)
}

// IntakeRequestReader reads requests at one moment.
type IntakeRequestReader interface {
	memberWorkspaceReader
	intakeQueueReader
}

// IntakeRequestWriter adds requests inside one transaction, with the workspace locked.
type IntakeRequestWriter interface {
	workspaceLocker
	intakeQueueReader
	attachmentReader
	// KeyedIntakeRequest returns the ID of the request that the user made with key, or NotFound.
	KeyedIntakeRequest(ctx context.Context, workspaceID, userID, key string) (string, error)
	// InsertIntakeRequest stores q with the key of its author.
	InsertIntakeRequest(ctx context.Context, q IntakeRequest, key string) error
	// SubmitIntakeRequest stores that the author submitted q at the moment at. It returns NotFound
	// unless the request is there and waits for that.
	SubmitIntakeRequest(ctx context.Context, q IntakeRequest, at time.Time) error
}

// IntakeRequestRepo stores the requests of projects.
type IntakeRequestRepo interface {
	// WithIntakeRequestReader runs fn on one snapshot of the database.
	WithIntakeRequestReader(context.Context, func(IntakeRequestReader) error) error
	WithIntakeRequestTransaction(context.Context, func(IntakeRequestWriter) error) error
}

// requireFiles returns what q, a new request, says against its files.
func (q IntakeRequest) requireFiles(follow bool) error {
	switch {
	case follow && q.Attachments == NoAttachments:
		return UnwantedAttachments
	case !follow && q.Attachments == RequiredAttachments:
		return IntakeAttachmentRequired
	default:
		return nil
	}
}
