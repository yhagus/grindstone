package biz

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
)

// FormStart names what a form starts with, a template or a draft of the actor. Both empty
// start with nothing, and a draft counts alone.
type FormStart struct{ TemplateID, DraftID string }

// DroppedValue is something that a draft or template holds and the actor cannot set.
type DroppedValue struct {
	// Key is that of the field, which can be StatusItemField or ParentField.
	Key string
	// Name is what the value or, for a custom field, the field is called now. It is empty
	// when there is no such name.
	Name string
}

// StartedValues are what a new work item in a list can start with.
type StartedValues struct {
	// Values are all that the actor may set there now.
	Values SavedItemValues
	// Dropped are the others, as far as the actor may know them, each once. HiddenDropped
	// is set when there are more.
	Dropped       []DroppedValue
	HiddenDropped bool
	// People and Items are whom and what Values name.
	People []NamedReference
	Items  []ItemReference
}

// startReader reads what a form can start with.
type startReader interface {
	draftReader
	templateReader
}

// refusesValues reports whether err is about values that somebody named, and not about the
// attempt to judge them.
func refusesValues(err error) bool {
	_, failure := errors.AsType[Failure](err)
	_, values := errors.AsType[RefusedValues](err)
	return failure || values
}

// find returns the values that s names for a work item at p, and whether the actor may know
// that there is one in the field with a key. It returns UnknownDraft and, also for a template
// of another project, UnknownTemplate.
func (s FormStart) find(ctx context.Context, r startReader, actor Actor, p newItemPlace) (SavedItemValues, func(key string) bool, error) {
	views := p.access.savedValueViewer(actor.UserID, p.resource(actor), p.defined)
	workspaceID := p.list.WorkspaceID
	if s.DraftID != "" {
		d, err := r.WorkItemDraft(ctx, workspaceID, actor.UserID, strings.ToLower(s.DraftID))
		if errors.Is(err, NotFound) {
			err = UnknownDraft
		}
		// They wrote it themselves, but a custom field can be hidden from them since.
		return d.Values, func(key string) bool { return isStandardFieldKey(key) || views(key) }, err
	}
	t, err := r.WorkItemTemplate(ctx, workspaceID, strings.ToLower(s.TemplateID))
	if errors.Is(err, NotFound) || err == nil && t.ProjectID != "" && t.ProjectID != p.project.ID {
		err = UnknownTemplate
	}
	return t.Values, views, err
}

// valueStarter sorts the values of a draft or template into those that the actor may set at
// a place and the others.
type valueStarter struct {
	reader newItemReader
	actor  Actor
	place  newItemPlace
	custom itemFieldEditor
	// from are the values to sort, and shows reports whether the actor may know that there is
	// one in the field with a key.
	from    SavedItemValues
	shows   func(key string) bool
	started StartedValues
}

// startValues returns what the actor can start a work item at p with, out of from. Each
// value is judged as WorkItemUsecase.Create would, on its own, so that one that is gone takes
// nothing else with it.
func startValues(ctx context.Context, r newItemReader, actor Actor, p newItemPlace, from SavedItemValues, shows func(key string) bool) (StartedValues, error) {
	s := &valueStarter{reader: r, actor: actor, place: p, from: from, shows: shows,
		custom: itemFieldEditor{reader: r, actor: actor, fields: p.configured, views: shows, hides: func(string) bool { return false }}}
	rights := p.rights(actor)
	// What needs no right besides the creation is no change, except in the fields that these
	// cover.
	needing, err := NewWorkItem{WorkItemValues: from.WorkItemValues}.editedFields(ctx, p, rights)
	if err != nil {
		return StartedValues{}, err
	}
	s.started.Values.Title = from.Title
	s.startStatus()
	steps := map[string]func(ctx context.Context, key string) error{LabelsField: s.startLabels, AssigneesField: s.startAssignees, PrimaryField: s.startPrimary, DueDateField: s.startDueDate}
	for _, key := range append([]string{TypeItemField}, needing...) {
		switch {
		case key == TypeItemField && from.TypeID == nil:
			continue
		case !createdFreely(key) && !rights.Permits(Action{Permission: EditWorkItemField, Target: key}):
			s.drop(key, s.fieldName(key))
			continue
		case !shows(key):
			s.started.HiddenDropped = true
			continue
		}
		step := steps[key]
		if step == nil {
			step = s.startText
			if !isStandardFieldKey(key) {
				step = s.startCustom
			}
		}
		if err := step(ctx, key); err != nil {
			return StartedValues{}, err
		}
	}
	if err := s.startParent(ctx); err != nil {
		return StartedValues{}, err
	}
	return s.started, s.nameEverybody(ctx)
}

