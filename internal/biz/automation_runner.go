package biz

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"
)

// RunWriter carries out runs inside one transaction.
type RunWriter interface {
	WorkItemWriter
	ruleItemReader
	// Notifications returns a repository that takes part in the transaction.
	Notifications() NotificationRepo
	// SaveActionResult adds result to those of the run, and stores its ItemRevision.
	SaveActionResult(ctx context.Context, r AutomationRun, result ActionResult) error
	// FinishRun stores the State and the Reason of the run.
	FinishRun(ctx context.Context, r AutomationRun) error
}

// RunRepo stores the runs of automation rules.
type RunRepo interface {
	WithRunTransaction(context.Context, func(RunWriter) error) error
	// BeginAttempt records that a worker takes up the run and returns the number of the attempt.
	// It returns NotFound for a run that went with its work item.
	BeginAttempt(ctx context.Context, runID string) (number int, err error)
	// EndAttempt records how the attempt ended, with an empty code when it finished the run.
	EndAttempt(ctx context.Context, runID string, number int, code string) error
}

// AutomationRunner carries out recorded runs. Each action happens in a transaction of its own that
// also stores its result. So however often a run is taken up and wherever a worker stops, every
// action has one effect.
type AutomationRunner struct {
	Repo RunRepo
	// Items changes work items as for any actor. It needs no Auditor: the run says what a rule did
	// and what was refused.
	Items WorkItemUsecase
}

// Handlers returns the consumer of the outbox events that carry out runs.
func (u AutomationRunner) Handlers() map[string]OutboxHandler {
	return map[string]OutboxHandler{AutomationRunEvent: u.handle}
}

// GiveUps returns what ends the runs that no attempt could finish.
func (u AutomationRunner) GiveUps() map[string]OutboxHandler {
	return map[string]OutboxHandler{AutomationRunEvent: handlerOf(func(ctx context.Context, _ string, about RunEvent) error { return u.giveUp(ctx, about) })}
}

// attemptInterrupted is the code of an attempt that the end of its worker cut short.
const attemptInterrupted = "interrupted"

// recordTimeout bounds what is stored about an attempt after its context ended.
const recordTimeout = 5 * time.Second

func (u AutomationRunner) handle(ctx context.Context, e OutboxEvent) error {
	return handlerOf(func(ctx context.Context, _ string, about RunEvent) error {
		number, err := u.Repo.BeginAttempt(ctx, about.RunID)
		if err != nil {
			return err
		}
		failed := u.run(ctx, about, number)
		record, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
		defer cancel()
		code := ""
		switch {
		case failed == nil:
		case errors.Is(ctx.Err(), context.Canceled):
			code = attemptInterrupted
		default:
			code = "error"
		}
		return errors.Join(failed, u.Repo.EndAttempt(record, about.RunID, number, code))
	})(ctx, e)
}

// run takes the actions that are left, one after the other, in the attempt with that number.
func (u AutomationRunner) run(ctx context.Context, about RunEvent, attempt int) error {
	for {
		finished := false
		err := u.Repo.WithRunTransaction(ctx, func(w RunWriter) (err error) {
			finished, err = u.step(ctx, w, about, attempt)
			return err
		})
		if err != nil || finished {
			return err
		}
	}
}

// giveUp ends a run that no attempt could finish.
func (u AutomationRunner) giveUp(ctx context.Context, about RunEvent) error {
	return u.Repo.WithRunTransaction(ctx, func(w RunWriter) error {
		run, err := w.AutomationRun(ctx, about.WorkspaceID, about.RunID)
		if err != nil || run.State != RunPending {
			return err
		}
		run.State, run.Reason = RunFailed, AttemptsExhausted
		return w.FinishRun(ctx, run)
	})
}

// step takes the next action of the run, or skips what is left when the rule no longer applies. It
// reports whether the run is finished.
func (u AutomationRunner) step(ctx context.Context, w RunWriter, about RunEvent, attempt int) (finished bool, err error) {
	run, err := w.AutomationRun(ctx, about.WorkspaceID, about.RunID)
	if err != nil || run.State != RunPending {
		return true, err
	}
	people, err := w.PeopleAround(ctx, run.WorkspaceID, run.ItemID)
	if err != nil {
		return false, err
	}
	people = append(people, named(run.InitiatorID)...)
	for _, a := range run.Definition.Actions {
		people = append(people, a.UserIDs...)
	}
	_, err = LockForChange(ctx, w, run.actor(), run.WorkspaceID, people...)
	gone := errors.Is(err, Forbidden)
	if err != nil && !gone {
		return false, err
	}
	// Whoever held the workspace can have changed anything.
	if run, err = w.AutomationRun(ctx, about.WorkspaceID, about.RunID); err != nil || run.State != RunPending {
		return true, err
	}
	reason := RuleGone
	if !gone {
		if reason, err = run.obstacle(ctx, w); err != nil {
			return false, err
		}
	}
	if reason != "" {
		run.State, run.Reason = RunSkipped, reason
		return true, w.FinishRun(ctx, run)
	}
	result := ActionResult{State: RunDone}
	if err := u.act(ctx, w, &run, run.Definition.Actions[len(run.Results)]); err != nil {
		if !refusesAction(err) {
			return false, err
		}
		result = ActionResult{State: RunFailed, Failure: refusalCode(err)}
	}
	result.FinishedAt, result.Attempt = time.Now().UTC(), attempt
	if err := w.SaveActionResult(ctx, run, result); err != nil {
		return false, err
	}
	run.Results = append(run.Results, result)
	if len(run.Results) < len(run.Definition.Actions) {
		return false, nil
	}
	run.State = RunDone
	if slices.ContainsFunc(run.Results, func(r ActionResult) bool { return r.State == RunFailed }) {
		run.State = RunFailed
	}
	return true, w.FinishRun(ctx, run)
}

