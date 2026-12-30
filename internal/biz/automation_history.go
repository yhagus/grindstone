package biz

import (
	"context"
	"errors"
	"slices"
	"time"
)

// RunQuery chooses runs of automation rules by exactly one of RuleID, ItemID, RunID and RunIDs.
type RunQuery struct {
	RuleID, ItemID, RunID string
	RunIDs                []string
	// After is the ID of the run before the page, or empty.
	After string
	Limit int
}

// RecordedRun is a stored run, without its Results.
type RecordedRun struct {
	AutomationRun
	// Initiator is empty once the account is deleted.
	Initiator NamedReference
	// RuleDeleted is set when the rule is gone.
	RuleDeleted bool
}

// RunAttempt is one time that a worker took up a run.
type RunAttempt struct {
	Number    int
	StartedAt time.Time
	// FinishedAt is nil while the attempt goes on, and stays so when its worker was killed.
	FinishedAt *time.Time
	// Code is empty for an attempt that finished the run.
	Code string
}

// runHistoryReader reads what became of the runs of rules.
type runHistoryReader interface {
	// AutomationRuns returns the runs that q chooses, the newest first, about work items that the
	// actor may view. It leaves out a run that another value of a field started which they may not
	// view there, as the history of the work item does. It returns UnknownCursor when After is no
	// run of the rule or work item.
	AutomationRuns(ctx context.Context, actor Actor, workspaceID string, q RunQuery) ([]RecordedRun, error)
	// RunProgress returns the results and the attempts of the run, both in their order.
	RunProgress(ctx context.Context, runID string) ([]ActionResult, []RunAttempt, error)
	// RunCauses returns the runs that led to the run, the first one first.
	RunCauses(ctx context.Context, runID string) ([]AutomationRun, error)
	// RunPlace returns the Kind and the ID of the place of the rule in its runs, which outlive
	// it, or NotFound without any.
	RunPlace(ctx context.Context, workspaceID, ruleID string) (RulePlace, error)
	// WorkItems returns those with ids that are not in the Trash.
	WorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
}

// RunWithheld is the state of a ReachedRun whose outcome would tell the reader something about the
// work item that is hidden from them.
const RunWithheld RunState = "withheld"

// ReachedRun is a run as one reader finds it. While its outcome is withheld, State is RunWithheld
// and Reason and FinishedAt are empty.
type ReachedRun struct {
	RecordedRun
	// Rule is as it was at the event, with what its Withheld and Hidden say. It has neither
	// grants nor exclusions.
	Rule ReachedRule
	Item ItemReference

	decision Decision
	// hidesFilter is set when the reader may not know what the filter answered.
	hidesFilter bool
	// stored is the State before it was withheld, and exhausted whether no attempt was left.
	stored    RunState
	exhausted bool
}

// AttemptOutcome says how an attempt ended.
type AttemptOutcome string

const (
	AttemptRunning     AttemptOutcome = "running"
	AttemptFinished    AttemptOutcome = "finished"
	AttemptError       AttemptOutcome = "error"
	AttemptInterrupted AttemptOutcome = "interrupted"
	// AttemptLost is one whose worker was killed.
	AttemptLost AttemptOutcome = "lost"
)

// ReachedAttempt is an attempt with how it ended.
type ReachedAttempt struct {
	RunAttempt
	Outcome AttemptOutcome
	// StoppedAt is the position of the action that an attempt did not get past, and nil when it
	// finished the run or goes on.
	StoppedAt *int
}

// ReachedAction is what became of one action.
type ReachedAction struct {
	// ActionResult has the State RunPending or RunSkipped, and nothing else, for an action without
	// an effect.
	ActionResult
	// Hidden is set when the result would tell something about the work item that the reader may
	// not view. Nothing else is there then.
	Hidden bool
}

// RunCause is a run that led to another one. While it is Hidden it has nothing else.
type RunCause struct {
	RunID, RuleID, RuleName string
	Hidden                  bool
}

// RunDetails is one run in full.
type RunDetails struct {
	ReachedRun
	// Actions are in the order of the definition.
	Actions []ReachedAction
	// Attempts are missing while the outcome is withheld.
	Attempts []ReachedAttempt
	// Chain are the runs that led to this one, the first one first.
	Chain []RunCause
}

// RuleRuns returns a page of the runs of the rule with id, the newest first, and whether there are
// more. It needs what Rule does, also once the rule is deleted, and leaves out the runs that
// runHistoryReader.AutomationRuns does.
func (uc AutomationUsecase) RuleRuns(ctx context.Context, actor Actor, workspaceID, id, after string, limit int) (page []ReachedRun, more bool, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		place, err := placeOfRule(ctx, r, workspace.ID, id)
		if err != nil {
			return err
		}
		if err := requireAtPlace(state, actor.UserID, place, ViewAutomations, ManageAutomations); err != nil {
			return err
		}
		page, more, err = pageOfRuns(ctx, r, state, actor, workspace, RunQuery{RuleID: id, After: after, Limit: limit})
		return err
	})
	if err != nil {
		return nil, false, err
	}
	return page, more, nil
}

