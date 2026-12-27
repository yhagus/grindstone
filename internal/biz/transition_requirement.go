package biz

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// RequirementKind says what a Requirement asks for.
type RequirementKind string

const (
	// RequiredField is a value in a standard field, whose key is one of standardFields.
	RequiredField RequirementKind = "field"
	// RequiredCustomField is a value in the CustomField with the key.
	RequiredCustomField RequirementKind = "custom_field"
	// RequiredRelationship is a relationship that the work item reads as the key says, one of
	// RelationshipKind.Keys.
	RequiredRelationship RequirementKind = "relationship"
	// RequiredReviewLink is a link that could lead to a review. Nobody opens it.
	RequiredReviewLink RequirementKind = "review_link"
	// ChildrenFinished asks that all sub-items are finished. Unlike the
	// ChildrenPolicy, no setting and no confirmation gets around it.
	ChildrenFinished RequirementKind = "children_finished"
)

var standardFields = []string{"description", "type", "priority", "labels", "assignees", "primary_assignee", "start_date", "due_date"}

// The keys of the other fields that every work item has, in grants of
// ViewWorkItemField and EditWorkItemField. Only the latter names the title, which
// whoever views the item sees, and the list, whose change moves the item.
const (
	reviewLinkField = "review_link"
	titleField      = "title"
	listField       = "list"
)

// maxRequirementName is how many characters the name of a required field can have.
const maxRequirementName = 100

// Requirement is something that a work item needs before it takes a transition.
type Requirement struct {
	ID   string
	Kind RequirementKind
	// Key names the field or the reading of a kind of relationship. It is empty for other kinds.
	Key string
	// Name is what people called a custom field when the requirement was stored, and
	// empty for other kinds.
	Name string
	// Hidden is set for a reader who may not view the field. Kind is RequiredField
	// then, and Key and Name are empty.
	Hidden bool
}

// validate returns InvalidRequirementKey and InvalidRequirementName, joined when both
// hold, unless the key and the name fit the kind. A custom field can lack a name, which
// it gets from defined.
func (r Requirement) validate() error {
	fits := r.Key == ""
	switch r.Kind {
	case RequiredField:
		fits = slices.Contains(standardFields, r.Key)
	case RequiredCustomField, RequiredRelationship:
		fits = fieldTarget.MatchString(r.Key)
	}
	var refused error
	if !fits {
		refused = InvalidRequirementKey
	}
	if r.Name != "" && r.Kind != RequiredCustomField || utf8.RuneCountInString(r.Name) > maxRequirementName {
		refused = errors.Join(refused, InvalidRequirementName)
	}
	return refused
}

// defined returns r with the name of the custom field that it requires, one of fields, and
// InvalidRequirementKey when there is none, nor one of kinds for a relationship. before are
// the requirements that r replaces: one that was stored before the workspace defined these
// stays with its name. A requirement of another kind stays as it is.
func (r Requirement) defined(fields []CustomField, kinds []RelationshipKind, before []Requirement) (Requirement, error) {
	switch r.Kind {
	case RequiredCustomField:
		if i := slices.IndexFunc(fields, func(f CustomField) bool { return f.Key == r.Key }); i >= 0 {
			r.Name = fields[i].Name
			return r, nil
		}
	case RequiredRelationship:
		if slices.Contains(relationshipKeys(kinds), r.Key) {
			return r, nil
		}
	default:
		return r, nil
	}
	if i := slices.IndexFunc(before, func(b Requirement) bool { return b.Kind == r.Kind && b.Key == r.Key }); i >= 0 {
		r.Name = before[i].Name
		return r, nil
	}
	return Requirement{}, InvalidRequirementKey
}

// newRequirement gives a requirement to store a new UUIDv7.
func newRequirement(r Requirement) (Requirement, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Requirement{}, err
	}
	r.ID = id.String()
	return r, nil
}

// String describes r for the audit trail.
func (r Requirement) String() string { return strings.TrimSpace(string(r.Kind) + " " + r.Key) }

