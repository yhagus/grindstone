package biz

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// IntakeRequestUsecase takes requests through the forms of projects and shows them for review. A
// request never creates a work item by itself.
//
// Whoever holds SubmitIntake in the project can make one, and always reads their own. Whoever holds
// ViewIntake there reads all that are submitted. A request with files is made in two steps, so that
// nobody reviews one whose files are still on their way: Create keeps it for its author, who adds the
// files with AttachmentUsecase, and Submit hands it over.
type IntakeRequestUsecase struct {
	Repo  IntakeRequestRepo
	Audit *Auditor
	// TakesFiles reports whether the installation has object storage.
	TakesFiles bool
}

// NewIntakeRequest describes a request to make.
type NewIntakeRequest struct {
	// Key is a UUID that the client made up. The user makes one request with it, so a retry
	// changes nothing.
	Key, Title string
	// Answers are by the ID of the question.
	Answers map[string]FieldValue
	// WithAttachments keeps the request back until Submit.
	WithAttachments bool
}

// Create makes a request through the form with formID, which copies what the form says now. It
// returns the first request again when the actor made one with the key already, whatever else n says.
// Otherwise it returns, in this order, NotFound and Forbidden, ProjectArchived, IntakeFormArchived,
// IntakeDestinationUnavailable, RefusedAnswers, UnwantedAttachments, IntakeAttachmentRequired for a
// form that requires a file unless some follow, and Unavailable for files without object storage.
func (uc IntakeRequestUsecase) Create(ctx context.Context, actor Actor, workspaceID, projectID, formID string, n NewIntakeRequest) (saved ReachedIntakeRequest, err error) {
	event := AuditEvent{Action: AuditIntakeRequestCreate, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"project_id": strings.ToLower(projectID), "form_id": strings.ToLower(formID), "with_attachments": n.WithAttachments}}
	repeated := false
	defer func() {
		if !repeated {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	err = uc.Repo.WithIntakeRequestTransaction(ctx, func(w IntakeRequestWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		// The lock of the workspace is held, so a concurrent call with the key is over.
		former, err := w.KeyedIntakeRequest(ctx, workspace.ID, actor.UserID, n.Key)
		if err == nil {
			repeated = true
			saved, err = readIntakeRequest(ctx, w, actor, workspace.ID, former)
			return err
		}
		if !errors.Is(err, NotFound) {
			return err
		}
		q, err := uc.compose(ctx, w, actor, workspace.ID, projectID, formID, n)
		if err != nil {
			return err
		}
		if err := q.begin(n.WithAttachments); err != nil {
			return err
		}
		if err := w.InsertIntakeRequest(ctx, q, n.Key); err != nil {
			return err
		}
		saved, err = readIntakeRequest(ctx, w, actor, workspace.ID, q.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeRequest{}, err
	}
	event.Details["request_id"] = saved.ID
	return saved, nil
}

// compose returns the request that n describes, or what Create says against it.
func (uc IntakeRequestUsecase) compose(ctx context.Context, r intakeQueueReader, actor Actor, workspaceID, projectID, formID string, n NewIntakeRequest) (IntakeRequest, error) {
	p, err := r.Project(ctx, workspaceID, projectID)
	if err != nil {
		return IntakeRequest{}, err
	}
	if _, err := requireIntake(ctx, r, actor, workspaceID, p.ID, SubmitIntake); err != nil {
		return IntakeRequest{}, err
	}
	f, err := r.IntakeForm(ctx, workspaceID, p.ID, formID)
	if err != nil {
		return IntakeRequest{}, err
	}
	q, err := composeIntakeRequest(ctx, r, p, f, n, uc.TakesFiles)
	q.SubmittedBy.ID = actor.UserID
	return q, err
}

// composeIntakeRequest returns the request that n describes through f, which is a form of p, without its author. It
// returns what requireOpenIntake does, then RefusedAnswers, UnwantedAttachments, IntakeAttachmentRequired and, for files that the
// installation does not take, Unavailable.
func composeIntakeRequest(ctx context.Context, r fieldPlaceReader, p Project, f IntakeForm, n NewIntakeRequest, takesFiles bool) (IntakeRequest, error) {
	d, err := requireOpenIntake(ctx, r, p, f, f.ListID)
	if err != nil {
		return IntakeRequest{}, err
	}
	questions, err := d.questions(ctx, f)
	if err != nil {
		return IntakeRequest{}, err
	}
	answers, err := answerQuestions(ctx, questions, n.Answers)
	if err != nil {
		return IntakeRequest{}, err
	}
	q := IntakeRequest{WorkspaceID: p.WorkspaceID, ProjectID: p.ID, Title: n.Title, Form: NamedReference{f.ID, f.Name}, Destination: NamedReference{d.list.ID, d.list.Name},
		DestinationScopeID: d.list.ScopeID(), Answers: answers, Attachments: f.Attachments, Status: TriageStatus{Kind: TriageSubmitted}}
	if err := q.requireFiles(n.WithAttachments); err != nil {
		return IntakeRequest{}, err
	}
	if n.WithAttachments && !takesFiles {
		return IntakeRequest{}, Unavailable
	}
	return q, nil
}

// begin gives q, which is new, its ID and the present moment. Without files to follow it is submitted.
func (q *IntakeRequest) begin(withAttachments bool) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	q.ID, q.CreatedAt = id.String(), time.Now().UTC().Truncate(time.Microsecond)
	q.UpdatedAt = q.CreatedAt
	if !withAttachments {
		q.SubmittedAt = &q.CreatedAt
	}
	return nil
}

// Submit hands the request with id over for review with the files that are complete. Nobody adds
// one afterwards. A submitted request stays as it is and is returned again. Submit returns, in this
// order, NotFound for the request of anybody else, Forbidden without SubmitIntake, ProjectArchived,
// IntakeFormArchived, IntakeDestinationUnavailable and IntakeAttachmentRequired.
func (uc IntakeRequestUsecase) Submit(ctx context.Context, actor Actor, workspaceID, id string) (saved ReachedIntakeRequest, err error) {
	event := AuditEvent{Action: AuditIntakeRequestSubmit, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"request_id": strings.ToLower(id)}}
	repeated := false
	defer func() {
		if !repeated {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	err = uc.Repo.WithIntakeRequestTransaction(ctx, func(w IntakeRequestWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		q, err := reachIntakeRequest(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		if q.SubmittedBy.ID != actor.UserID {
			return NotFound
		}
		event.Details["project_id"], event.Details["form_id"] = q.ProjectID, q.Form.ID
		if repeated = q.submitted(); !repeated {
			if _, err := requireIntake(ctx, w, actor, q.WorkspaceID, q.ProjectID, SubmitIntake); err != nil {
				return err
			}
			if err := requireSubmittable(ctx, w, q); err != nil {
				return err
			}
			if err := w.SubmitIntakeRequest(ctx, q, time.Now().UTC().Truncate(time.Microsecond)); err != nil {
				return err
			}
		}
		saved, err = readIntakeRequest(ctx, w, actor, workspace.ID, q.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeRequest{}, err
	}
	return saved, nil
}

// requireSubmittable returns what stands in the way of q, which nobody submitted: what requireOpenIntake returns, or
// IntakeAttachmentRequired. It does not ask who submits it.
func requireSubmittable(ctx context.Context, w IntakeRequestWriter, q IntakeRequest) error {
	p, err := w.Project(ctx, q.WorkspaceID, q.ProjectID)
	if err != nil {
		return err
	}
	f, err := w.IntakeForm(ctx, q.WorkspaceID, q.ProjectID, q.Form.ID)
	if err != nil {
		return err
	}
	// The answers are for the list that the form had then.
	if _, err := requireOpenIntake(ctx, w, p, f, q.Destination.ID); err != nil {
		return err
	}
	if q.Attachments != RequiredAttachments {
		return nil
	}
	files, err := w.Attachments(ctx, q.WorkspaceID, q.attachmentOwner())
	if err == nil && len(files) == 0 {
		return IntakeAttachmentRequired
	}
	return err
}

// Requests returns the requests of the project that query selects, the newest first and
// without their answers, and how many there are. With mine, and those that are not submitted in any case,
// they are those of the actor, who needs no permission for that, and otherwise it needs ViewIntake. It returns NotFound for somebody who has
// nothing to do with the project.
func (uc IntakeRequestUsecase) Requests(ctx context.Context, actor Actor, workspaceID, projectID string, mine bool, query IntakeRequestQuery) (found []IntakeRequest, total int, err error) {
	query.FormID = strings.ToLower(query.FormID)
	mine = mine || query.Unsubmitted
	if mine {
		query.SubmittedBy = actor.UserID
	}
	err = readAsMember(ctx, uc.Repo.WithIntakeRequestReader, actor, workspaceID, func(r IntakeRequestReader, workspaceID string) error {
		p, err := r.Project(ctx, workspaceID, projectID)
		if err != nil {
			return err
		}
		_, refusal := requireIntake(ctx, r, actor, workspaceID, p.ID, ViewIntake)
		if refusal != nil && (!mine || !errors.Is(refusal, Forbidden) && !errors.Is(refusal, NotFound)) {
			return refusal
		}
		if found, total, err = r.IntakeRequests(ctx, workspaceID, p.ID, query); err != nil {
			return err
		}
		if total == 0 && errors.Is(refusal, NotFound) {
			return NotFound
		}
		found, err = showDestinations(ctx, r, actor, workspaceID, found...)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return found, total, nil
}

// Request returns the request with id as reachIntakeRequest finds it.
func (uc IntakeRequestUsecase) Request(ctx context.Context, actor Actor, workspaceID, id string) (found ReachedIntakeRequest, err error) {
	err = readAsMember(ctx, uc.Repo.WithIntakeRequestReader, actor, workspaceID, func(r IntakeRequestReader, workspaceID string) error {
		found, err = readIntakeRequest(ctx, r, actor, workspaceID, id)
		return err
	})
	if err != nil {
		return ReachedIntakeRequest{}, err
	}
	return found, nil
}
