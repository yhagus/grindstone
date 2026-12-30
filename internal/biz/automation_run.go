package biz

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
)

const (
	// maxRuleChain is how many rules can follow one another, each started by what the one before
	// did.
	maxRuleChain = 10
	// maxOriginRuns is how many runs one change by a person can cause altogether. Without it a
	// chain could spread at each step.
	maxOriginRuns = 100
)

// AutomationRun is one execution of a rule about one event. There is one at most for the two, and
// it says what the rule was then, so it stays when the rule changes or goes.
type AutomationRun struct {
	ID, WorkspaceID, ItemID string
	RuleID, RuleName        string
	// Place is that of the rule, of which only Kind and ID are stored. It is empty for a run from
	// before places were recorded whose rule is gone.
	Place RulePlace
	// RuleRevision is the UpdatedAt of the rule at the event.
	RuleRevision time.Time
	IdentityID   string
	Definition   RuleDefinition
	// ActivityID identifies a work item activity or a generated incoming receipt.
	// For a webhook, IncomingID identifies the binding and IncomingEventID the sender’s event.
	ActivityID                  string
	IncomingID, IncomingEventID string
	HappenedAt                  time.Time
	// InitiatorID is the user who caused the event, or the first one of the chain. It is empty
	// for webhook deliveries and once the account is deleted.
	InitiatorID string
	// OriginID is the first event of the chain, and Chain has the rules that ran since then.
	OriginID string
	Chain    []string
	State    RunState
	// Reason is for a run that was skipped or gave up.
	Reason RunReason
	// ItemRevision is the UpdatedAt of the work item right after the last change of the run
	// itself, and nil before there is one.
	ItemRevision *time.Time
	// FinishedAt is nil while the run is pending.
	FinishedAt *time.Time
	// Results are those of the first actions, in their order. The others had no effect.
	Results []ActionResult
}

// RunState is how far a run is.
type RunState string

const (
	// RunPending has an outbox event that carries it out.
	RunPending RunState = "pending"
	RunDone    RunState = "done"
	// RunFailed has a failed action, or gave up on an error.
	RunFailed RunState = "failed"
	// RunSkipped ended before the first action or between two of them, for its Reason.
	RunSkipped RunState = "skipped"
)

// RunReason is a code for why a run did not do everything. It tells nothing about the work item.
type RunReason string

const (
	// RuleGone is about a deleted rule.
	RuleGone        RunReason = "rule_deleted"
	RuleSwitchedOff RunReason = "rule_disabled"
	// RuleRedefined has another trigger, filter, action or time zone than at the event.
	RuleRedefined RunReason = "rule_changed"
	// RuleProblems names something that is gone.
	RuleProblems RunReason = "rule_broken"
	// RuleLacksGrant has no longer a grant that its definition needs.
	RuleLacksGrant RunReason = "missing_grant"
	BranchExcluded RunReason = "excluded"
	// OutOfReach is a work item that left the place of the rule.
	OutOfReach RunReason = "out_of_place"
	// ItemSetAside is in the Trash or archived, or its project is archived.
	ItemSetAside RunReason = "work_item_unavailable"
	FilterUnmet  RunReason = "conditions_not_met"
	// LoopStopped is a rule that ran in the chain before.
	LoopStopped RunReason = "loop"
	// ChainStopped is a chain that got too long or spread too far.
	ChainStopped RunReason = "chain_limit"
	// AttemptsExhausted is an error that every attempt met.
	AttemptsExhausted RunReason = "attempts_exhausted"
)

// ActionResult is what became of one action.
type ActionResult struct {
	// State is RunDone or RunFailed.
	State RunState
	// Failure is the code of a refusal.
	Failure    string
	FinishedAt time.Time
	// Attempt is the number of the attempt that took the action.
	Attempt int
}

// actor returns who carries out the actions of the run.
func (r AutomationRun) actor() Actor {
	return Actor{UserID: r.IdentityID, Identity: AutomationIdentity, RunID: r.ID}
}

// AutomationSource says which rule did something and who caused that.
type AutomationSource struct {
	// RunID is empty for what no rule did.
	RunID                        string
	RuleID, RuleName, IdentityID string
	// ScopeID is the scope that decides who may open the place of the rule, as the run stored that. It
	// is empty once the place is gone or in the Trash.
	ScopeID string
	// Hidden is set by hideRules, for an actor who may not know which rule it was.
	Hidden bool
	// Initiator is empty once the account is deleted.
	Initiator NamedReference
}

