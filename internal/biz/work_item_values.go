package biz

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// WorkItemValues are what somebody names for the fields of a work item. Nil leaves a field
// out, and an empty text or list is no value.
type WorkItemValues struct {
	Title, TypeID, PriorityID, Description *string
	// EstimateID is a value of the scale of the project.
	EstimateID            *string
	LabelIDs, AssigneeIDs *[]string
	// PrimaryAssigneeID has to be one of the assignees.
	PrimaryAssigneeID *string
	// StartDate and DueDate are written as YYYY-MM-DD.
	StartDate, DueDate, ReviewLink *string
	// CustomFields are values by the key of a custom field, as encoding/json reads them. One
	// that is none takes the present value away.
	CustomFields map[string]FieldValue
}

// maxItemReferences is how many labels, and how many assignees, a work item can have.
const maxItemReferences = 50

// canonical returns v with its IDs as PostgreSQL writes them.
func (v WorkItemValues) canonical() WorkItemValues {
	v.TypeID, v.PriorityID, v.PrimaryAssigneeID, v.EstimateID = lowered(v.TypeID), lowered(v.PriorityID), lowered(v.PrimaryAssigneeID), lowered(v.EstimateID)
	for _, ids := range []**[]string{&v.LabelIDs, &v.AssigneeIDs} {
		if *ids != nil {
			sorted := canonicalIDs(**ids)
			*ids = &sorted
		}
	}
	return v
}

// people returns the IDs of the users that v names. Any ID in a custom field can be that of
// a user.
func (v WorkItemValues) people() []string {
	var primary string
	var assignees []string
	replace(&primary, v.PrimaryAssigneeID)
	replace(&assignees, v.AssigneeIDs)
	return slices.Concat(named(primary), assignees, namedIDs(v.CustomFields))
}

// namedField is a field that a WorkItemValues names.
type namedField struct {
	key string
	// differs is false when the work item has the value already.
	differs bool
}

// standardNamed returns the fields that v names, except custom ones, in their order,
// compared with those of i. v is canonical.
func (v WorkItemValues) standardNamed(i WorkItem) []namedField {
	var fields []namedField
	text := func(key string, value *string, present string) {
		if value != nil {
			fields = append(fields, namedField{key, *value != present})
		}
	}
	ids := func(key string, value *[]string, present []string) {
		if value != nil {
			fields = append(fields, namedField{key, !slices.Equal(*value, canonicalIDs(present))})
		}
	}
	text(titleField, v.Title, i.Title)
	text(DescriptionField, v.Description, i.Description)
	text(TypeItemField, v.TypeID, i.Type.ID)
	text(PriorityItemField, v.PriorityID, i.Priority.ID)
	text(EstimateField, v.EstimateID, i.Estimate.ID)
	ids(LabelsField, v.LabelIDs, referenceIDs(i.Labels))
	ids(AssigneesField, v.AssigneeIDs, referenceIDs(i.assigned()))
	text(PrimaryField, v.PrimaryAssigneeID, i.primary().ID)
	text(StartDateField, v.StartDate, i.StartDate)
	text(DueDateField, v.DueDate, i.DueDate)
	text(ReviewLinkItemField, v.ReviewLink, i.ReviewLink)
	return fields
}

// itemPlace is a list with its project.
type itemPlace struct {
	list    Node
	project Project
}

// findItemPlace returns the list with id, or NotFound. It does not ask whether anybody may
// see it.
func findItemPlace(ctx context.Context, r fieldPlaceReader, workspaceID, id string) (itemPlace, error) {
	list, err := r.Node(ctx, workspaceID, ListNode, id)
	if err != nil {
		return itemPlace{}, err
	}
	project, err := r.Project(ctx, workspaceID, list.ProjectID)
	return itemPlace{list, project}, err
}

// fields returns the list as the place of custom fields.
func (p itemPlace) fields() FieldPlace {
	return FieldPlace{WorkspaceID: p.list.WorkspaceID, ProjectID: p.list.ProjectID, ListID: p.list.ID, ScopeID: p.list.ScopeID()}
}

