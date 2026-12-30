package biz

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// WorkItemQuery asks for some of the work items that a viewer may view, in an order and in
// groups. It is for every reader of work items, such as a list, a saved view, a report or a
// rule. A member that changes what is found belongs into queryIdentity too.
type WorkItemQuery struct {
	WorkItemFilter
	// ItemIDs are the only work items to find, as far as they match everything else. Nil
	// leaves the choice to that.
	ItemIDs []string
	// Schedule is nil to find work items whatever their dates are.
	Schedule *WorkItemSchedule
	// MyWork chooses a group of the personal work of the viewer. Empty chooses all.
	MyWork MyWorkGroup
	// Expression is nil to find all.
	Expression *WorkItemExpression
	// Sorts order the work items. The newest come first where these make no difference.
	Sorts []WorkItemSort
	// GroupBy is the key of a field, empty for no groups.
	GroupBy string
	// Group limits the work items, but not their number, to the group with this value. The
	// empty one is the group without a value. Nil shows all groups.
	Group *string
	// TimeZone is the IANA name of that of the device. It counts while the preferences of the
	// viewer leave it to the device.
	TimeZone string
	// Fields are the keys of custom fields whose values come with the work items. Like
	// GroupLimit it is no part of what a cursor belongs to.
	Fields []string
	// GroupLimit is how many of the first work items to return in each group, instead of a
	// page. It needs GroupBy without Group and without a cursor. 0 returns a page.
	GroupLimit int
}

// maxFilledGroups is how many groups a GroupLimit gives work items. The others only have
// their number.
const maxFilledGroups = 50

// WorkItemSort orders work items by a field, named by its key. Those without a value come
// last either way.
type WorkItemSort struct {
	Field      string `json:"field"`
	Descending bool   `json:"descending,omitempty"`
}

// WorkItemMatches are a page of what a WorkItemQuery finds.
type WorkItemMatches struct {
	Items []ReachedWorkItem
	// Total counts all pages, whatever Group is.
	Total int
	// Groups are those of all pages. A work item with several values is in several.
	Groups []ItemGroup
	// Cursor leads to the next page, empty on the last one.
	Cursor string
	// Starts are the first pages of the first groups, by the value of the group. They are
	// missing without a GroupLimit.
	Starts map[string]GroupStart
	// References are the work items to which the values in the Fields of the query refer, as
	// far as the actor may view both, each once.
	References []ItemReference
}

// GroupStart is the first page of a group.
type GroupStart struct {
	Items []ReachedWorkItem
	// Cursor leads to the next page of the same query with this Group, empty when nothing
	// follows.
	Cursor string
}

// ItemGroup counts the work items with one value, as QueryField.parseGroup reads it.
type ItemGroup struct {
	Value string
	Count int
}

// ResolvedQuery is a WorkItemQuery that was checked, as it is for one viewer at one moment.
type ResolvedQuery struct {
	WorkItemFilter
	// ItemIDs and Schedule are those of the WorkItemQuery.
	ItemIDs  []string
	Schedule *WorkItemSchedule
	// Expression is that of the WorkItemQuery and its MyWork together.
	Expression *ResolvedExpression
	// Personal is set for a query of MyWork, which only finds what the viewer has a part in.
	Personal bool
	Sorts    []ResolvedSort
	GroupBy  *QueryField
	Group    *string
	// ReachedScopes are the IDs of the projects and folders whose names the viewer may know,
	// with those of the lists and labels in them. The order must not tell any other name.
	// They are missing when there is nothing to order.
	ReachedScopes []string
	// After is where the former page ended, nil for the first page.
	After *ItemPosition
	// Limit is how many work items to return. Below 1 there are none.
	Limit int
	// Fields are the custom fields whose values the work items need.
	Fields []CustomField
}

// GroupedItems are the IDs of the first work items of a group, and the position of the last
// one unless none follows.
type GroupedItems struct {
	IDs  []string
	Next *ItemPosition
}