// drop records that a value in the field with key is missing.
func (s *valueStarter) drop(key, name string) {
	dropped := DroppedValue{key, name}
	if !s.shows(key) {
		s.started.HiddenDropped = true
	} else if !slices.Contains(s.started.Dropped, dropped) {
		s.started.Dropped = append(s.started.Dropped, dropped)
	}
}

// fieldName returns the name of the custom field with key, empty for a standard one.
func (s *valueStarter) fieldName(key string) string {
	for _, f := range s.place.defined {
		if f.Key == key {
			return f.Name
		}
	}
	return ""
}

// accept returns a new work item with v alone, and whether it can have that.
func (s *valueStarter) accept(ctx context.Context, v SavedItemValues) (_ WorkItem, accepted bool, err error) {
	var keys []string
	for key := range v.CustomFields {
		keys = append(keys, key)
	}
	i, err := v.valued(ctx, s.custom, s.place.fields(), s.place.settings, s.place.blank(), keys)
	if err != nil && refusesValues(err) {
		return WorkItem{}, false, nil
	}
	return i, err == nil, err
}

func (s *valueStarter) startStatus() {
	if s.from.StatusID == nil {
		return
	}
	if _, starts := (Workflow{Statuses: s.place.workflow.initialStatuses()}).status(*s.from.StatusID); starts {
		s.started.Values.StatusID = s.from.StatusID
		return
	}
	present, _ := s.place.workflow.status(*s.from.StatusID)
	s.drop(StatusItemField, present.Name)
}

// startText starts a standard field that no other one decides about.
func (s *valueStarter) startText(ctx context.Context, key string) error {
	_, accepted, err := s.accept(ctx, s.from.only(key))
	if err != nil {
		return err
	}
	if accepted {
		s.started.Values = s.started.Values.completed(s.from.only(key))
		return nil
	}
	name := ""
	if key == TypeItemField {
		// The project can have stopped to offer it.
		present, _ := choiceWithID(s.place.settings.Types, *s.from.TypeID)
		name = present.Name
	}
	s.drop(key, name)
	return nil
}

func (s *valueStarter) startDueDate(ctx context.Context, key string) error {
	due := s.from.only(key)
	due.StartDate = s.started.Values.StartDate
	_, accepted, err := s.accept(ctx, due)
	if err != nil {
		return err
	}
	if accepted {
		s.started.Values.DueDate = due.DueDate
	} else {
		s.drop(key, "")
	}
	return nil
}

func (s *valueStarter) startLabels(_ context.Context, key string) error {
	var kept []string
	for _, id := range *s.from.LabelIDs {
		if slices.ContainsFunc(s.place.settings.Labels, func(l Label) bool { return l.ID == id }) {
			kept = append(kept, id)
		} else {
			s.drop(key, "")
		}
	}
	if len(kept) > 0 {
		s.started.Values.LabelIDs = &kept
	}
	return nil
}

func (s *valueStarter) startAssignees(ctx context.Context, key string) error {
	present, err := s.reader.MemberNames(ctx, s.place.list.WorkspaceID, *s.from.AssigneeIDs)
	if err != nil {
		return err
	}
	kept := []string{}
	for _, id := range *s.from.AssigneeIDs {
		fits, err := assignableUsers(s.reader, s.place.fields())(ctx, []string{id})
		if err != nil {
			return err
		}
		if fits {
			kept = append(kept, id)
		} else {
			s.drop(key, referenceName(present, id))
		}
	}
	// Without any of them the default of the project counts, and not nobody.
	if len(kept) > 0 || len(*s.from.AssigneeIDs) == 0 {
		s.started.Values.AssigneeIDs = &kept
	}
	return nil
}

func (s *valueStarter) startPrimary(ctx context.Context, key string) error {
	primary := s.from.only(key)
	primary.AssigneeIDs = s.started.Values.AssigneeIDs
	_, accepted, err := s.accept(ctx, primary)
	if err != nil {
		return err
	}
	id := *s.from.PrimaryAssigneeID
	switch {
	case accepted:
		s.started.Values.PrimaryAssigneeID = &id
	case s.from.AssigneeIDs != nil && slices.Contains(*s.from.AssigneeIDs, id):
		// They are missing among the assignees already.
	default:
		present, err := s.reader.MemberNames(ctx, s.place.list.WorkspaceID, []string{id})
		if err != nil {
			return err
		}
		s.drop(key, referenceName(present, id))
	}
	return nil
}