// itemValuesReader reads what decides whether a work item can have some values.
type itemValuesReader interface {
	accessReader
	textReferenceReader
	itemReferenceReader
	// MemberNames returns those of the users with ids who are members of the workspace,
	// by name.
	MemberNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error)
}

// valued returns i, at p, with the values of v, which is canonical, those in the
// custom fields with keys included. settings
// are those of the project. What i has already may stay, also when it could not be chosen
// any more, but only in a field that the actor may view: for anybody else the answer would
// tell whether it is there. valued returns every failure about v joined: UnavailableType, UnknownPriority,
// UnknownEstimate, UnknownLabel, ItemLabelLimit, AssigneeIneligible, UnassignedPrimary, AssigneeLimit, InvalidStartDate, InvalidDueDate,
// InvalidReviewLink, what itemFieldEditor.fill does and, for a work item that is written,
// RefusedReferences.
func (v WorkItemValues) valued(ctx context.Context, custom itemFieldEditor, p FieldPlace, settings WorkItemSettings, i WorkItem, keys []string) (WorkItem, error) {
	var refused error
	var formerText string
	if custom.views(DescriptionField) {
		formerText = i.Description
	}
	replace(&i.Title, v.Title)
	replace(&i.Description, v.Description)
	replace(&i.ReviewLink, v.ReviewLink)
	if v.ReviewLink != nil && i.ReviewLink != "" && !isWebLink(i.ReviewLink) {
		refused = errors.Join(refused, InvalidReviewLink)
	}
	if v.TypeID != nil && (*v.TypeID != i.Type.ID || !custom.views(TypeItemField)) {
		chosen, found := choiceWithID(settings.offeredTypes(), *v.TypeID)
		if !found {
			refused = errors.Join(refused, UnavailableType)
		}
		i.Type = NamedReference{chosen.ID, chosen.Name}
	}
	if v.PriorityID != nil && *v.PriorityID != i.Priority.ID {
		chosen, found := choiceWithID(settings.Priorities, *v.PriorityID)
		if !found && *v.PriorityID != "" {
			refused = errors.Join(refused, UnknownPriority)
		}
		i.Priority = NamedReference{chosen.ID, chosen.Name}
	}
	if v.EstimateID != nil && *v.EstimateID != i.Estimate.ID {
		chosen, found := settings.Scale.value(*v.EstimateID)
		if !found && *v.EstimateID != "" {
			refused = errors.Join(refused, UnknownEstimate)
		}
		i.Estimate = NamedReference{chosen.ID, chosen.Label}
	}
	if v.AssigneeIDs != nil && len(*v.AssigneeIDs) > max(maxItemReferences, len(i.Assignees)) {
		refused = errors.Join(refused, AssigneeLimit)
	}
	if v.LabelIDs != nil {
		if len(*v.LabelIDs) > max(maxItemReferences, len(i.Labels)) {
			refused = errors.Join(refused, ItemLabelLimit)
		}
		i.Labels = nil
		for _, l := range settings.Labels {
			if slices.Contains(*v.LabelIDs, l.ID) {
				i.Labels = append(i.Labels, NamedReference{l.ID, l.Name})
			}
		}
		if len(i.Labels) != len(*v.LabelIDs) {
			refused = errors.Join(refused, UnknownLabel)
		}
	}
	refused = errors.Join(refused, v.schedule(&i))
	err := v.assign(ctx, custom, p, &i)
	if err != nil && !errors.Is(err, AssigneeIneligible) && !errors.Is(err, UnassignedPrimary) {
		return WorkItem{}, err
	}
	refused = errors.Join(refused, err)
	i, err = custom.fill(ctx, i, v.CustomFields, keys)
	if _, invalid := errors.AsType[RefusedValues](err); err != nil && !invalid {
		return WorkItem{}, err
	}
	refused = errors.Join(refused, err)
	if !custom.isWritten || v.Description == nil {
		return i, refused
	}
	// An assignment in the same change can let somebody view i.
	if custom.losesReferences {
		if i.Description, err = withoutLostReferences(ctx, custom.reader, i); err != nil {
			return WorkItem{}, err
		}
	}
	err = addedReferences(formerText, i.Description).require(ctx, custom.reader, i, DescriptionField)
	if err != nil && !refusesReferences(err) {
		return WorkItem{}, err
	}
	return i, errors.Join(refused, err)
}