// ResolvedSort is a WorkItemSort whose field is known.
type ResolvedSort struct {
	Field      QueryField
	Descending bool
}

// ItemPosition is the place of a work item in the order of a query: what it is sorted by,
// nil for no value, and its ID. It holds nothing that the viewer may not view.
type ItemPosition struct {
	Values []*string `json:"values"`
	ID     string    `json:"id"`
}

// workItemQueryReader finds work items for a viewer.
type workItemQueryReader interface {
	// Preferences is PreferencesRepo.Preferences.
	Preferences(ctx context.Context, userID string) (Preferences, error)
	itemListReader
	// MatchingWorkItems returns limit of the work items that the actor may view and that match
	// q, with their values in q.Fields, and the position of the last one unless none follows.
	// A field that the actor may not view on a work item counts as having no value there, and
	// so does a reference to a work item that they may not view. A value whose name they may
	// not know has no place in an order by names, and comes with the missing ones. It returns
	// UnknownCursor for a position that q cannot have.
	MatchingWorkItems(ctx context.Context, actor Actor, workspaceID string, q ResolvedQuery) (items []WorkItem, next *ItemPosition, err error)
	// CountMatchingWorkItems returns how many work items there are for MatchingWorkItems on
	// all pages and in all groups, and the groups in the order of their field. Those whose names
	// the actor may not know come after the others, in the order of their values.
	CountMatchingWorkItems(ctx context.Context, actor Actor, workspaceID string, q ResolvedQuery) (total int, groups []ItemGroup, err error)
	// GroupedWorkItems returns for each of groups, which are values of q.GroupBy, what
	// MatchingWorkItems finds with it as q.Group. items are those of all groups, each once, in
	// no order. It ignores q.Group and q.After.
	GroupedWorkItems(ctx context.Context, actor Actor, workspaceID string, q ResolvedQuery, groups []string) (items []WorkItem, starts map[string]GroupedItems, err error)
	// CountPersonalWorkItems returns for each of groups, by its place, how many work items it
	// matches of those that MatchingWorkItems finds for a Personal query without an Expression.
	CountPersonalWorkItems(ctx context.Context, actor Actor, workspaceID string, groups []ResolvedExpression) ([]int, error)
	// FieldActivationsAt returns what the projects and lists with placeIDs decide about the
	// custom fields, by the ID of the place, each in their order.
	FieldActivationsAt(ctx context.Context, workspaceID string, placeIDs, fieldIDs []string) (map[string][]FieldActivation, error)
}

// Query returns limit of the work items that match q after cursor, which is empty for the
// first page. With a limit below 1 it only counts. A q.GroupLimit replaces the page and its
// limit. Me, relative dates and access are those of the actor at this moment. It returns
// UnknownTimeZone, or RefusedQuery, AmbiguousPlace and MisplacedGroupLimit, joined, for what is
// wrong with q, and UnknownCursor for a cursor of another query or user.
func (uc WorkItemUsecase) Query(ctx context.Context, actor Actor, workspaceID string, q WorkItemQuery, cursor string, limit int) (WorkItemMatches, error) {
	var found WorkItemMatches
	err := uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		viewer, err := readQueryViewer(ctx, r, actor, workspace.ID, q.TimeZone, time.Now())
		if err != nil {
			return err
		}
		resolved, err := viewer.resolveQuery(q)
		if q.GroupLimit > 0 && (q.GroupBy == "" || q.Group != nil || cursor != "") {
			err = errors.Join(err, MisplacedGroupLimit)
		}
		if err != nil {
			return err
		}
		found, err = runQuery(ctx, r, actor, workspace.ID, q, resolved, cursor, limit)
		return err
	})
	if err != nil {
		return WorkItemMatches{}, err
	}
	return found, nil
}

