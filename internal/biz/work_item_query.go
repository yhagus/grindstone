package biz

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"
)

// WorkItemQuery asks for some of the work items that a viewer may view, in an order and in
// groups. It is for every reader of work items, such as a list, a saved view, a report or a
// rule.
type WorkItemQuery struct {
	WorkItemFilter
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
}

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
}

// ItemGroup counts the work items with one value, as QueryField.parseGroup reads it.
type ItemGroup struct {
	Value string
	Count int
}

// ResolvedQuery is a WorkItemQuery that was checked, as it is for one viewer at one moment.
type ResolvedQuery struct {
	WorkItemFilter
	Expression *ResolvedExpression
	Sorts      []ResolvedSort
	GroupBy    *QueryField
	Group      *string
	// ReachedScopes are the IDs of the projects and folders whose names the viewer may know,
	// with those of the lists and labels in them. The order must not tell any other name.
	// They are missing when there is nothing to order.
	ReachedScopes []string
	// After is where the former page ended, nil for the first page.
	After *ItemPosition
	// Limit is how many work items to return. Below 1 there are none.
	Limit int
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
	// MatchingWorkItems returns limit of the work items that the actor may view and that match
	// q, and the position of the last one unless none follows. A field that the actor may not
	// view on a work item counts as having no value there, and so does a reference to a work
	// item that they may not view. A value whose name they may not know has no place in an order
	// by names, and comes with the missing ones. It returns UnknownCursor for a position that q
	// cannot have.
	MatchingWorkItems(ctx context.Context, actor Actor, workspaceID string, q ResolvedQuery) (items []WorkItem, next *ItemPosition, err error)
	// CountMatchingWorkItems returns how many work items there are for MatchingWorkItems on
	// all pages and in all groups, and the groups in the order of their field. Those whose names
	// the actor may not know come after the others, in the order of their values.
	CountMatchingWorkItems(ctx context.Context, actor Actor, workspaceID string, q ResolvedQuery) (total int, groups []ItemGroup, err error)
}

// Query returns limit of the work items that match q after cursor, which is empty for the
// first page. With a limit below 1 it only counts. Me, relative dates and access are those of the actor at this moment. It returns
// UnknownTimeZone, or RefusedQuery and AmbiguousPlace, joined, for what is wrong with q, and
// UnknownCursor for a cursor of another query or user.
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
		if err != nil {
			return err
		}
		identity, err := q.identity(workspace.ID, actor.UserID)
		if err != nil {
			return err
		}
		resolved.Limit = limit
		if cursor != "" {
			if resolved.After, err = readCursor(cursor, identity); err != nil {
				return err
			}
		}
		items, next, err := r.MatchingWorkItems(ctx, actor, workspace.ID, resolved)
		if err != nil {
			return err
		}
		if found.Total, found.Groups, err = r.CountMatchingWorkItems(ctx, actor, workspace.ID, resolved); err != nil {
			return err
		}
		if next != nil {
			if found.Cursor, err = writeCursor(*next, identity); err != nil {
				return err
			}
		}
		found.Items, err = listWorkItems(ctx, r, actor, workspace.ID, items)
		return err
	})
	if err != nil {
		return WorkItemMatches{}, err
	}
	return found, nil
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

// resolveFields is the part of resolveQuery that is about fields. problems are everything that
// is wrong with them.
func (v queryViewer) resolveFields(q WorkItemQuery) (resolved ResolvedQuery, problems RefusedQuery) {
	resolved.WorkItemFilter = q.WorkItemFilter
	if q.Expression != nil {
		var e ResolvedExpression
		e, problems = v.resolve(*q.Expression)
		resolved.Expression = &e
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
	return resolved, problems
}

// identity tells q for a user apart from every other query.
func (q WorkItemQuery) identity(workspaceID, userID string) (string, error) {
	document, err := json.Marshal(struct {
		WorkspaceID, UserID string
		Query               WorkItemQuery
	}{workspaceID, userID, q})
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
