package biz

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"
)

// IntakeReviewUsecase decides about submitted requests and holds the discussion of them.
//
// Whoever may read a request reads its discussion and its history. A decision needs TriageIntake in the project
// too, and a message needs that or to be the author of the request. The methods return NotFound to somebody
// who may not read the request and before its submission, Forbidden without the permission, and
// ProjectArchived for a change in a project that is set aside.
type IntakeReviewUsecase struct {
	Repo  IntakeReviewRepo
	Items WorkItemUsecase
	Audit *Auditor
}

func reviewEvent(action AuditAction, workspaceID, id string) AuditEvent {
	return AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"request_id": strings.ToLower(id)}}
}

// Triage gives the request with id the status that d describes. It returns, in this order, what
// TriageDecision.requireComplete does, IntakeRequestChanged when the request is no longer as the decision
// started from, IntakeTransitionNotAllowed, and what TriageDecision.requireDuplicate does. A question joins the
// discussion.
func (uc IntakeReviewUsecase) Triage(ctx context.Context, actor Actor, workspaceID, id string, d TriageDecision) (saved ReachedIntakeRequest, err error) {
	d = d.canonical()
	event := reviewEvent(AuditIntakeRequestTriage, workspaceID, id)
	event.Details["status"] = string(d.To)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if err := d.requireComplete(); err != nil {
		return ReachedIntakeRequest{}, err
	}
	err = uc.Repo.WithIntakeReviewTransaction(ctx, func(w IntakeReviewWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		q, err := uc.open(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := requireActiveProject(ctx, w, workspace.ID, q.ProjectID); err != nil {
			return err
		}
		if !sameRevision(d.From, q.UpdatedAt) {
			return IntakeRequestChanged
		}
		if d.To == TriageAccepted || !q.Status.Kind.leadsTo(d.To) {
			return IntakeTransitionNotAllowed
		}
		if err := d.requireDuplicate(ctx, w, actor, q); err != nil {
			return err
		}
		entry := IntakeEvent{Kind: eventBetween(q.Status.Kind, d.To), Actor: NamedReference{ID: actor.UserID}, Message: d.Message, SnoozedUntil: d.SnoozedUntil}
		q.SnoozedUntil, q.DuplicateRequestID, q.DuplicateItemID = d.SnoozedUntil, d.DuplicateRequestID, d.DuplicateItemID
		if err := uc.move(ctx, w, q, d.To, entry); err != nil {
			return err
		}
		if d.To == TriageNeedsInformation {
			if _, err := insertIntakeMessage(ctx, w, q, IntakeMessage{Author: entry.Actor, Body: d.Message, Question: true}); err != nil {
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

// open returns the submitted request with id for somebody who decides about it.
func (uc IntakeReviewUsecase) open(ctx context.Context, w IntakeReviewWriter, actor Actor, workspaceID, id string) (IntakeRequest, error) {
	q, err := reachSubmittedRequest(ctx, w, actor, workspaceID, id)
	if err != nil {
		return IntakeRequest{}, err
	}
	return q, requireTriage(ctx, w, actor, q)
}

// move stores q, whose status was the one that it still names, with the status to, and entry in the
// history, and lets a worker tell whom it concerns.
func (uc IntakeReviewUsecase) move(ctx context.Context, w IntakeReviewWriter, q IntakeRequest, to TriageKind, entry IntakeEvent) error {
	entry.Before, entry.After = q.Status.Kind, to
	q.Status.Kind = to
	if err := w.SaveIntakeReview(ctx, q); err != nil {
		return err
	}
	var err error
	if entry.ID, entry.CreatedAt, err = newReviewID(); err != nil {
		return err
	}
	if err := w.InsertIntakeEvent(ctx, q, entry); err != nil {
		return err
	}
	return uc.announce(ctx, w, q, entry.Kind, entry.Actor.ID)
}

// announce records what happened to q for Notifier.intakeReviewed.
func (uc IntakeReviewUsecase) announce(ctx context.Context, w IntakeReviewWriter, q IntakeRequest, kind IntakeEventKind, actorID string) error {
	payload, err := json.Marshal(intakeReviewPayload{WorkspaceID: q.WorkspaceID, RequestID: q.ID, Kind: kind, ActorID: actorID})
	if err != nil {
		return err
	}
	_, err = uc.Items.Outbox.Record(ctx, w, OutboxMessage{Kind: IntakeReviewedEvent, Payload: payload})
	return err
}

func insertIntakeMessage(ctx context.Context, w IntakeReviewWriter, q IntakeRequest, m IntakeMessage) (IntakeMessage, error) {
	var err error
	if m.ID, m.CreatedAt, err = newReviewID(); err != nil {
		return IntakeMessage{}, err
	}
	return m, w.InsertIntakeMessage(ctx, q, m)
}

// Reply adds a message to the discussion of the request with id, whatever its status. When the author
// of the request writes while it needs information, that is the answer, and the request is under review again.
func (uc IntakeReviewUsecase) Reply(ctx context.Context, actor Actor, workspaceID, id, body string) (saved IntakeMessage, err error) {
	event := reviewEvent(AuditIntakeRequestReply, workspaceID, id)
	defer func() { uc.Audit.Result(ctx, event, err) }()
	err = uc.Repo.WithIntakeReviewTransaction(ctx, func(w IntakeReviewWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		q, err := reachSubmittedRequest(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		isAuthor := q.SubmittedBy.ID == actor.UserID
		if !isAuthor {
			if err := requireTriage(ctx, w, actor, q); err != nil {
				return err
			}
		}
		if err := requireActiveProject(ctx, w, workspace.ID, q.ProjectID); err != nil {
			return err
		}
		author, err := w.MemberNames(ctx, workspace.ID, []string{actor.UserID})
		if err != nil {
			return err
		}
		if len(author) == 0 {
			return NotFound
		}
		if saved, err = insertIntakeMessage(ctx, w, q, IntakeMessage{Author: author[0], Body: body}); err != nil {
			return err
		}
		if isAuthor && q.Status.Kind == TriageNeedsInformation {
			return uc.move(ctx, w, q, TriageUnderReview, IntakeEvent{Kind: IntakeAnswered, Actor: author[0]})
		}
		return uc.announce(ctx, w, q, intakeMessaged, actor.UserID)
	})
	if err != nil {
		return IntakeMessage{}, err
	}
	return saved, nil
}

// Accept creates the work item that a describes from the request with id, under all rules of
// WorkItemUsecase.Create and with the actor as its creator, and marks the request as accepted. Both happen or
// neither does. From then on the work item follows its list and the request stays accepted, also when somebody
// deletes the work item.
//
// There is never a second work item: with a request that is accepted already Accept changes nothing, returns the
// request and reports false, whatever a says. Otherwise it returns, in this order, IntakeRequestChanged,
// IntakeTransitionNotAllowed, IntakeDestinationUnavailable when the destination of the request is gone or the
// actor may not create work items there, UncreatableDestination for the same about a list that a names,
// RefusedValues with Forbidden for the custom fields that the actor may not fill in, and what
// WorkItemUsecase.Create does.
func (uc IntakeReviewUsecase) Accept(ctx context.Context, actor Actor, workspaceID, id string, a Acceptance) (saved ReachedIntakeRequest, created bool, err error) {
	a.ListID, a.StatusID, id = strings.ToLower(a.ListID), lowered(a.StatusID), strings.ToLower(id)
	event := reviewEvent(AuditIntakeRequestAccept, workspaceID, id)
	repeated := false
	defer func() {
		if !repeated {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	if err := requireBounded(a.CustomFields); err != nil {
		return ReachedIntakeRequest{}, false, err
	}
	err = uc.Repo.WithIntakeReviewTransaction(ctx, func(w IntakeReviewWriter) error {
		// A request never leaves its project, so this is whom the creation concerns. Whether the actor may
		// know of the request shows below.
		before, err := w.IntakeRequest(ctx, workspaceID, id)
		if err != nil && !errors.Is(err, NotFound) {
			return err
		}
		workspace, err := lockAround(ctx, w, actor, workspaceID, cmp.Or(before.ProjectID, workspaceID), namedIDs(a.CustomFields)...)
		if err != nil {
			return err
		}
		q, err := uc.open(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		// The lock of the workspace is held, so a competing acceptance is over.
		if repeated = q.Status.Kind == TriageAccepted; repeated {
			saved, err = readIntakeRequest(ctx, w, actor, workspace.ID, q.ID)
			return err
		}
		p, err := w.Project(ctx, workspace.ID, q.ProjectID)
		if err != nil {
			return err
		}
		if err := p.requireActive(); err != nil {
			return err
		}
		if !sameRevision(a.From, q.UpdatedAt) {
			return IntakeRequestChanged
		}
		if !q.Status.Kind.leadsTo(TriageAccepted) {
			return IntakeTransitionNotAllowed
		}
		n, leftOut, err := acceptedItem(ctx, w, actor, p, q, a)
		if err != nil {
			return err
		}
		if len(leftOut) > 0 {
			event.Details["left_out_fields"] = leftOut
		}
		item, err := uc.Items.create(ctx, w, actor, workspace.ID, n)
		if err != nil {
			return err
		}
		event.Details["item_id"] = item.ID
		q.WorkItemID = item.ID
		if err := uc.move(ctx, w, q, TriageAccepted, IntakeEvent{Kind: IntakeAccepted, Actor: NamedReference{ID: actor.UserID}}); err != nil {
			return err
		}
		saved, err = readIntakeRequest(ctx, w, actor, workspace.ID, q.ID)
		return err
	})
	if err != nil {
		return ReachedIntakeRequest{}, false, err
	}
	return saved, !repeated, nil
}

// acceptedItem returns the work item that q becomes in the project, ready for WorkItemUsecase.create, with the keys of the custom fields
// whose answers a leaves out, in order. Otherwise it returns what Accept says about the list and the custom fields.
func acceptedItem(ctx context.Context, w IntakeReviewWriter, actor Actor, p Project, q IntakeRequest, a Acceptance) (n NewWorkItem, leftOut []string, err error) {
	unavailable := IntakeDestinationUnavailable
	if a.ListID != "" {
		unavailable = UncreatableDestination
	}
	d, err := findIntakeDestination(ctx, w, p, cmp.Or(a.ListID, q.Destination.ID))
	if err != nil {
		return NewWorkItem{}, nil, err
	}
	if !d.found {
		return NewWorkItem{}, nil, unavailable
	}
	state, err := w.ActorAccess(ctx, actor, p.WorkspaceID, d.list.ScopeID())
	if err != nil {
		return NewWorkItem{}, nil, err
	}
	if at := state.Decide(actor.UserID, d.list.ScopeID()); !at.Reaches() || !at.Allows(CreateWorkItem) {
		return NewWorkItem{}, nil, unavailable
	}
	defined, err := w.CustomFields(ctx, p.WorkspaceID)
	if err != nil {
		return NewWorkItem{}, nil, err
	}
	values := map[string]FieldValue{}
	for _, answer := range q.Answers {
		// The request keeps the answer for a field that is deleted by now.
		if field, found := fieldsByID(defined)[answer.Question.FieldID]; found && answer.Value != nil {
			values[field.Key] = answer.Value
			if chosen, named := a.CustomFields[field.Key]; named && chosen == nil {
				leftOut = append(leftOut, field.Key)
			}
		}
	}
	slices.Sort(leftOut)
	maps.Copy(values, a.CustomFields)
	rights, refused := state.DecideOn(actor.UserID, newItemResource(actor, d.list)), RefusedValues{}
	for _, field := range defined {
		value, named := values[field.Key]
		if !named {
			continue
		}
		permitted := rights.Permits(Action{Permission: EditWorkItemField, Target: field.Key})
		switch {
		case value == nil && (!permitted || !d.fields[field.ID]):
			// There is nothing to take away.
			delete(values, field.Key)
		case !permitted:
			refused[field.Key] = Forbidden
		}
	}
	if len(refused) > 0 {
		return NewWorkItem{}, nil, refused
	}
	title := q.Title
	replace(&title, a.Title)
	n = NewWorkItem{ListID: d.list.ID, StatusID: a.StatusID, WorkItemValues: WorkItemValues{Title: &title, Description: a.Description, CustomFields: values}}
	return n.canonicalized(), leftOut, nil
}

// Messages returns limit messages about the request with id after offset, the oldest first, and how many
// there are.
func (uc IntakeReviewUsecase) Messages(ctx context.Context, actor Actor, workspaceID, id string, offset, limit int) (found []IntakeMessage, total int, err error) {
	err = readAsMember(ctx, uc.Repo.WithIntakeReviewReader, actor, workspaceID, func(r IntakeReviewReader, workspaceID string) error {
		q, err := reachSubmittedRequest(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		found, total, err = r.IntakeMessages(ctx, workspaceID, q.ID, offset, limit)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	return found, total, nil
}

// History returns what happened to the request with id since its submission, the newest first and no more than maxIntakeHistory entries.
func (uc IntakeReviewUsecase) History(ctx context.Context, actor Actor, workspaceID, id string) (found []IntakeEvent, err error) {
	err = readAsMember(ctx, uc.Repo.WithIntakeReviewReader, actor, workspaceID, func(r IntakeReviewReader, workspaceID string) error {
		q, err := reachSubmittedRequest(ctx, r, actor, workspaceID, id)
		if err != nil {
			return err
		}
		found, err = r.IntakeEvents(ctx, workspaceID, q.ID, maxIntakeHistory)
		return err
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// endSnooze puts the request with id under review again if its snooze is over.
//
// Any number of callers can run at once and stop at any point. Everything is in one transaction with the
// workspace locked, and whoever comes later finds the request awake. The audit trail names nobody for it.
func (uc IntakeReviewUsecase) endSnooze(ctx context.Context, id string) error {
	wokenIn := ""
	err := uc.Repo.WithIntakeReviewTransaction(ctx, func(w IntakeReviewWriter) error {
		workspaceID, err := w.IntakeRequestWorkspace(ctx, id)
		if err != nil {
			return err
		}
		if err := w.LockWorkspaceForCleanup(ctx, workspaceID); err != nil {
			return err
		}
		q, err := w.IntakeRequest(ctx, workspaceID, id)
		if err != nil {
			return err
		}
		now, err := w.Now(ctx)
		if err != nil || q.Status.Kind != TriageSnoozed || q.SnoozedUntil.After(now) {
			return err
		}
		if err := requireActiveProject(ctx, w, workspaceID, q.ProjectID); err != nil {
			return err
		}
		q.SnoozedUntil = nil
		wokenIn = workspaceID
		return uc.move(ctx, w, q, TriageUnderReview, IntakeEvent{Kind: IntakeExpired})
	})
	if errors.Is(err, NotFound) || errors.Is(err, ProjectArchived) {
		// It is deleted or its project set aside meanwhile. When that returns, a later round finds it again.
		return nil
	}
	if err == nil && wokenIn != "" {
		uc.Audit.Result(ctx, reviewEvent(AuditIntakeRequestWake, wokenIn, id), nil)
	}
	return err
}

// IntakeSnoozeDispatcher ends the snoozes of requests when their time comes.
type IntakeSnoozeDispatcher struct {
	Reviews  IntakeReviewUsecase
	Interval time.Duration
	Logger   *slog.Logger
}

// Run looks for snoozes that are over every Interval until ctx is done, then returns nil.
func (d *IntakeSnoozeDispatcher) Run(ctx context.Context) error {
	repeat(ctx, d.Interval, d.Logger, "intake snoozes failed", func(ctx context.Context) error {
		return handAll(ctx, dueBatch, d.Reviews.Repo.DueIntakeSnoozes, func(ctx context.Context, id string) error {
			err := d.Reviews.endSnooze(ctx, id)
			if err != nil && ctx.Err() == nil {
				// It waits for the next round and holds up no other.
				d.Logger.Warn("intake snooze not ended", "request_id", id, "error", err)
				return nil
			}
			return err
		})
	})
	return nil
}