// startCustom starts a custom field that the actor may view and edit. Of a list it keeps the
// entries that the field can still hold.
func (s *valueStarter) startCustom(ctx context.Context, key string) error {
	c, _ := fieldKeyed(s.place.configured, key)
	if !c.Enabled {
		s.drop(key, s.fieldName(key))
		return nil
	}
	raw := s.from.CustomFields[key]
	if value, err := c.Field.itemValue(ctx, raw, anything); err == nil && value == nil {
		// A required field gets its default anyway.
		if !c.Required {
			s.keepCustom(key, nil)
		}
		return nil
	}
	entries := []FieldValue{raw}
	list, several := raw.([]any)
	if several {
		if len(list) > maxFieldIDs || c.Field.Type == WorkItemsField && len(list) > maxFieldItems {
			s.drop(key, c.Field.Name)
			return nil
		}
		entries = nil
		for _, entry := range list {
			entries = append(entries, []any{entry})
		}
	}
	var kept []string
	for _, entry := range entries {
		one := SavedItemValues{WorkItemValues: WorkItemValues{CustomFields: map[string]FieldValue{key: entry}}}
		i, accepted, err := s.accept(ctx, one)
		if err != nil {
			return err
		}
		if !accepted {
			if several && c.Field.Type == WorkItemsField {
				// It is gone or hidden, and they may not learn which.
				s.started.HiddenDropped = true
			} else {
				s.drop(key, c.Field.Name)
			}
			continue
		}
		value, _ := i.customValue(key)
		s.started.People = append(s.started.People, value.Users...)
		s.started.Items = append(s.started.Items, value.Items...)
		if ids, isList := value.Value.([]string); isList {
			kept = append(kept, ids...)
			continue
		}
		s.keepCustom(key, value.Value)
	}
	if len(kept) > 0 {
		slices.Sort(kept)
		s.keepCustom(key, slices.Compact(kept))
	}
	return nil
}

func (s *valueStarter) keepCustom(key string, value FieldValue) {
	if s.started.Values.CustomFields == nil {
		s.started.Values.CustomFields = map[string]FieldValue{}
	}
	s.started.Values.CustomFields[key] = value
}

func (s *valueStarter) startParent(ctx context.Context) error {
	if s.from.ParentID == nil || *s.from.ParentID == "" {
		return nil
	}
	id, workspaceID := *s.from.ParentID, s.place.list.WorkspaceID
	visible, err := s.reader.ItemReferences(ctx, s.actor, workspaceID, []string{id})
	if err != nil {
		return err
	}
	if len(visible) == 0 {
		s.started.HiddenDropped = true
		return nil
	}
	parent, err := findParent(ctx, s.reader, s.actor, workspaceID, s.place.project.ID, id)
	switch {
	case errors.Is(err, UnavailableParent) || errors.Is(err, Forbidden) || parent.ArchivedAt != nil:
		s.drop(ParentField, visible[0].Title)
	case err != nil:
		return err
	default:
		s.started.Values.ParentID = &id
		s.started.Items = append(s.started.Items, visible[0])
	}
	return nil
}

// nameEverybody completes People with the assignees, and gives them and Items an order in
// which each is there once.
func (s *valueStarter) nameEverybody(ctx context.Context) error {
	var ids []string
	replace(&ids, s.started.Values.AssigneeIDs)
	ids = append(slices.Clone(ids), referenceIDs(s.started.People)...)
	if s.started.Values.PrimaryAssigneeID != nil {
		ids = append(ids, named(*s.started.Values.PrimaryAssigneeID)...)
	}
	s.started.People = nil
	if len(ids) > 0 {
		var err error
		if s.started.People, err = s.reader.MemberNames(ctx, s.place.list.WorkspaceID, ids); err != nil {
			return err
		}
	}
	slices.SortFunc(s.started.Items, func(a, b ItemReference) int {
		return cmp.Or(strings.Compare(a.Title, b.Title), strings.Compare(a.ID, b.ID))
	})
	s.started.Items = slices.Compact(s.started.Items)
	return nil
}

// referenceName returns the name of the one of references with id, or nothing.
func referenceName(references []NamedReference, id string) string {
	for _, r := range references {
		if r.ID == id {
			return r.Name
		}
	}
	return ""
}
