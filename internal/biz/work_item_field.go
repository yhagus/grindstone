package biz

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"reflect"
	"slices"

	"github.com/google/uuid"
)

// ItemReference names a work item to which another one refers, as it is called now.
type ItemReference struct{ ID, Key, Title string }

// ItemFieldValue is what a work item has in one custom field.
type ItemFieldValue struct {
	Field CustomField
	// Value is in the form of itemValue, and never nil.
	Value FieldValue
	// Users and Items are what a value of these types refers to, in the same order.
	Users []NamedReference
	Items []ItemReference
}

// ChangedValues names the custom fields of a work item, by key, in which it has other values
// than the stored ones.
type ChangedValues struct {
	Item WorkItem
	Keys []string
}

// itemValue is value for a work item, where the order of several IDs means nothing. It
// returns them sorted, so that equal values are the same.
func (f CustomField) itemValue(ctx context.Context, raw FieldValue, references fieldReferences) (FieldValue, error) {
	value, err := f.value(ctx, raw, references)
	if ids, several := value.([]string); several {
		value = slices.Sorted(slices.Values(ids))
	}
	return value, err
}

// valueIDs returns the IDs in a result of itemValue for a type that refers to something.
func valueIDs(value FieldValue) []string {
	switch value := value.(type) {
	case string:
		return []string{value}
	case []string:
		return value
	default:
		return nil
	}
}

// historic returns v as FieldChange holds it.
func (v ItemFieldValue) historic() any {
	options := func() []NamedReference {
		var named []NamedReference
		for _, id := range valueIDs(v.Value) {
			o, _ := v.Field.Config.option(id)
			named = append(named, NamedReference{id, o.Name})
		}
		return named
	}
	switch v.Field.Type {
	case SelectField:
		return options()[0]
	case MultiSelectField:
		return options()
	case UserField:
		return v.Users[0]
	case UsersField:
		return v.Users
	case WorkItemsField:
		return v.Items
	default:
		return v.Value
	}
}

// customValue returns what i has in the custom field with key.
func (i WorkItem) customValue(key string) (_ ItemFieldValue, found bool) {
	n := slices.IndexFunc(i.CustomFields, func(v ItemFieldValue) bool { return v.Field.Key == key })
	if n < 0 {
		return ItemFieldValue{}, false
	}
	return i.CustomFields[n], true
}

// customKeys returns the keys of the custom fields in which i has a value.
func (i WorkItem) customKeys() []string {
	keys := make([]string, len(i.CustomFields))
	for n, v := range i.CustomFields {
		keys[n] = v.Field.Key
	}
	return keys
}

// withCustomValue returns i with v as its only value in that field, or without one when
// Value is nil.
func (i WorkItem) withCustomValue(v ItemFieldValue) WorkItem {
	i.CustomFields = slices.DeleteFunc(slices.Clone(i.CustomFields), func(other ItemFieldValue) bool { return other.Field.ID == v.Field.ID })
	if v.Value != nil {
		i.CustomFields = append(i.CustomFields, v)
	}
	return i
}

// customChanges returns the custom fields in which after differs from before, by key.
func customChanges(before, after WorkItem) []FieldChange {
	was, is := map[string]any{}, map[string]any{}
	ids := map[string]string{}
	for _, side := range []struct {
		item   WorkItem
		values map[string]any
	}{{before, was}, {after, is}} {
		for _, v := range side.item.CustomFields {
			side.values[v.Field.Key], ids[v.Field.Key] = v.historic(), v.Field.ID
		}
	}
	var changes []FieldChange
	for _, key := range slices.Sorted(maps.Keys(ids)) {
		if !reflect.DeepEqual(was[key], is[key]) {
			changes = append(changes, FieldChange{Field: key, FieldID: ids[key], Before: was[key], After: is[key]})
		}
	}
	return changes
}

// place returns the list of i as the place of custom fields.
func (i WorkItem) place() FieldPlace {
	return FieldPlace{WorkspaceID: i.WorkspaceID, ProjectID: i.ProjectID, ListID: i.ListID, ScopeID: i.ScopeID}
}

// itemReferenceReader reads work items to which others refer.
type itemReferenceReader interface {
	// ItemReferences returns those of the work items of the workspace with ids that the
	// actor may view, by ID. One in the Trash is not among them.
	ItemReferences(ctx context.Context, actor Actor, workspaceID string, ids []string) ([]ItemReference, error)
}

// placedFields returns the custom fields that count at p, enabled or not, with whatever
// default they have. fields are all of the workspace.
func placedFields(ctx context.Context, r fieldActivationReader, p FieldPlace, fields []CustomField) ([]ConfiguredField, error) {
	activations, err := readActivations(ctx, r, p)
	if err != nil {
		return nil, err
	}
	return activations.defined(fields), nil
}

// defined is effective with the definitions of the custom fields, which are among fields.
func (a placedActivations) defined(fields []CustomField) []ConfiguredField {
	byID, placed := fieldsByID(fields), a.effective()
	for i := range placed {
		placed[i].Field = byID[placed[i].Field.ID]
	}
	return placed
}