// runQuery runs q, which is resolved for the actor. A q.GroupLimit replaces the page and its limit. It returns
// UnknownCursor for a cursor of another query or actor.
func runQuery(ctx context.Context, r workItemQueryReader, actor Actor, workspaceID string, q WorkItemQuery, resolved ResolvedQuery, cursor string, limit int) (found WorkItemMatches, err error) {
	if q.GroupLimit > 0 {
		resolved.Limit = q.GroupLimit
		return groupedMatches(ctx, r, actor, workspaceID, q, resolved)
	}
	identity, err := q.identity(workspaceID, actor.UserID)
	if err != nil {
		return WorkItemMatches{}, err
	}
	resolved.Limit = limit
	if cursor != "" {
		if resolved.After, err = readCursor(cursor, identity); err != nil {
			return WorkItemMatches{}, err
		}
	}
	items, next, err := r.MatchingWorkItems(ctx, actor, workspaceID, resolved)
	if err != nil {
		return WorkItemMatches{}, err
	}
	if found.Total, found.Groups, err = r.CountMatchingWorkItems(ctx, actor, workspaceID, resolved); err != nil {
		return WorkItemMatches{}, err
	}
	if next != nil {
		if found.Cursor, err = writeCursor(*next, identity); err != nil {
			return WorkItemMatches{}, err
		}
	}
	if found.Items, err = listQueriedItems(ctx, r, actor, workspaceID, items, resolved.Fields); err != nil {
		return WorkItemMatches{}, err
	}
	found.References = visibleReferences(found.Items)
	return found, nil
}

// groupedMatches returns the groups of q, which is resolved, with the work items at the start
// of the first ones.
func groupedMatches(ctx context.Context, r workItemQueryReader, actor Actor, workspaceID string, q WorkItemQuery, resolved ResolvedQuery) (found WorkItemMatches, err error) {
	if found.Total, found.Groups, err = r.CountMatchingWorkItems(ctx, actor, workspaceID, resolved); err != nil {
		return WorkItemMatches{}, err
	}
	var values []string
	for _, g := range found.Groups[:min(len(found.Groups), maxFilledGroups)] {
		values = append(values, g.Value)
	}
	items, starts, err := r.GroupedWorkItems(ctx, actor, workspaceID, resolved, values)
	if err != nil {
		return WorkItemMatches{}, err
	}
	listed, err := listQueriedItems(ctx, r, actor, workspaceID, items, resolved.Fields)
	if err != nil {
		return WorkItemMatches{}, err
	}
	byID := make(map[string]ReachedWorkItem, len(listed))
	for _, i := range listed {
		byID[i.ID] = i
	}
	found.Starts = make(map[string]GroupStart, len(values))
	for _, value := range values {
		var start GroupStart
		for _, id := range starts[value].IDs {
			start.Items = append(start.Items, byID[id])
		}
		if next := starts[value].Next; next != nil {
			// The next page is one of the group alone.
			q.Group = &value
			identity, err := q.identity(workspaceID, actor.UserID)
			if err != nil {
				return WorkItemMatches{}, err
			}
			if start.Cursor, err = writeCursor(*next, identity); err != nil {
				return WorkItemMatches{}, err
			}
		}
		found.Starts[value] = start
	}
	found.References = visibleReferences(listed)
	return found, nil
}

// listQueriedItems is listWorkItems for work items with their values in fields. The result
// tells what it does about custom fields of these alone.
func listQueriedItems(ctx context.Context, r workItemQueryReader, actor Actor, workspaceID string, items []WorkItem, fields []CustomField) ([]ReachedWorkItem, error) {
	listed, err := listWorkItems(ctx, r, actor, workspaceID, items)
	if err != nil || len(fields) == 0 {
		return listed, err
	}
	var places, fieldIDs []string
	for _, i := range items {
		places = append(places, i.ProjectID, i.ListID)
	}
	for _, f := range fields {
		fieldIDs = append(fieldIDs, f.ID)
	}
	activations, err := r.FieldActivationsAt(ctx, workspaceID, canonicalIDs(places), fieldIDs)
	if err != nil {
		return nil, err
	}
	ofLists := map[string][]ConfiguredField{}
	for n, i := range items {
		if _, known := ofLists[i.ListID]; !known {
			ofLists[i.ListID] = placedActivations{project: activations[i.ProjectID], list: activations[i.ListID]}.defined(fields)
		}
		listed[n].fields = ofLists[i.ListID]
	}
	return listed, nil
}