// ItemRuns is RuleRuns for the runs of all rules about the work item with id. It needs a view of
// that and of the automation rules at its place. A rule from a place where the reader may see none is Hidden.
func (uc AutomationUsecase) ItemRuns(ctx context.Context, actor Actor, workspaceID, id, after string, limit int) (page []ReachedRun, more bool, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		item, err := r.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		switch decision := state.DecideOn(actor.UserID, item.resource()); {
		case !decision.Allows(ViewWorkItem):
			return NotFound
		case !decision.viewsAutomations():
			return Forbidden
		}
		page, more, err = pageOfRuns(ctx, r, state, actor, workspace, RunQuery{ItemID: item.ID, After: after, Limit: limit})
		return err
	})
	if err != nil {
		return nil, false, err
	}
	return page, more, nil
}

// Run returns the run with id. It returns NotFound for one that RuleRuns would leave out, and
// Forbidden to who may see the automation rules neither at the place of the rule nor at that of the
// work item.
func (uc AutomationUsecase) Run(ctx context.Context, actor Actor, workspaceID, id string) (found RunDetails, err error) {
	err = uc.read(ctx, actor, workspaceID, func(r AutomationSnapshot, workspace Workspace, state AccessState) error {
		runs, h, err := reachedRuns(ctx, r, state, actor, workspace, RunQuery{RunID: id, Limit: 1})
		if err != nil {
			return err
		}
		if len(runs) == 0 {
			return NotFound
		}
		found.ReachedRun = runs[0]
		if found.Rule.Hidden {
			if !found.decision.viewsAutomations() {
				return Forbidden
			}
			return nil
		}
		results, attempts, err := r.RunProgress(ctx, found.ID)
		if err != nil {
			return err
		}
		found.Actions = found.actions(results)
		if found.State != RunWithheld {
			found.Attempts = found.attempts(results, attempts)
		}
		causes, err := r.RunCauses(ctx, found.ID)
		if err != nil {
			return err
		}
		found.Chain, err = h.chain(ctx, found.ReachedRun, causes)
		return err
	})
	if err != nil {
		return RunDetails{}, err
	}
	return found, nil
}

// placeOfRule returns the place of the rule with id, or of a deleted one with runs. It returns
// NotFound without either, and once the place itself is gone.
func placeOfRule(ctx context.Context, r AutomationSnapshot, workspaceID, id string) (RulePlace, error) {
	rule, err := findRule(ctx, r, workspaceID, id)
	if !errors.Is(err, NotFound) {
		return rule.Place, err
	}
	place, err := r.RunPlace(ctx, workspaceID, id)
	if err != nil {
		return RulePlace{}, err
	}
	place, err = locatePlace(ctx, r, workspaceID, place)
	if err == nil && place.Kind == "" {
		err = NotFound
	}
	return place, err
}

// locatePlace fills in what a run does not store of its place. It returns the empty RulePlace, where
// nobody may see any rule, for a place that is gone or in the Trash.
func locatePlace(ctx context.Context, r ruleReader, workspaceID string, stored RulePlace) (RulePlace, error) {
	if stored.Kind == "" {
		return RulePlace{}, nil
	}
	place, _, err := readRulePlace(ctx, r, workspaceID, stored.named())
	if errors.Is(err, NotFound) {
		return RulePlace{}, nil
	}
	return place, err
}

func pageOfRuns(ctx context.Context, r AutomationSnapshot, state AccessState, actor Actor, workspace Workspace, q RunQuery) (page []ReachedRun, more bool, err error) {
	limit := q.Limit
	q.Limit++
	page, _, err = reachedRuns(ctx, r, state, actor, workspace, q)
	if len(page) > limit {
		return page[:limit], true, err
	}
	return page, false, err
}

// runViewer shows runs to one reader.
type runViewer struct {
	ruleViewer
	reader ruleReader
	// places are those of locatePlace, by their IDs.
	places map[string]RulePlace
}

// reachedRuns returns the runs that q chooses as the actor finds them, with what showed them.
func reachedRuns(ctx context.Context, r AutomationSnapshot, state AccessState, actor Actor, workspace Workspace, q RunQuery) ([]ReachedRun, *runViewer, error) {
	runs, err := r.AutomationRuns(ctx, actor, workspace.ID, q)
	if err != nil {
		return nil, nil, err
	}
	h := &runViewer{reader: r, places: map[string]RulePlace{}}
	rules, itemIDs := make([]AutomationRule, len(runs)), make([]string, len(runs))
	for i, run := range runs {
		itemIDs[i] = run.ItemID
		rules[i] = AutomationRule{ID: run.RuleID, WorkspaceID: run.WorkspaceID, IdentityID: run.IdentityID, Name: run.RuleName, Definition: run.Definition, UpdatedAt: run.RuleRevision}
		if rules[i].Place, err = h.locate(ctx, workspace.ID, run.Place); err != nil {
			return nil, nil, err
		}
	}
	if h.ruleViewer, err = newRuleViewer(ctx, r, state, actor.UserID, workspace, rules...); err != nil {
		return nil, nil, err
	}
	stored, err := r.WorkItems(ctx, workspace.ID, itemIDs)
	if err != nil {
		return nil, nil, err
	}
	items := make(map[string]WorkItem, len(stored))
	for _, i := range stored {
		items[i.ID] = i
	}
	found := make([]ReachedRun, len(runs))
	for i, run := range runs {
		found[i] = h.show(run, rules[i], items[run.ItemID])
	}
	return found, h, nil
}