// referredItems returns the IDs of the work items to which the parent and the custom fields
// of i refer.
func (i WorkItem) referredItems() []string {
	referred := named(i.Parent.ID)
	for _, v := range i.CustomFields {
		for _, item := range v.Items {
			referred = append(referred, item.ID)
		}
	}
	return referred
}

// fieldKeyed returns the one of fields with key.
func fieldKeyed(fields []ConfiguredField, key string) (_ ConfiguredField, found bool) {
	i := slices.IndexFunc(fields, func(c ConfiguredField) bool { return c.Field.Key == key })
	if i < 0 {
		return ConfiguredField{}, false
	}
	return fields[i], true
}

// anything lets a value refer to whatever it likes, for a caller that decides about that
// later.
var anything = fieldReferences{
	users: func(context.Context, []string) (bool, error) { return true, nil },
	items: func(context.Context, []string) (bool, error) { return true, nil },
}

// customNamed returns the custom fields that v names, by key, compared with those of i as
// the actor sees it. fields are those that the list can have. Any other field differs.
func (v WorkItemValues) customNamed(ctx context.Context, fields []CustomField, i WorkItem) ([]namedField, error) {
	var named []namedField
	for _, key := range slices.Sorted(maps.Keys(v.CustomFields)) {
		at := slices.IndexFunc(fields, func(f CustomField) bool { return f.Key == key })
		differs := true
		if at >= 0 {
			present, _ := i.customValue(key)
			references := anything
			references.kept = valueIDs(present.Value)
			value, err := fields[at].itemValue(ctx, v.CustomFields[key], references)
			if err != nil && !errors.Is(err, InvalidFieldValue) {
				return nil, err
			}
			differs = err != nil || !reflect.DeepEqual(value, present.Value)
		}
		named = append(named, namedField{key, differs})
	}
	return named, nil
}

// itemFieldEditor gives a work item in a list values in custom fields.
type itemFieldEditor struct {
	reader itemValuesReader
	actor  Actor
	// fields are what counts in the list.
	fields []ConfiguredField
	// views reports whether the actor may view the field with a key, and hides whether they
	// may not view the work item with an ID.
	views func(key string) bool
	hides func(id string) bool
	// keptAssigneeIDs may stay assigned in any case, because the actor did not name them.
	keptAssigneeIDs []string
	// isNew is set for a creation, which has to fill in every required field. A work item
	// that lacks one already can do without.
	isNew bool
	// isWritten is set when the work item gets the values now, so that everything to which the
	// description refers has to be there. A draft, a form or a template only holds the text.
	isWritten bool
	// losesReferences is NewWorkItem.losesReferences.
	losesReferences bool
}

// newItemFieldEditor returns the editor for a work item in which nothing is hidden from the
// actor. Set views and hides where something can be.
func newItemFieldEditor(r itemValuesReader, actor Actor, fields []ConfiguredField) itemFieldEditor {
	return itemFieldEditor{reader: r, actor: actor, fields: fields, views: func(string) bool { return true }, hides: func(string) bool { return false }}
}

// fill returns i with values in the custom fields with keys. What i has already may stay in a
// field that the actor may view, also when it could not be chosen any more, and a work item that the actor may not view
// stays in any case. fill returns RefusedValues for the values that the fields cannot hold
// and for a required field without one. It does not name a required field that the actor may
// not view.
func (e itemFieldEditor) fill(ctx context.Context, i WorkItem, values map[string]FieldValue, keys []string) (WorkItem, error) {
	refused := RefusedValues{}
	require := func(key string) {
		if !e.views(key) {
			key = ""
		}
		refused[key] = FieldValueRequired
	}
	for _, key := range keys {
		c, found := fieldKeyed(e.fields, key)
		present, _ := i.customValue(key)
		if !found && present.Value != nil && e.views(key) {
			c, found = ConfiguredField{Field: present.Field}, true
		}
		if !found {
			refused[key] = InvalidFieldValue
			continue
		}
		next, err := e.valued(ctx, i, c.Field, present, values[key])
		if err != nil && !errors.Is(err, InvalidFieldValue) {
			return WorkItem{}, err
		}
		switch {
		case err != nil || next.Value != nil && !c.Enabled:
			refused[key] = InvalidFieldValue
		case next.Value == nil && c.Enabled && c.Required:
			require(key)
		default:
			i = i.withCustomValue(next)
		}
	}
	for _, c := range e.fields {
		_, filled := i.customValue(c.Field.Key)
		if _, named := refused[c.Field.Key]; e.isNew && c.Enabled && c.Required && !filled && !named {
			require(c.Field.Key)
		}
	}
	if len(refused) > 0 {
		return i, refused
	}
	return i, nil
}