// obstacle returns why the rule may not do any more about the work item, or nothing. It judges
// everything as it is now.
func (r AutomationRun) obstacle(ctx context.Context, w ruleReader) (RunReason, error) {
	rule, err := findRule(ctx, w, r.WorkspaceID, r.RuleID)
	if errors.Is(err, NotFound) {
		return RuleGone, nil
	}
	if err != nil {
		return "", err
	}
	item, err := w.WorkItem(ctx, r.WorkspaceID, r.ItemID)
	if err == nil {
		err = requireChangeable(ctx, w, item)
	}
	if errors.Is(err, NotFound) || errors.Is(err, ProjectArchived) || errors.Is(err, WorkItemArchived) {
		return ItemSetAside, nil
	}
	if err != nil {
		return "", err
	}
	state, err := w.ActorWorkspaceAccess(ctx, r.actor(), r.WorkspaceID)
	if err != nil {
		return "", err
	}
	redefined, err := differ(r.Definition, rule.Definition)
	if err != nil {
		return "", err
	}
	switch place := item.rulePlace(); {
	case !rule.Enabled:
		return RuleSwitchedOff, nil
	case !slices.Contains(state.inherited(place), rule.Place.ID):
		return OutOfReach, nil
	case rule.excludes(state.path(place)):
		return BranchExcluded, nil
	case redefined || r.IncomingID != "" && r.IncomingID != rule.IncomingID:
		return RuleRedefined, nil
	}
	whole, _, err := readRuleCheckers(ctx, w, state, r.IdentityID, rule.Definition.references())
	if err != nil {
		return "", err
	}
	if problems := whole.problems(rule); slices.ContainsFunc(problems, func(p QueryProblem) bool { return p.Failure == MissingGrant }) {
		return RuleLacksGrant, nil
	} else if len(problems) > 0 {
		return RuleProblems, nil
	}
	if r.ItemRevision != nil && r.ItemRevision.Equal(item.UpdatedAt) {
		// Only the run changed the work item since the filter chose it. An action that ends the
		// condition of the rule, such as an assignment of what is not assigned, does not stop the
		// next ones.
		rule.Definition.Filter = nil
	}
	chosen, err := rule.chooses(ctx, w, whole.fields, time.Now(), r.ItemID, r.actor())
	if err != nil || chosen {
		return "", err
	}
	return FilterUnmet, nil
}

// actionKey tells the notifications of the next action from those of any other event.
func (r AutomationRun) actionKey() string {
	return "automation:" + r.ID + ":" + strconv.Itoa(len(r.Results))
}

// refusesAction reports whether err is about the action and the state of the work item, so that
// another attempt would meet it as well.
func refusesAction(err error) bool {
	_, invalid := errors.AsType[RefusedValues](err)
	_, failed := errors.AsType[Failure](err)
	return failed || invalid
}

// refusalCode returns a code for err, which refusesAction reports, without the names of fields.
func refusalCode(err error) string {
	if failure, failed := errors.AsType[Failure](err); failed {
		return string(failure)
	}
	return "VALIDATION_FAILED"
}

// act takes the action under the rights of the rule and makes the ItemRevision of r that of the
// work item afterwards. A refusal comes before any change.
func (u AutomationRunner) act(ctx context.Context, w RunWriter, r *AutomationRun, a RuleAction) error {
	switch a.Kind {
	case AssignAction:
		return u.edit(ctx, w, r, WorkItemPatch{Assignees: ReferenceChange{Add: a.UserIDs}})
	case DueDateAction:
		zone, err := time.LoadLocation(r.Definition.TimeZone)
		if err != nil {
			return err
		}
		day := r.HappenedAt.In(zone).AddDate(0, 0, *a.Days).Format(time.DateOnly)
		return u.edit(ctx, w, r, WorkItemPatch{WorkItemValues: WorkItemValues{DueDate: &day}})
	case CommentAction:
		comments := CommentUsecase{Items: u.Items}
		d, err := comments.open(ctx, w, r.actor(), r.WorkspaceID, Subject{ItemID: r.ItemID})
		if err != nil {
			return err
		}
		_, err = comments.write(ctx, w, d, NewComment{Body: a.Text})
		return err
	case NotifyAction:
		source := NotificationSource{WorkspaceID: r.WorkspaceID, Subject: Subject{ItemID: r.ItemID}, RunID: r.ID}
		return Notifier{Repo: w.Notifications()}.Notify(ctx, source, r.actionKey(), claimsOf(AutomationNotification, a.UserIDs))
	default:
		return MalformedAction
	}
}

func (u AutomationRunner) edit(ctx context.Context, w RunWriter, r *AutomationRun, patch WorkItemPatch) error {
	item, err := w.WorkItem(ctx, r.WorkspaceID, r.ItemID)
	if err != nil {
		return err
	}
	patch.From = item.UpdatedAt
	if err := u.Items.edit(ctx, w, r.actor(), r.WorkspaceID, r.ItemID, patch, map[string]any{}); err != nil {
		return err
	}
	if item, err = w.WorkItem(ctx, r.WorkspaceID, r.ItemID); err != nil {
		return err
	}
	r.ItemRevision = &item.UpdatedAt
	return nil
}
