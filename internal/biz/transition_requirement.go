package biz

import (
	"errors"
	"net/url"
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
	// RequiredCustomField is a value in a field that a team defined.
	RequiredCustomField RequirementKind = "custom_field"
	// RequiredRelationship is a relationship of the kind in relationshipKinds that the
	// key names.
	RequiredRelationship RequirementKind = "relationship"
	// RequiredReviewLink is a link that could lead to a review. Nobody opens it.
	RequiredReviewLink RequirementKind = "review_link"
	// ChildrenFinished asks that all sub-items are finished. Unlike the
	// ChildrenPolicy, no setting and no confirmation gets around it.
	ChildrenFinished RequirementKind = "children_finished"
)

var (
	standardFields    = []string{"description", "type", "priority", "labels", "assignees", "primary_assignee", "start_date", "due_date"}
	relationshipKinds = []string{"blocks", "blocked_by", "relates_to", "duplicates", "duplicated_by", "depends_on", "required_by"}
)

// reviewLinkField names the review link in a grant of ViewWorkItemField.
const reviewLinkField = "review_link"

// maxRequirementName is how many characters the name of a required field can have.
const maxRequirementName = 100

// Requirement is something that a work item needs before it takes a transition.
type Requirement struct {
	ID   string
	Kind RequirementKind
	// Key names the field or the kind of relationship. It is empty for other kinds.
	Key string
	// Name is what people call a custom field, and empty for other kinds.
	Name string
	// Hidden is set for a reader who may not view the field. Kind is RequiredField
	// then, and Key and Name are empty.
	Hidden bool
}

// validate returns InvalidRequirementKey and InvalidRequirementName, joined when both
// hold, unless the key and the name fit the kind.
func (r Requirement) validate() error {
	fits := r.Key == ""
	switch r.Kind {
	case RequiredField:
		fits = slices.Contains(standardFields, r.Key)
	case RequiredCustomField:
		fits = fieldTarget.MatchString(r.Key)
	case RequiredRelationship:
		fits = slices.Contains(relationshipKinds, r.Key)
	}
	var refused error
	if !fits {
		refused = InvalidRequirementKey
	}
	if named := r.Name != ""; named != (r.Kind == RequiredCustomField) || utf8.RuneCountInString(r.Name) > maxRequirementName {
		refused = errors.Join(refused, InvalidRequirementName)
	}
	return refused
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
	if s.Decide(userID, s.WorkspaceID).Allows(ManageWorkflows) {
		return requirements
	}
	decision := s.DecideOn(userID, on)
	read := slices.Clone(requirements)
	for i, r := range read {
		if field, shown := r.viewTarget(); !shown && !decision.Permits(Action{Permission: ViewWorkItemField, Target: field}) {
			read[i] = Requirement{ID: r.ID, Kind: RequiredField, Hidden: true}
		}
	}
	return read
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
	// Relationships are the kinds of those that the item has.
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
		link, err := url.Parse(i.ReviewLink)
		return err == nil && (link.Scheme == "http" || link.Scheme == "https") && link.Hostname() != ""
	case ChildrenFinished:
		return len(i.unfinished()) == 0
	default:
		return false
	}
}