func (h *runViewer) locate(ctx context.Context, workspaceID string, stored RulePlace) (RulePlace, error) {
	place, known := h.places[stored.ID]
	if known {
		return place, nil
	}
	place, err := locatePlace(ctx, h.reader, workspaceID, stored)
	h.places[stored.ID] = place
	return place, err
}

// show returns run, which is about rule and item, as the reader finds it. What a run did tells what
// the filter found in the work item and what the actions left there, so the outcome is withheld
// as soon as one of these fields is hidden.
func (h *runViewer) show(run RecordedRun, rule AutomationRule, item WorkItem) ReachedRun {
	found := ReachedRun{RecordedRun: run, Rule: h.reached(rule, nil), Item: ItemReference{ID: item.ID, Key: item.Key, Title: item.Title}, decision: h.state.DecideOn(h.userID, item.resource()),
		stored: run.State, exhausted: run.Reason == AttemptsExhausted}
	found.hidesFilter = found.Rule.Hidden || slices.Contains(found.Rule.Withheld, RuleFilterPart) || !found.decision.viewsFilter(run.Definition.Filter, h.whole.fields)
	if found.hidesFilter || slices.ContainsFunc(run.Definition.Actions, found.hides) {
		found.State, found.Reason, found.FinishedAt = RunWithheld, "", nil
	}
	return found
}

// hides reports whether the reader may not view a field on the work item that the action changes or
// that can refuse it.
func (r ReachedRun) hides(a RuleAction) bool {
	return slices.ContainsFunc(a.needs(), func(g Grant) bool { return g.Target != "" && !r.decision.viewsItemField(g.Target) })
}

// actions returns what became of each action, given the results of the first ones.
func (r ReachedRun) actions(results []ActionResult) []ReachedAction {
	actions := make([]ReachedAction, len(r.Definition.Actions))
	for i, a := range r.Definition.Actions {
		switch {
		case r.hidesFilter || r.hides(a):
			actions[i].Hidden = true
		case i < len(results):
			actions[i].ActionResult = results[i]
		// The rest needs the outcome as it is stored.
		case r.stored == RunPending:
			actions[i].State = RunPending
		case i == len(results) && r.exhausted:
			actions[i].State, actions[i].Failure = RunFailed, string(AttemptsExhausted)
		default:
			actions[i].State = RunSkipped
		}
	}
	return actions
}

// attempts returns the attempts with how each ended.
func (r ReachedRun) attempts(results []ActionResult, attempts []RunAttempt) []ReachedAttempt {
	found := make([]ReachedAttempt, len(attempts))
	for i, a := range attempts {
		found[i] = ReachedAttempt{RunAttempt: a, Outcome: AttemptFinished}
		switch last := i == len(attempts)-1; {
		case a.Code == attemptInterrupted:
			found[i].Outcome = AttemptInterrupted
		case a.Code != "":
			found[i].Outcome = AttemptError
		case a.FinishedAt != nil:
			continue
		case !last || r.Reason == AttemptsExhausted:
			found[i].Outcome = AttemptLost
		case r.State == RunPending:
			found[i].Outcome = AttemptRunning
			continue
		default:
			continue // It finished the run and is about to say so.
		}
		done := 0
		for done < len(results) && results[done].Attempt <= a.Number {
			done++
		}
		if done < len(r.Definition.Actions) {
			found[i].StoppedAt = &done
		}
	}
	return found
}

// chain returns the causes of the run as the reader finds them. Each is about the same work item.
func (h *runViewer) chain(ctx context.Context, run ReachedRun, causes []AutomationRun) ([]RunCause, error) {
	chain := make([]RunCause, len(causes))
	for i, c := range causes {
		place, err := h.locate(ctx, c.WorkspaceID, c.Place)
		if err != nil {
			return nil, err
		}
		field := c.Definition.Trigger.Field
		if c.ItemID != run.ItemID || !h.opens(AutomationRule{Place: place}) || field != "" && !run.decision.viewsItemField(field) {
			chain[i].Hidden = true
			continue
		}
		chain[i] = RunCause{RunID: c.ID, RuleID: c.RuleID, RuleName: c.RuleName}
	}
	return chain, nil
}
