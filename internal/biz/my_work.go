package biz

import (
	"context"
	"time"
)

// MyWorkGroup is one part of the personal work of somebody in a workspace. The first four
// divide the open work items that are assigned to them by the due date, seen from their time
// zone, and CompletedWork has the assigned ones that are finished. The others hold open work
// items, whoever is assigned.
type MyWorkGroup string

const (
	DueToday       MyWorkGroup = "today"
	Overdue        MyWorkGroup = "overdue"
	Upcoming       MyWorkGroup = "upcoming"
	WithoutDueDate MyWorkGroup = "no_due_date"
	CreatedByMe    MyWorkGroup = "created"
	FollowedByMe   MyWorkGroup = "subscribed"
	// DelegatedByMe has those to which the viewer assigned somebody else who is still assigned.
	DelegatedByMe MyWorkGroup = "delegated"
	CompletedWork MyWorkGroup = "completed"
)

var myWorkGroups = []MyWorkGroup{DueToday, Overdue, Upcoming, WithoutDueDate, CreatedByMe, FollowedByMe, DelegatedByMe, CompletedWork}

// The keys of fields on which only a MyWorkGroup depends. No query can name them, because they
// are not among the standardQueryFields. Each says about the viewer whether it holds.
const (
	FollowedField = "my_work.followed"
	// DelegatedField is as visible as the assignees.
	DelegatedField = "my_work.delegated"
)

// myWork returns the condition of g for the viewer. It works on the values that they may view,
// so a work item whose due date is hidden is one without a due date, and one whose assignees
// are hidden is not known to be assigned to anybody. That also holds for a viewer who may view
// such a field nowhere, and whom resolve refuses then.
func (v queryViewer) myWork(g MyWorkGroup) ResolvedExpression {
	field := func(key string, operator ConditionOperator, values ...string) ResolvedExpression {
		return ResolvedExpression{Condition: &ResolvedCondition{Field: standardQueryField(key), Operator: operator, Values: values}}
	}
	flag := func(f QueryField) ResolvedExpression {
		f.Kind = QueriedFlag
		return ResolvedExpression{Condition: &ResolvedCondition{Field: f, Operator: Equals, Values: []string{"true"}}}
	}
	all := func(conditions ...ResolvedExpression) ResolvedExpression { return ResolvedExpression{All: conditions} }
	open := field(StatusEffectField, IsAnyOf, string(EffectNotStarted), string(EffectInProgress))
	assigned := field(AssigneesField, IsAnyOf, v.userID)
	day := civilDay(v.now)
	today := []Period{{From: day.Format(time.DateOnly), To: day.AddDate(0, 0, 1).Format(time.DateOnly)}}
	due := func(operator ConditionOperator) ResolvedExpression {
		return ResolvedExpression{Condition: &ResolvedCondition{Field: standardQueryField(DueDateField), Operator: operator, Periods: today}}
	}
	switch g {
	case DueToday:
		return all(open, assigned, due(Equals))
	case Overdue:
		return all(open, assigned, due(IsBefore))
	case Upcoming:
		return all(open, assigned, due(IsAfter))
	case WithoutDueDate:
		return all(open, assigned, field(DueDateField, IsEmpty))
	case CreatedByMe:
		return all(open, field("created_by", IsAnyOf, v.userID))
	case FollowedByMe:
		return all(open, flag(QueryField{Key: FollowedField, open: true}))
	case DelegatedByMe:
		return all(open, flag(QueryField{Key: DelegatedField}))
	default:
		return all(assigned, field(StatusEffectField, IsAnyOf, string(EffectCompleted), string(EffectCancelled)))
	}
}

// MyWorkCounts returns how many work items each MyWorkGroup has for the actor at this moment, as
// a Query with nothing but this group counts them. timeZone is that of their device. It returns
// UnknownTimeZone.
func (uc WorkItemUsecase) MyWorkCounts(ctx context.Context, actor Actor, workspaceID, timeZone string) (map[MyWorkGroup]int, error) {
	counts := make(map[MyWorkGroup]int, len(myWorkGroups))
	err := uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		viewer, err := readQueryViewer(ctx, r, actor, workspace.ID, timeZone, time.Now())
		if err != nil {
			return err
		}
		groups := make([]ResolvedExpression, len(myWorkGroups))
		for i, g := range myWorkGroups {
			groups[i] = viewer.myWork(g)
		}
		numbers, err := r.CountPersonalWorkItems(ctx, actor, workspace.ID, groups)
		if err != nil {
			return err
		}
		for i, g := range myWorkGroups {
			counts[g] = numbers[i]
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return counts, nil
}
