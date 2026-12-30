package biz

import (
	"context"
	"errors"
	"slices"
	"time"
)

const (
	// publicPageSize is how many work items a reader without an account gets at once.
	publicPageSize = 50
	// publicGroupSize is the same for the start of each group.
	publicGroupSize = 20
)

// PublicView is a published view for a reader without an account. It names nothing else of the workspace.
type PublicView struct {
	Name   string
	Layout ViewLayout
	// Columns are the fields that readers see, the title first.
	Columns []QueryField
	// GroupBy is the key of one of the Columns, empty for no groups.
	GroupBy string
	// Scale is that of the layout, empty until somebody chooses.
	Scale ViewScale
	// ColumnWidths are those of a spreadsheet, for Columns alone.
	ColumnWidths map[string]int
	// Total counts the work items of all groups and pages once.
	Total  int
	Groups []PublicGroup
	// Items are a page of the view without groups, or of the group that the reader asked for.
	Items []PublicItem
	// Cursor is a text of PublicReferences, empty on the last page.
	Cursor string
}

// PublicGroup is a group of a PublicView.
type PublicGroup struct {
	// Value names the group in another request. It is a text of PublicReferences where members get an ID.
	Value string
	// Choice is nil for a value that says everything itself.
	Choice *PublicChoice
	Count  int
	// Items are the first ones, see WorkItemMatches.Starts.
	Items  []PublicItem
	Cursor string
}

// PublicItem is a work item as a reader without an account sees it.
type PublicItem struct {
	Title string
	// Values are those in the other Columns, by key. A missing one has no entry.
	Values map[string]PublicValue
}

// PublicValue is what a work item has in one field.
type PublicValue struct {
	// Text is a date as YYYY-MM-DD, a moment in RFC 3339, a decimal number or a CategoryEffect.
	Text string
	// Flag is nil for anything but a checkbox.
	Flag    *bool
	Choices []PublicChoice
}

// PublicChoice is a value that somebody defined, without its ID.
type PublicChoice struct {
	Name, Color string
	// Effect is only set for a status.
	Effect CategoryEffect
}

// PublicViewSnapshot reads published views at one moment.
type PublicViewSnapshot interface {
	publicReader
	workItemQueryReader
	nodeReader
	customFieldReader
	// SavedView is that of SavedViewSnapshot.
	SavedView(ctx context.Context, workspaceID, userID, id string) (SavedView, error)
	// PublicChoices returns what the values of a standard field are called, by ID. The field is one of
	// StatusItemField, TypeItemField, PriorityItemField, EstimateField, LabelsField and ListField.
	PublicChoices(ctx context.Context, workspaceID, field string, ids []string) (map[string]PublicChoice, error)
}

// PublicViewRepo reads published views.
type PublicViewRepo interface {
	WithPublicViewSnapshot(context.Context, func(PublicViewSnapshot) error) error
}

// PublicViewUsecase shows published views to readers without an account. It returns NotFound for every token that
// does not lead to a view now, as requirePublic describes.
type PublicViewUsecase struct {
	Repo       PublicViewRepo
	References *PublicReferences
}

// View returns the view to which the token leads, with the start of each group or its first page. group and cursor are
// all that a reader chooses: another group alone, nil for all, and a later page. NotFound also answers a group that
// the view cannot have and a cursor that is not from there, for example because the view changed.
func (uc PublicViewUsecase) View(ctx context.Context, token string, group *string, cursor string) (shown PublicView, err error) {
	err = uc.Repo.WithPublicViewSnapshot(ctx, func(r PublicViewSnapshot) (err error) {
		shown, err = uc.read(ctx, r, token, group, cursor)
		return err
	})
	if err != nil {
		return PublicView{}, err
	}
	return shown, nil
}

