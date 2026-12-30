package biz

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// maxSavedViews is how many views a member can find in one place when they add one, and
	// how many shared ones it can have.
	maxSavedViews = 100
	// maxViewDefinition is how many bytes a SavedViewDefinition can take as JSON.
	maxViewDefinition = 64 << 10
)

// ViewLayout is the way a view presents its work items.
type ViewLayout string

const (
	// ListLayout has a row for each work item.
	ListLayout ViewLayout = "list"
	// BoardLayout has a column of cards for each group. Without a choice they are those of the status.
	BoardLayout ViewLayout = "board"
	// CalendarLayout puts work items on their dates.
	CalendarLayout ViewLayout = "calendar"
	// SpreadsheetLayout has a cell for each field.
	SpreadsheetLayout ViewLayout = "spreadsheet"
	// GanttLayout draws bars from the start dates to the due dates, and relationships between them.
	GanttLayout ViewLayout = "gantt"
	// TimelineLayout draws bars like GanttLayout, without relationships.
	TimelineLayout ViewLayout = "timeline"
)

// SavedView is a tab over the work items of a place. It holds how to find and show them, and
// gives nobody access to any.
type SavedView struct {
	ID, WorkspaceID string
	Place           ViewPlace
	Name            string
	// Shared views are for everybody who reaches the place. Any other one is for its owner
	// alone, and nobody else learns that it exists.
	Shared bool
	// OwnerID and OwnerName are empty once the account is deleted. The owner of a shared view
	// can have left the workspace.
	OwnerID, OwnerName string
	Layout             ViewLayout
	Definition         SavedViewDefinition
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// SavedViewDefinition says which work items of its place a view shows, and how. Fields are
// named by their keys. Whoever saved one could use it then, but it can be gone, or hidden from
// another viewer.
//
// It is stored as encoding/json writes it. The settings of one layout belong to ViewOptions,
// where older views lack them.
type SavedViewDefinition struct {
	// Query and Archived are those of WorkItemFilter.
	Query    string `json:"query,omitempty"`
	Archived bool   `json:"archived,omitempty"`
	// MyWork is that of WorkItemQuery.
	MyWork MyWorkGroup         `json:"myWork,omitempty"`
	Filter *WorkItemExpression `json:"filter,omitempty"`
	Sorts  []WorkItemSort      `json:"sorts,omitempty"`
	// GroupBy is empty for no groups.
	GroupBy string `json:"groupBy,omitempty"`
	// Properties are the fields to show in this order, nil for those that the layout shows
	// without a choice.
	Properties []string `json:"properties,omitzero"`
	// Options is nil when no layout has a setting.
	Options *ViewOptions `json:"options,omitempty"`
}

// ViewPlace is where a view is a tab. At most one member is set, and none for the whole
// workspace.
type ViewPlace struct {
	ProjectID, FolderID, ListID string
	// MyWork is the page with the personal work of each member. It has only personal views.
	MyWork bool
}

// canonical returns p with its IDs as PostgreSQL writes them, or AmbiguousPlace or
// MisplacedMyWork.
func (p ViewPlace) canonical() (ViewPlace, error) {
	p.ProjectID, p.FolderID, p.ListID = strings.ToLower(p.ProjectID), strings.ToLower(p.FolderID), strings.ToLower(p.ListID)
	if severalPlaces(p.ProjectID, p.FolderID, p.ListID) {
		return ViewPlace{}, AmbiguousPlace
	}
	if p.MyWork && p != (ViewPlace{MyWork: true}) {
		return ViewPlace{}, MisplacedMyWork
	}
	return p, nil
}

// describe adds p to the details of an audit event.
func (p ViewPlace) describe(details map[string]any) {
	for key, id := range map[string]string{"project_id": p.ProjectID, "folder_id": p.FolderID, "list_id": p.ListID} {
		if id != "" {
			details[key] = id
		}
	}
	if p.MyWork {
		details["my_work"] = true
	}
}

// ReachedView is a view as one member finds it.
type ReachedView struct {
	SavedView
	// Problems are the parts of the definition that the member cannot use now. The query of
	// the view fails for them while there are any in it.
	Problems RefusedQuery
	// Editable is set when the member may change and delete the view.
	Editable bool
	// Publication is who else can read it.
	Publication PublicationState
	// PublicProblems are the positions that keep the view from being public, see SavedView.publicProblems.
	PublicProblems []string
	// PublicColumns are the keys of SavedView.publicColumns.
	PublicColumns []string
}

// savedViewReader reads views. It does not ask whether their place is there or anybody
// reaches it.
type savedViewReader interface {
	// SavedView returns the view with id of the workspace, or NotFound, also for a personal
	// one of anybody but the user.
	SavedView(ctx context.Context, workspaceID, userID, id string) (SavedView, error)
	// SavedViews returns the shared views of the place and the personal ones that the user
	// has there, the oldest first.
	SavedViews(ctx context.Context, workspaceID, userID string, place ViewPlace) ([]SavedView, error)
	// SavedViewOrder returns the IDs that the member saved for the place, nil for none.
	SavedViewOrder(ctx context.Context, workspaceID, userID string, place ViewPlace) ([]string, error)
}

// viewPlaceReader reads places and what one actor may see and do there.
type viewPlaceReader interface {
	navigationReader
	ProjectReader
	nodeReader
	customFieldReader
	relationshipKindReader
}

// SavedViewSnapshot reads views and what decides access to them at one moment.
type SavedViewSnapshot interface {
	memberWorkspaceReader
	viewPlaceReader
	savedViewReader
	publicationReader
	publicationHistoryReader
}

// SavedViewRepo stores views and how members arrange them.
type SavedViewRepo interface {
	WithSavedViewSnapshot(context.Context, func(SavedViewSnapshot) error) error
	WithSavedViewTransaction(context.Context, func(SavedViewWriter) error) error
}

// SavedViewWriter changes views inside one transaction, with the workspace locked.
type SavedViewWriter interface {
	workspaceLocker
	viewPlaceReader
	savedViewReader
	publicationWriter
	// AcceptPublishedShape stores View of p, which is not withdrawn, with the custom fields that the view has now. Its
	// link stays.
	AcceptPublishedShape(ctx context.Context, p Publication) error
	// SavedViewPeople returns the IDs of the owner of the view with id and of those who published
	// or withdrew it, none when there is no such view. Lock them before the workspace, because the end
	// of their accounts changes the view and its publications too.
	SavedViewPeople(ctx context.Context, workspaceID, id string) ([]string, error)
	// IsMember reports whether the user is a member of the workspace.
	IsMember(ctx context.Context, workspaceID, userID string) (bool, error)
	// CountSavedViews returns how many shared views the place has, and how many personal ones
	// of the user.
	CountSavedViews(ctx context.Context, workspaceID, userID string, place ViewPlace) (shared, personal int, err error)
	InsertSavedView(ctx context.Context, v SavedView) error
	// UpdateSavedView stores the name, the visibility, the layout and the definition of v.
	UpdateSavedView(ctx context.Context, v SavedView) error
	DeleteSavedView(ctx context.Context, v SavedView) error
	// SaveSavedViewOrder replaces what the member saved for the place.
	SaveSavedViewOrder(ctx context.Context, workspaceID, userID string, place ViewPlace, ids []string) error
}

// arrange puts views in the order of ids. Those that ids leaves out come last and keep their
// order.
func arrange(views []SavedView, ids []string) {
	rank := map[string]int{}
	for i, id := range ids {
		rank[id] = i
	}
	slices.SortStableFunc(views, func(a, b SavedView) int {
		at, arranged := rank[a.ID]
		if !arranged {
			at = len(ids)
		}
		other, arranged := rank[b.ID]
		if !arranged {
			other = len(ids)
		}
		return cmp.Compare(at, other)
	})
}

// viewReader is for whom the definition of a saved view is.
type viewReader struct {
	queryViewer
	// kinds are all relationship kinds of the workspace.
	kinds []RelationshipKind
}

// problems returns everything in d that the viewer cannot use now.
func (v viewReader) problems(d SavedViewDefinition) RefusedQuery {
	_, problems := v.resolveFields(WorkItemQuery{Expression: d.Filter, Sorts: d.Sorts, GroupBy: d.GroupBy})
	for i, key := range d.Properties {
		if _, known := v.fields[key]; !known {
			problems = append(problems, QueryProblem{PropertiesPart, strconv.Itoa(i), UnknownQueryField})
		}
	}
	if d.Options != nil {
		problems = append(problems, v.optionProblems(*d.Options)...)
	}
	return problems
}

// RefusedDefinition is what is wrong with the definition of a saved view.
type RefusedDefinition struct{ Problems RefusedQuery }

func (e RefusedDefinition) Error() string { return "definition: " + e.Problems.Error() }
func (e RefusedDefinition) Unwrap() error { return e.Problems }

// requireUsable returns UnstorableDefinition, or RefusedDefinition for everything that the
// viewer cannot use in d, except what is in former already and cannot be used there either.
// That may stay, also at another position, so that somebody can repair one part at a time.
func (v viewReader) requireUsable(d, former SavedViewDefinition) error {
	if fits, err := storableDocument(d, maxViewDefinition); err != nil {
		return err
	} else if !fits {
		return UnstorableDefinition
	}
	kept := map[string]int{}
	for _, p := range v.problems(former) {
		broken, err := former.brokenPart(p)
		if err != nil {
			return err
		}
		kept[broken]++
	}
	var added RefusedQuery
	for _, p := range v.problems(d) {
		broken, err := d.brokenPart(p)
		if err != nil {
			return err
		}
		if kept[broken] > 0 {
			kept[broken]--
			continue
		}
		added = append(added, p)
	}
	if len(added) > 0 {
		return RefusedDefinition{added}
	}
	return nil
}

// brokenPart describes what p, a problem of d, is about, and not where that is. Two are equal
// when one part was left as it is. For a value it is that value in its field with its
// operator, and for anything else in a condition the whole condition.
func (d SavedViewDefinition) brokenPart(p QueryProblem) (string, error) {
	steps := strings.Split(p.Path, ".")
	broken := []any{p.Part}
	switch p.Part {
	case FilterPart:
		c, member := d.Filter.conditionAt(steps)
		if c != nil && len(member) == 2 {
			broken = append(broken, c.Field, c.Operator, c.Operands[position(member[1])])
		} else {
			broken = append(broken, c)
		}
	case SortsPart:
		broken = append(broken, d.Sorts[position(steps[0])])
	case GroupByPart:
		broken = append(broken, d.GroupBy)
	case PropertiesPart:
		broken = append(broken, d.Properties[position(steps[0])])
	case OptionsPart:
		broken = append(broken, d.Options.brokenOption(p.Path)...)
	}
	text, err := json.Marshal(broken)
	return string(text), err
}

// conditionAt follows the path of a problem to a condition and returns it with the rest of
// the path. It returns nil when the problem is about a group.
func (e *WorkItemExpression) conditionAt(steps []string) (c *WorkItemCondition, member []string) {
	for {
		switch steps[0] {
		case "condition":
			return e.Condition, steps[1:]
		case "all":
			e = &e.All[position(steps[1])]
		case "any":
			e = &e.Any[position(steps[1])]
		default:
			return nil, nil
		}
		if steps = steps[2:]; len(steps) == 0 {
			return nil, nil
		}
	}
}

// position reads the index in the path of a QueryProblem, which is always a number there.
func position(step string) int {
	i, _ := strconv.Atoi(step)
	return i
}