// hideRules takes the rule out of each of sources whose place the actor does not reach. Whatever shows
// a source to somebody has to come here.
func hideRules(ctx context.Context, r navigationReader, actor Actor, workspaceID string, sources ...*AutomationSource) error {
	sources = slices.DeleteFunc(sources, func(s *AutomationSource) bool { return s.RunID == "" })
	if len(sources) == 0 {
		return nil
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return err
	}
	for _, s := range sources {
		if s.ScopeID != workspaceID && !state.Decide(actor.UserID, s.ScopeID).Reaches() {
			*s = AutomationSource{RunID: s.RunID, Hidden: true, Initiator: s.Initiator}
		}
	}
	return nil
}

// AutomationRunEvent carries out a recorded run.
const AutomationRunEvent = "automation.run"

// RunEvent is the payload of an AutomationRunEvent.
type RunEvent struct {
	WorkspaceID string `json:"workspaceId"`
	RunID       string `json:"runId"`
}

// runPlanner is what a change of work items needs to start the rules about it.
type runPlanner interface {
	automationReader
	runReader
	// WorkspaceAccess is as workspaceAccessReader describes it.
	WorkspaceAccess(ctx context.Context, workspaceID string) (AccessState, error)
	// WorkItems returns those with ids that are not in the Trash.
	WorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
	// CountRuns returns how many runs of the chains that began with the event were not stopped.
	CountRuns(ctx context.Context, originID string) (int, error)
	InsertRuns(ctx context.Context, runs []AutomationRun) error
}

type runReader interface {
	// AutomationRun returns the run with id, or NotFound.
	AutomationRun(ctx context.Context, workspaceID, id string) (AutomationRun, error)
}

// ruleEvents returns what the entry is for a rule. Only a transition enters a status: one that is
// replaced with a change of the workflow or of the list is no step of the work.
func (a WorkItemActivity) ruleEvents() []RuleEvent {
	switch a.Kind {
	case ItemCreated, ItemCreatedBySchedule:
		return []RuleEvent{{Kind: OnItemCreated}}
	case StatusReplaced:
		return nil
	}
	var events []RuleEvent
	for _, c := range a.Changes {
		if c.Field != StatusItemField {
			events = append(events, RuleEvent{Kind: OnFieldChanged, Field: c.Field})
			continue
		}
		before, _ := c.Before.(NamedReference)
		after, _ := c.After.(NamedReference)
		if a.Kind == ItemTransitioned {
			events = append(events, RuleEvent{Kind: OnStatusEntered, FromStatusID: before.ID, ToStatusID: after.ID})
		}
	}
	return events
}

// startRules records a run for every rule that waits for one of activities where its work item is
// now, with an outbox event that carries it out. Call it in the transaction of the change and after
// it, so that both or neither happen. The run of a rule that is disabled, leaves out the place or
// ran in the chain before is recorded as skipped at once, without an event.
func startRules(ctx context.Context, w activityRecorder, outbox *Outbox, workspaceID string, actor Actor, activities []WorkItemActivity) error {
	events := map[string][]RuleEvent{}
	var itemIDs []string
	var kinds []TriggerKind
	for _, a := range activities {
		found := a.ruleEvents()
		if len(found) == 0 {
			continue
		}
		events[a.ID], itemIDs = found, append(itemIDs, a.ItemID)
		for _, e := range found {
			if !slices.Contains(kinds, e.Kind) {
				kinds = append(kinds, e.Kind)
			}
		}
	}
	if len(events) == 0 {
		return nil
	}
	rules, err := w.AutomationRules(ctx, workspaceID, RuleQuery{Triggers: kinds})
	if err != nil {
		return err
	}
	waitsFor := func(r AutomationRule, a WorkItemActivity) bool {
		return slices.ContainsFunc(events[a.ID], r.Definition.Trigger.startedBy)
	}
	rules = slices.DeleteFunc(rules, func(r AutomationRule) bool {
		return !slices.ContainsFunc(activities, func(a WorkItemActivity) bool { return waitsFor(r, a) })
	})
	if len(rules) == 0 {
		return nil
	}
	state, err := w.WorkspaceAccess(ctx, workspaceID)
	if err != nil {
		return err
	}
	items, err := w.WorkItems(ctx, workspaceID, itemIDs)
	if err != nil {
		return err
	}
	places := make(map[string]RulePlace, len(items))
	for _, i := range items {
		places[i.ID] = i.rulePlace()
	}
	began, err := beginningOf(ctx, w, workspaceID, actor)
	if err != nil {
		return err
	}
	var runs []AutomationRun
	for _, a := range activities {
		place, found := places[a.ItemID]
		if !found {
			continue
		}
		reaching, path := state.inherited(place), state.path(place)
		for _, r := range rules {
			if !waitsFor(r, a) || !slices.Contains(reaching, r.Place.ID) {
				continue
			}
			var obstacle RunReason
			switch {
			case !r.Enabled:
				obstacle = RuleSwitchedOff
			case r.excludes(path):
				obstacle = BranchExcluded
			}
			run, err := began.run(r, a, obstacle)
			if err != nil {
				return err
			}
			runs = append(runs, run)
		}
	}
	return recordRuns(ctx, w, outbox, workspaceID, runs)
}