// visibleReferences returns the work items to which ReachedWorkItem.VisibleValues of items
// refer, each once, by ID.
func visibleReferences(items []ReachedWorkItem) []ItemReference {
	var references []ItemReference
	for _, i := range items {
		seen := i.seen(i.hides)
		for _, f := range i.visibleFields() {
			v, _ := seen.customValue(f.Key)
			references = append(references, v.Items...)
		}
	}
	slices.SortFunc(references, func(a, b ItemReference) int { return strings.Compare(a.ID, b.ID) })
	return slices.Compact(references)
}

// weekdays are the values of Preferences.FirstWeekday.
var weekdays = map[string]time.Weekday{"monday": time.Monday, "saturday": time.Saturday, "sunday": time.Sunday}

// readQueryViewer returns the actor as the viewer of queries at now. timeZone is that of
// their device. It returns UnknownTimeZone for one that does not exist.
func readQueryViewer(ctx context.Context, r WorkItemSnapshot, actor Actor, workspaceID, timeZone string, now time.Time) (queryViewer, error) {
	if err := requireTimeZone(timeZone); err != nil {
		return queryViewer{}, err
	}
	state, err := r.ActorWorkspaceAccess(ctx, actor, workspaceID)
	if err != nil {
		return queryViewer{}, err
	}
	custom, err := r.CustomFields(ctx, workspaceID)
	if err != nil {
		return queryViewer{}, err
	}
	preferences, err := r.Preferences(ctx, actor.UserID)
	if err != nil {
		return queryViewer{}, err
	}
	if preferences.TimeZone != "" {
		timeZone = preferences.TimeZone
	}
	// The empty name is UTC.
	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		return queryViewer{}, err
	}
	return queryViewer{userID: actor.UserID, access: state, fields: usableFields(state, actor.UserID, custom), now: now.In(zone), firstWeekday: weekdays[preferences.FirstWeekday]}, nil
}

// resolveQuery returns what q means for the viewer, without a page. It returns RefusedQuery
// and AmbiguousPlace, joined.
func (v queryViewer) resolveQuery(q WorkItemQuery) (ResolvedQuery, error) {
	resolved, problems := v.resolveFields(q)
	if q.MyWork != "" {
		resolved.Personal = true
		mine := []ResolvedExpression{v.myWork(q.MyWork)}
		if resolved.Expression != nil {
			mine = append(mine, *resolved.Expression)
		}
		resolved.Expression = &ResolvedExpression{All: mine}
	}
	if len(q.Sorts) > 0 || q.GroupBy != "" {
		resolved.ReachedScopes = v.access.reachedScopes(v.userID)
	}
	var refused error
	if len(problems) > 0 {
		refused = problems
	}
	if severalPlaces(q.ProjectID, q.FolderID, q.ListID) {
		refused = errors.Join(refused, AmbiguousPlace)
	}
	return resolved, refused
}

// severalPlaces reports whether more than one of ids is not empty.
func severalPlaces(ids ...string) bool {
	return len(slices.DeleteFunc(ids, func(id string) bool { return id == "" })) > 1
}