// valued returns raw as the value of i in f instead of present. It returns
// InvalidFieldValue as CustomField.value does.
func (e itemFieldEditor) valued(ctx context.Context, i WorkItem, f CustomField, present ItemFieldValue, raw FieldValue) (ItemFieldValue, error) {
	var had []string
	if e.views(f.Key) {
		had = valueIDs(present.Value)
	}
	assignable := assignableUsers(e.reader, i.place())
	var items []ItemReference
	value, err := f.itemValue(ctx, raw, fieldReferences{
		users: func(ctx context.Context, ids []string) (bool, error) {
			return assignable(ctx, slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(had, id) }))
		},
		items: func(ctx context.Context, ids []string) (_ bool, err error) {
			items, err = e.reader.ItemReferences(ctx, e.actor, i.WorkspaceID, ids)
			return len(items) == len(ids), err
		},
		kept: had,
	})
	if err != nil {
		return ItemFieldValue{}, err
	}
	next := ItemFieldValue{Field: f, Value: value}
	switch f.Type {
	case UserField, UsersField:
		if value != nil {
			next.Users, err = e.reader.MemberNames(ctx, i.WorkspaceID, valueIDs(value))
		}
		slices.SortFunc(next.Users, func(a, b NamedReference) int { return cmp.Compare(a.ID, b.ID) })
	case WorkItemsField:
		for _, item := range present.Items {
			if e.hides(item.ID) {
				items = append(items, item)
			}
		}
		next.setItems(items)
	}
	return next, err
}

// setItems makes items what v refers to.
func (v *ItemFieldValue) setItems(items []ItemReference) {
	v.Items = slices.SortedFunc(slices.Values(items), func(a, b ItemReference) int { return cmp.Compare(a.ID, b.ID) })
	v.Value = nil
	if len(items) > 0 {
		ids := make([]string, len(items))
		for n, item := range v.Items {
			ids[n] = item.ID
		}
		v.Value = ids
	}
}

// seen returns i without the work items in its custom fields that hides names.
func (i WorkItem) seen(hides func(id string) bool) WorkItem {
	for _, v := range i.CustomFields {
		if slices.ContainsFunc(v.Items, func(r ItemReference) bool { return hides(r.ID) }) {
			v.setItems(slices.DeleteFunc(slices.Clone(v.Items), func(r ItemReference) bool { return hides(r.ID) }))
			i = i.withCustomValue(v)
		}
	}
	return i
}

// hiddenItems returns a function that reports which of the work items with ids the actor
// may not view.
func hiddenItems(ctx context.Context, r itemReferenceReader, actor Actor, workspaceID string, ids []string) (func(id string) bool, error) {
	visible := map[string]bool{}
	if len(ids) > 0 {
		found, err := r.ItemReferences(ctx, actor, workspaceID, canonicalIDs(ids))
		if err != nil {
			return nil, err
		}
		for _, item := range found {
			visible[item.ID] = true
		}
	}
	return func(id string) bool { return !visible[id] }, nil
}

// itemIDsIn returns the IDs of the work items to which a stored value of a FieldChange
// refers.
func itemIDsIn(value any) []string {
	var ids []string
	entries, several := value.([]any)
	if !several {
		entries = []any{value, linkedItem(value)}
	}
	for _, entry := range entries {
		if id := referredItem(entry); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// linkedItem returns the part of a stored LinkReference that describes the work item, and
// nil for any other value.
func linkedItem(value any) any {
	link, _ := value.(map[string]any)
	return link["item"]
}

// referredItem returns the ID of the work item that entry, a part of a stored value,
// describes, or nothing. Only work items have a key there.
func referredItem(entry any) string {
	object, _ := entry.(map[string]any)
	if _, isItem := object["key"]; !isItem {
		return ""
	}
	id, _ := object["id"].(string)
	return id
}

// withoutItems returns a stored value of a FieldChange that tells of each work item that
// hides names only that it is there.
func withoutItems(value any, hides func(id string) bool) any {
	if id := referredItem(value); id != "" && hides(id) {
		return map[string]any{"isHidden": true}
	}
	if id := referredItem(linkedItem(value)); id != "" && hides(id) {
		shown := maps.Clone(value.(map[string]any))
		shown["item"] = map[string]any{"isHidden": true}
		return shown
	}
	entries, several := value.([]any)
	if !several {
		return value
	}
	shown := slices.Clone(entries)
	for n, entry := range shown {
		if id := referredItem(entry); id != "" && hides(id) {
			shown[n] = map[string]any{"isHidden": true}
		}
	}
	return shown
}

// namedIDs returns every UUID in the values, whatever it names. requireBounded limits them.
func namedIDs(values map[string]FieldValue) []string {
	var ids []string
	add := func(entry any) {
		if text, isText := entry.(string); isText && len(text) == 36 && uuid.Validate(text) == nil {
			id, _ := canonicalID(text)
			ids = append(ids, id)
		}
	}
	for _, value := range values {
		if entries, several := value.([]any); several {
			for _, entry := range entries {
				add(entry)
			}
		} else {
			add(value)
		}
	}
	return ids
}