func (uc PublicViewUsecase) read(ctx context.Context, r PublicViewSnapshot, token string, group *string, cursor string) (PublicView, error) {
	publication, err := requirePublic(ctx, r, ViewPublication, token)
	if err != nil {
		return PublicView{}, err
	}
	workspaceID := publication.WorkspaceID
	// The publication stands for its readers, because it is no user.
	v, err := r.SavedView(ctx, workspaceID, publication.ID, publication.Of.ID)
	if err != nil {
		return PublicView{}, err
	}
	custom, err := r.CustomFields(ctx, workspaceID)
	if err != nil {
		return PublicView{}, err
	}
	fields := allQueryFields(custom)
	if len(v.publicProblems(fields)) > 0 {
		return PublicView{}, NotFound
	}
	projectID, scopeID, _, err := v.Place.locate(ctx, r, workspaceID)
	if err != nil {
		return PublicView{}, err
	}
	columns := v.publicColumns(fields)
	hidden := fields[v.publicGroupBy()].holdsIDs()
	if group != nil && *group != "" && hidden {
		named, err := uc.References.open(publication.ID, groupReference, *group)
		if err != nil {
			return PublicView{}, err
		}
		group = &named
	}
	if cursor != "" {
		if cursor, err = uc.References.open(publication.ID, cursorReference, cursor); err != nil {
			return PublicView{}, err
		}
	}
	reader := anonymousReader(publication.ID, scopeID, v.Place.ListID, columns)
	state, err := r.ActorWorkspaceAccess(ctx, reader, workspaceID)
	if err != nil {
		return PublicView{}, err
	}
	// Relative dates are the same for everybody, so nobody asks for the time zone of the reader.
	viewer := queryViewer{userID: reader.UserID, access: state, fields: v.publicUse(fields), now: time.Now().UTC(), firstWeekday: time.Monday}
	q := v.publicQuery(columns, group, cursor)
	resolved, err := viewer.resolvePublicQuery(q, projectID)
	if err != nil {
		return PublicView{}, err
	}
	found, err := runQuery(ctx, r, reader, workspaceID, q, resolved, cursor, publicPageSize)
	if errors.Is(err, UnknownCursor) {
		return PublicView{}, NotFound
	}
	if err != nil {
		return PublicView{}, err
	}
	names, err := choiceNames(ctx, r, workspaceID, columns, q.GroupBy, found)
	if err != nil {
		return PublicView{}, err
	}
	shown := v.public(columns, found, names)
	uc.seal(&shown, publication.ID, hidden)
	return shown, nil
}

// seal encrypts everything in v that a reader sends back, the values of groups only if they are IDs. The group without a value
// stays empty.
func (uc PublicViewUsecase) seal(v *PublicView, publicationID string, groupsHoldIDs bool) {
	seal := func(kind referenceKind, text *string) {
		if *text != "" {
			*text = uc.References.seal(publicationID, kind, *text)
		}
	}
	seal(cursorReference, &v.Cursor)
	for i := range v.Groups {
		seal(cursorReference, &v.Groups[i].Cursor)
		if groupsHoldIDs {
			seal(groupReference, &v.Groups[i].Value)
		}
	}
}

// publicQuery returns the query of v for a reader who asks for group and cursor, as PublicViewUsecase.View describes.
func (v SavedView) publicQuery(columns []QueryField, group *string, cursor string) WorkItemQuery {
	q := WorkItemQuery{WorkItemFilter: WorkItemFilter{ProjectID: v.Place.ProjectID, FolderID: v.Place.FolderID, ListID: v.Place.ListID, Query: v.Definition.Query},
		Expression: v.Definition.Filter, Sorts: v.Definition.Sorts, GroupBy: v.publicGroupBy(), Group: group}
	for _, c := range columns {
		if c.Custom != nil {
			q.Fields = append(q.Fields, c.Key)
		}
	}
	if q.GroupBy != "" && group == nil && cursor == "" {
		q.GroupLimit = publicGroupSize
	}
	return q
}

// resolvePublicQuery is resolveQuery for a view without publicProblems, so only the group can be wrong, which is NotFound.
// projectID is the project of the view.
func (v queryViewer) resolvePublicQuery(q WorkItemQuery, projectID string) (ResolvedQuery, error) {
	if q.GroupBy != "" && q.Group == nil && q.GroupLimit == 0 {
		// The page of one group, without saying which.
		return ResolvedQuery{}, NotFound
	}
	text := q.Query
	// It would find a work item by its key too, which no column shows.
	q.Query = ""
	resolved, err := v.resolveQuery(q)
	if _, refused := errors.AsType[RefusedQuery](err); refused {
		return ResolvedQuery{}, NotFound
	}
	if err != nil {
		return ResolvedQuery{}, err
	}
	if text != "" {
		titled, problems := v.resolve(WorkItemExpression{Condition: &WorkItemCondition{Field: titleField, Operator: Contains, Operands: []ConditionOperand{{Text: &text}}}})
		if len(problems) > 0 {
			return ResolvedQuery{}, NotFound
		}
		all := []ResolvedExpression{titled}
		if resolved.Expression != nil {
			all = append(all, *resolved.Expression)
		}
		resolved.Expression = &ResolvedExpression{All: all}
	}
	// Labels belong to the project, and their names are there for readers who get them.
	resolved.ReachedScopes = append(resolved.ReachedScopes, projectID)
	return resolved, nil
}

// shownItems returns all work items in m.
func (m WorkItemMatches) shownItems() []ReachedWorkItem {
	items := slices.Clone(m.Items)
	for _, start := range m.Starts {
		items = append(items, start.Items...)
	}
	return items
}

// publicChoiceIDs are the IDs that a work item has in the standard fields that PublicChoices knows.
var publicChoiceIDs = map[string]func(WorkItem) []string{
	StatusItemField:   func(i WorkItem) []string { return []string{i.Status.ID} },
	TypeItemField:     func(i WorkItem) []string { return []string{i.Type.ID} },
	PriorityItemField: func(i WorkItem) []string { return []string{i.Priority.ID} },
	EstimateField:     func(i WorkItem) []string { return []string{i.Estimate.ID} },
	LabelsField:       func(i WorkItem) []string { return referenceIDs(i.Labels) },
	ListField:         func(i WorkItem) []string { return []string{i.ListID} },
}