// schedule gives i the dates of v.
func (v WorkItemValues) schedule(i *WorkItem) error {
	if v.StartDate == nil && v.DueDate == nil {
		return nil
	}
	replace(&i.StartDate, v.StartDate)
	replace(&i.DueDate, v.DueDate)
	return requireDates(i.StartDate, i.DueDate)
}

// requireDates returns InvalidStartDate, InvalidDueDate or both joined unless each of the two is
// empty or a date, and the due date is not before the start.
func requireDates(start, due string) error {
	var refused error
	if !isDate(start) {
		refused = InvalidStartDate
	}
	if !isDate(due) {
		refused = errors.Join(refused, InvalidDueDate)
	}
	// Dates in this form have the order of their texts.
	if refused == nil && start != "" && due != "" && due < start {
		return InvalidDueDate
	}
	return refused
}

// isDate reports whether text is empty or a date written as YYYY-MM-DD.
func isDate(text string) bool {
	date, err := time.Parse(time.DateOnly, text)
	return text == "" || err == nil && datable(date)
}

// assign gives i the assignees of v. Only those who are new have to be assignable, or all when
// the actor names them without a view of the present ones.
func (v WorkItemValues) assign(ctx context.Context, custom itemFieldEditor, p FieldPlace, i *WorkItem) error {
	if v.AssigneeIDs == nil && v.PrimaryAssigneeID == nil {
		return nil
	}
	ids, primary := referenceIDs(i.assigned()), i.primary().ID
	present := custom.keptAssigneeIDs
	if v.AssigneeIDs == nil || custom.views(AssigneesField) {
		present = slices.Clone(ids)
	}
	replace(&ids, v.AssigneeIDs)
	replace(&primary, v.PrimaryAssigneeID)
	added := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(present, id) })
	fits, err := assignableUsers(custom.reader, p)(ctx, added)
	if err != nil {
		return err
	}
	if !fits {
		return AssigneeIneligible
	}
	members, err := custom.reader.MemberNames(ctx, p.WorkspaceID, ids)
	if err != nil {
		return err
	}
	i.Assignees = nil
	for _, m := range members {
		i.Assignees = append(i.Assignees, Assignee{m, m.ID == primary})
	}
	if i.primary().ID != primary {
		return UnassignedPrimary
	}
	return nil
}

// offeredTypes returns the types that a new work item of the project can have.
func (s WorkItemSettings) offeredTypes() []WorkItemChoice {
	return slices.DeleteFunc(slices.Clone(s.Types), func(c WorkItemChoice) bool { return !s.Selection.Offers(c.ID) })
}

func choiceWithID(choices []WorkItemChoice, id string) (_ WorkItemChoice, found bool) {
	i := slices.IndexFunc(choices, func(c WorkItemChoice) bool { return c.ID == id })
	if i < 0 {
		return WorkItemChoice{}, false
	}
	return choices[i], true
}

// RefusedValues is what is wrong with the custom fields of a work item, by their keys. The
// empty key stands for fields that the actor may not view.
type RefusedValues map[string]Failure

func (e RefusedValues) Error() string {
	refused := make([]string, 0, len(e))
	for _, key := range slices.Sorted(maps.Keys(e)) {
		refused = append(refused, fmt.Sprintf("%s: %s", cmp.Or(key, "a hidden field"), e[key]))
	}
	return strings.Join(refused, "; ")
}