// resolveFields is the part of resolveQuery that is about fields and their values. problems
// are everything that is wrong with them.
func (v queryViewer) resolveFields(q WorkItemQuery) (resolved ResolvedQuery, problems RefusedQuery) {
	resolved.WorkItemFilter, resolved.ItemIDs, resolved.Schedule = q.WorkItemFilter, q.ItemIDs, q.Schedule
	if q.Expression != nil {
		var e ResolvedExpression
		e, problems = v.resolve(*q.Expression)
		resolved.Expression = &e
	}
	if q.Schedule != nil {
		problems = append(problems, q.Schedule.problems()...)
	}
	for i, s := range q.Sorts {
		path := strconv.Itoa(i) + ".field"
		f, known := v.fields[s.Field]
		if !known {
			problems = append(problems, QueryProblem{SortsPart, path, UnknownQueryField})
		} else if !f.sorts {
			problems = append(problems, QueryProblem{SortsPart, path, UnsortableField})
		}
		resolved.Sorts = append(resolved.Sorts, ResolvedSort{Field: f, Descending: s.Descending})
	}
	if q.GroupBy != "" {
		f, known := v.fields[q.GroupBy]
		if !known {
			problems = append(problems, QueryProblem{GroupByPart, "", UnknownQueryField})
		} else if !f.groupable {
			problems = append(problems, QueryProblem{GroupByPart, "", UngroupableField})
		} else {
			resolved.GroupBy = &f
		}
	}
	if q.Group != nil && (q.GroupBy == "" || resolved.GroupBy != nil) {
		valid := false
		if resolved.GroupBy != nil {
			var value string
			value, valid = resolved.GroupBy.parseGroup(*q.Group)
			resolved.Group = &value
		}
		if !valid {
			problems = append(problems, QueryProblem{GroupPart, "", UnknownGroup})
		}
	}
	for i, key := range q.Fields {
		// The work items have the standard fields anyway.
		if f, known := v.fields[key]; !known || f.Custom == nil {
			problems = append(problems, QueryProblem{FieldsPart, strconv.Itoa(i), UnknownQueryField})
		} else {
			resolved.Fields = append(resolved.Fields, *f.Custom)
		}
	}
	return resolved, problems
}

// queryIdentity is what tells a WorkItemQuery apart from every other one. Clients hold cursors
// with the hash of its JSON, so the present members keep their names and their order, and a new
// one is left out while it is empty.
type queryIdentity struct {
	WorkItemFilter
	ItemIDs    []string          `json:",omitempty"`
	Schedule   *WorkItemSchedule `json:",omitempty"`
	MyWork     MyWorkGroup       `json:",omitempty"`
	Expression *WorkItemExpression
	Sorts      []sortIdentity
	GroupBy    string
	Group      *string
	TimeZone   string
}

// sortIdentity is a WorkItemSort, which has other names in a saved view.
type sortIdentity struct {
	Field      string
	Descending bool
}

// identity tells q for a user apart from every other query.
func (q WorkItemQuery) identity(workspaceID, userID string) (string, error) {
	identity := queryIdentity{WorkItemFilter: q.WorkItemFilter, ItemIDs: q.ItemIDs, Schedule: q.Schedule, MyWork: q.MyWork, Expression: q.Expression, GroupBy: q.GroupBy, Group: q.Group, TimeZone: q.TimeZone}
	for _, s := range q.Sorts {
		identity.Sorts = append(identity.Sorts, sortIdentity(s))
	}
	document, err := json.Marshal(struct {
		WorkspaceID, UserID string
		Query               queryIdentity
	}{workspaceID, userID, identity})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(document)
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

// cursorDocument is what a cursor holds, which the client could read and change. It gives no
// access: whatever it says, a query finds only what the viewer may view.
type cursorDocument struct {
	Query string `json:"query"`
	ItemPosition
}

func writeCursor(p ItemPosition, identity string) (string, error) {
	document, err := json.Marshal(cursorDocument{identity, p})
	return base64.RawURLEncoding.EncodeToString(document), err
}

// readCursor returns the position in a result of writeCursor for the same identity, or
// UnknownCursor.
func readCursor(cursor, identity string) (*ItemPosition, error) {
	document, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, UnknownCursor
	}
	var c cursorDocument
	if json.Unmarshal(document, &c) != nil || c.Query != identity {
		return nil, UnknownCursor
	}
	id, valid := canonicalID(c.ID)
	if !valid {
		return nil, UnknownCursor
	}
	return &ItemPosition{Values: c.Values, ID: id}, nil
}