// viewTarget returns what a grant of ViewWorkItemField names to show r. shown is true
// when r is about no field, so that everybody may know it.
func (r Requirement) viewTarget() (field string, shown bool) {
	switch r.Kind {
	case RequiredField, RequiredCustomField:
		return r.Key, false
	case RequiredReviewLink:
		return reviewLinkField, false
	default:
		return "", true
	}
}

// readRequirements returns requirements as the user may read them for the resource,
// which is a scope when no work item is concerned. Those who manage workflows see
// everything. s has to hold the scope of the whole workspace.
func (s AccessState) readRequirements(userID string, on Resource, requirements []Requirement) []Requirement {
	views := s.fieldViewer(userID, on, ManageWorkflows)
	read := slices.Clone(requirements)
	for i, r := range read {
		if field, shown := r.viewTarget(); !shown && !views(field) {
			read[i] = Requirement{ID: r.ID, Kind: RequiredField, Hidden: true}
		}
	}
	return read
}

// fieldViewer returns whether the user may know that the resource, which is a scope when
// no work item is concerned, has the field with a key. Those who hold manager in the
// whole workspace may know of every field. s has to hold its scope.
func (s AccessState) fieldViewer(userID string, on Resource, manager string) func(key string) bool {
	if s.Decide(userID, s.WorkspaceID).Allows(manager) {
		return func(string) bool { return true }
	}
	decision := s.DecideOn(userID, on)
	return func(key string) bool { return decision.Permits(Action{Permission: ViewWorkItemField, Target: key}) }
}

// readWorkflow returns wf with its requirements as readRequirements does for the scope.
func (s AccessState) readWorkflow(userID, scopeID string, wf Workflow) Workflow {
	return s.readWorkflowOn(userID, Resource{ID: scopeID, ScopeID: scopeID}, wf)
}

// readWorkflowOn is readWorkflow for any resource.
func (s AccessState) readWorkflowOn(userID string, on Resource, wf Workflow) Workflow {
	wf.Transitions = slices.Clone(wf.Transitions)
	for i, t := range wf.Transitions {
		wf.Transitions[i].Requirements = s.readRequirements(userID, on, t.Requirements)
	}
	return wf
}

// ChildrenPolicy says what a workflow does when a work item is completed while some of
// its sub-items are not finished.
type ChildrenPolicy string

const (
	AllowUnfinished ChildrenPolicy = "allow"
	// WarnUnfinished needs a confirmation. A new workflow starts with it.
	WarnUnfinished  ChildrenPolicy = "warn"
	BlockUnfinished ChildrenPolicy = "block"
)

// TransitionItem is what counts of a work item when it takes a transition.
type TransitionItem struct {
	// Fields and CustomFields hold the values by the key of the field. A blank one
	// counts as none.
	Fields, CustomFields map[string]string
	// Relationships are the keys of the kinds of those that the item has, as it reads them.
	Relationships []string
	ReviewLink    string
	SubItems      []SubItem
}

// SubItem is a sub-item of a TransitionItem.
type SubItem struct {
	Title, StatusID string
	// Effect is that of the category of its status, in whatever workflow that is.
	Effect CategoryEffect
}

// unfinished returns the titles of the sub-items that are neither completed nor
// cancelled.
func (i TransitionItem) unfinished() []string {
	var titles []string
	for _, s := range i.SubItems {
		if s.Effect != EffectCompleted && s.Effect != EffectCancelled {
			titles = append(titles, s.Title)
		}
	}
	return titles
}

// meets reports whether the item has what r asks for. It cannot tell for a hidden r,
// which it does not meet.
func (i TransitionItem) meets(r Requirement) bool {
	if r.Hidden {
		return false
	}
	switch r.Kind {
	case RequiredField:
		return strings.TrimSpace(i.Fields[r.Key]) != ""
	case RequiredCustomField:
		return strings.TrimSpace(i.CustomFields[r.Key]) != ""
	case RequiredRelationship:
		return slices.Contains(i.Relationships, r.Key)
	case RequiredReviewLink:
		return isWebLink(i.ReviewLink)
	case ChildrenFinished:
		return len(i.unfinished()) == 0
	default:
		return false
	}
}