// rulePlace returns the list of i as a place for rules.
func (i WorkItem) rulePlace() RulePlace {
	return RulePlace{Kind: ListPlace, ID: i.ListID, ScopeID: i.ScopeID}
}

// chainStart is what the runs about one change inherit from what caused it.
type chainStart struct {
	initiatorID string
	// originID is empty when a person made the change.
	originID string
	chain    []string
	// count is how many runs the origin caused so far.
	count int
}

func beginningOf(ctx context.Context, w runPlanner, workspaceID string, actor Actor) (chainStart, error) {
	if actor.RunID == "" {
		return chainStart{initiatorID: actor.person()}, nil
	}
	cause, err := w.AutomationRun(ctx, workspaceID, actor.RunID)
	if err != nil {
		return chainStart{}, err
	}
	count, err := w.CountRuns(ctx, cause.OriginID)
	return chainStart{cause.InitiatorID, cause.OriginID, append(slices.Clone(cause.Chain), cause.RuleID), count}, err
}

// run returns the run of the rule about a. With an obstacle it ends before it begins.
func (s *chainStart) run(r AutomationRule, a WorkItemActivity, obstacle RunReason) (AutomationRun, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return AutomationRun{}, err
	}
	run := AutomationRun{ID: id.String(), WorkspaceID: a.WorkspaceID, ItemID: a.ItemID, RuleID: r.ID, RuleName: r.Name, Place: r.Place, RuleRevision: r.UpdatedAt, IdentityID: r.IdentityID,
		Definition: r.Definition, ActivityID: a.ID, HappenedAt: a.At, InitiatorID: s.initiatorID, OriginID: s.originID, Chain: s.chain, State: RunPending}
	if run.OriginID == "" {
		run.OriginID = a.ID
	}
	switch {
	case obstacle != "":
		run.State, run.Reason = RunSkipped, obstacle
	case s.originID == "":
	case slices.Contains(s.chain, r.ID):
		run.State, run.Reason = RunSkipped, LoopStopped
	case len(s.chain) >= maxRuleChain || s.count >= maxOriginRuns:
		run.State, run.Reason = RunSkipped, ChainStopped
	default:
		s.count++
	}
	return run, nil
}

type runRecorder interface {
	OutboxWriter
	InsertRuns(ctx context.Context, runs []AutomationRun) error
}

// recordRuns stores runs and an outbox event for each that is pending.
func recordRuns(ctx context.Context, w runRecorder, outbox *Outbox, workspaceID string, runs []AutomationRun) error {
	if len(runs) == 0 {
		return nil
	}
	if err := w.InsertRuns(ctx, runs); err != nil {
		return err
	}
	var messages []OutboxMessage
	for _, r := range runs {
		if r.State != RunPending {
			continue
		}
		payload, err := json.Marshal(RunEvent{WorkspaceID: workspaceID, RunID: r.ID})
		if err != nil {
			return err
		}
		messages = append(messages, OutboxMessage{Kind: AutomationRunEvent, Payload: payload})
	}
	return outbox.RecordAll(ctx, w, messages)
}