// choiceNames returns what the choices in found are called, by the key of the column and then by ID.
func choiceNames(ctx context.Context, r PublicViewSnapshot, workspaceID string, columns []QueryField, groupBy string, found WorkItemMatches) (map[string]map[string]PublicChoice, error) {
	names := map[string]map[string]PublicChoice{}
	items := found.shownItems()
	for _, c := range columns {
		if c.Custom != nil {
			options := map[string]PublicChoice{}
			for _, o := range c.Custom.Config.Options {
				options[o.ID] = PublicChoice{Name: o.Name, Color: o.Color}
			}
			names[c.Key] = options
			continue
		}
		idsOf, isChoice := publicChoiceIDs[c.Key]
		if !isChoice {
			continue
		}
		var ids []string
		for _, i := range items {
			ids = append(ids, idsOf(i.WorkItem)...)
		}
		if c.Key == groupBy {
			for _, g := range found.Groups {
				ids = append(ids, g.Value)
			}
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == "" })
		slices.Sort(ids)
		var err error
		if names[c.Key], err = r.PublicChoices(ctx, workspaceID, c.Key, slices.Compact(ids)); err != nil {
			return nil, err
		}
	}
	return names, nil
}

// public returns v with what its query found, for readers who get the columns. The groups and cursors are still those of the query.
func (v SavedView) public(columns []QueryField, found WorkItemMatches, names map[string]map[string]PublicChoice) PublicView {
	itemsOf := func(items []ReachedWorkItem) []PublicItem {
		shown := make([]PublicItem, len(items))
		for n, i := range items {
			shown[n] = i.public(columns, names)
		}
		return shown
	}
	out := PublicView{Name: v.Name, Layout: v.Layout, Columns: columns, GroupBy: v.publicGroupBy(), Total: found.Total, Items: itemsOf(found.Items), Cursor: found.Cursor}
	for _, g := range found.Groups {
		start := found.Starts[g.Value]
		group := PublicGroup{Value: g.Value, Count: g.Count, Items: itemsOf(start.Items), Cursor: start.Cursor}
		if choice, named := names[out.GroupBy][g.Value]; named {
			group.Choice = &choice
		}
		out.Groups = append(out.Groups, group)
	}
	options := v.Definition.Options
	switch {
	case options == nil:
	case v.Layout == CalendarLayout && options.Calendar != nil:
		out.Scale = options.Calendar.Scale
	case v.Layout == GanttLayout && options.Gantt != nil:
		out.Scale = options.Gantt.Scale
	case v.Layout == TimelineLayout && options.Timeline != nil:
		out.Scale = options.Timeline.Scale
	case v.Layout == SpreadsheetLayout && options.Spreadsheet != nil:
		out.ColumnWidths = map[string]int{}
		for _, c := range columns {
			if width, chosen := options.Spreadsheet.ColumnWidths[c.Key]; chosen {
				out.ColumnWidths[c.Key] = width
			}
		}
	}
	return out
}

// public returns i with its values in columns, which have an entry in names if they are choices. It takes them
// one by one, so that nothing gets out because somebody added it to WorkItem.
func (i ReachedWorkItem) public(columns []QueryField, names map[string]map[string]PublicChoice) PublicItem {
	shown := PublicItem{Title: i.Title, Values: map[string]PublicValue{}}
	custom := i.VisibleValues()
	for _, c := range columns {
		var value PublicValue
		var ids []string
		switch {
		case c.Key == titleField || !c.Open() && !i.Views(c.Key):
			continue
		case c.Custom != nil:
			switch stored := custom[c.Key].(type) {
			case bool:
				value.Flag = &stored
			case []string:
				// In the order of the field.
				for _, o := range c.Custom.Config.Options {
					if slices.Contains(stored, o.ID) {
						ids = append(ids, o.ID)
					}
				}
			case string:
				if c.Kind == QueriedChoice {
					ids = []string{stored}
				} else {
					value.Text = stored
				}
			}
		case c.Key == StatusEffectField:
			value.Text = string(i.Status.Effect)
		case c.Key == StartDateField:
			value.Text = i.StartDate
		case c.Key == DueDateField:
			value.Text = i.DueDate
		case c.Key == "created_at":
			value.Text = i.CreatedAt.UTC().Format(time.RFC3339)
		default:
			ids = publicChoiceIDs[c.Key](i.WorkItem)
		}
		for _, id := range ids {
			if choice, named := names[c.Key][id]; named {
				value.Choices = append(value.Choices, choice)
			}
		}
		if value.Text != "" || value.Flag != nil || len(value.Choices) > 0 {
			shown.Values[c.Key] = value
		}
	}
	return shown
}
