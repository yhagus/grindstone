package biz

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"

	"github.com/google/uuid"
)

// FieldSource says whose entry decides about a custom field in a list.
type FieldSource string

const (
	FieldOfProject FieldSource = "project"
	FieldOfList    FieldSource = "list"
)

// FieldActivation is what a project or list decides about one custom field.
type FieldActivation struct {
	// ID is another one whenever the entries of the place are replaced, so it stands
	// for everything in the entry.
	ID, FieldID string
	// Enabled is false in a list to go without a field of its project.
	Enabled, Required bool
	// Default is the value that a new work item starts with, as CustomField.value
	// returned it. It can have stopped being valid since.
	Default FieldValue
}

// FieldPlace is a project or list with custom fields.
type FieldPlace struct {
	WorkspaceID, ProjectID string
	// ListID is empty for the project itself.
	ListID string
	// ScopeID is the scope that decides who may do what there.
	ScopeID string
}

// source returns what the entries of the place itself are.
func (p FieldPlace) source() FieldSource {
	if p.ListID == "" {
		return FieldOfProject
	}
	return FieldOfList
}

// ConfiguredField is a custom field with what counts for it at a place.
type ConfiguredField struct {
	Field             CustomField
	Source            FieldSource
	Enabled, Required bool
	// Default is valid at the place, or nil for none.
	Default FieldValue
}

// FieldConfiguration is what counts at a place, as far as its reader may know.
type FieldConfiguration struct {
	// Revision differs after every change of what counts, also of what the reader
	// may not know.
	Revision string
	// Fields are in their order. In a list those of the project come first.
	Fields []ConfiguredField
}

// placedActivations are the entries that count at a place.
type placedActivations struct {
	// project and list are in their order. list is empty for a project.
	project, list []FieldActivation
}

// own returns the entries that the place itself decides.
func (a placedActivations) own(p FieldPlace) []FieldActivation {
	if p.source() == FieldOfList {
		return a.list
	}
	return a.project
}

// effective returns one entry for each field. That of the list wins, also when it
// disables the field, and keeps the place that the project gave it.
func (a placedActivations) effective() []ConfiguredField {
	var fields []ConfiguredField
	add := func(source FieldSource, e FieldActivation) {
		fields = append(fields, ConfiguredField{Field: CustomField{ID: e.FieldID}, Source: source, Enabled: e.Enabled, Required: e.Required, Default: e.Default})
	}
	decided := map[string]bool{}
	for _, e := range a.project {
		source := FieldOfProject
		if i := slices.IndexFunc(a.list, func(own FieldActivation) bool { return own.FieldID == e.FieldID }); i >= 0 {
			source, e = FieldOfList, a.list[i]
		}
		decided[e.FieldID] = true
		add(source, e)
	}
	for _, e := range a.list {
		if !decided[e.FieldID] {
			add(FieldOfList, e)
		}
	}
	return fields
}

// revision returns an opaque digest. It holds only IDs that no reply shows, so nobody
// can find out a hidden default by trying values.
func (a placedActivations) revision() (string, error) {
	var ids []string
	for _, e := range slices.Concat(a.project, a.list) {
		ids = append(ids, e.ID)
	}
	facts, err := json.Marshal(ids)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(facts)
	return hex.EncodeToString(digest[:]), nil
}

// newFieldActivation gives an entry to store a new UUIDv7.
func newFieldActivation(e FieldActivation) (FieldActivation, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return FieldActivation{}, err
	}
	e.ID = id.String()
	return e, nil
}

// fieldActivationReader reads which custom fields count at places.
type fieldActivationReader interface {
	accessReader
	customFieldReader
	// FieldActivations returns the entries of the project in their order, or those of
	// the list alone when listID is not empty.
	FieldActivations(ctx context.Context, workspaceID, projectID, listID string) ([]FieldActivation, error)
}

// placedActivationReader reads what counts at many places at once.
type placedActivationReader interface {
	// FieldActivationsAt returns what the projects and lists with placeIDs decide about the
	// custom fields, by the ID of the place, each in their order.
	FieldActivationsAt(ctx context.Context, workspaceID string, placeIDs, fieldIDs []string) (map[string][]FieldActivation, error)
}

// readActivations returns the entries that count at p.
func readActivations(ctx context.Context, r fieldActivationReader, p FieldPlace) (placedActivations, error) {
	var a placedActivations
	var err error
	if a.project, err = r.FieldActivations(ctx, p.WorkspaceID, p.ProjectID, ""); err != nil {
		return placedActivations{}, err
	}
	if p.ListID != "" {
		if a.list, err = r.FieldActivations(ctx, p.WorkspaceID, p.ProjectID, p.ListID); err != nil {
			return placedActivations{}, err
		}
	}
	return a, nil
}

// readFieldConfiguration returns what counts at p as far as the actor may know. It
// leaves out a default that is no longer valid.
func readFieldConfiguration(ctx context.Context, r fieldActivationReader, actor Actor, p FieldPlace) (FieldConfiguration, error) {
	activations, err := readActivations(ctx, r, p)
	if err != nil {
		return FieldConfiguration{}, err
	}
	known, err := knownFields(ctx, r, actor, p)
	if err != nil {
		return FieldConfiguration{}, err
	}
	var configuration FieldConfiguration
	if configuration.Revision, err = activations.revision(); err != nil {
		return FieldConfiguration{}, err
	}
	configuration.Fields, err = activations.configured(ctx, r, p, known)
	return configuration, err
}

// configuredFields returns what counts at p for fields, which are by ID, as
// placedActivations.configured does.
func configuredFields(ctx context.Context, r fieldActivationReader, p FieldPlace, fields map[string]CustomField) ([]ConfiguredField, error) {
	activations, err := readActivations(ctx, r, p)
	if err != nil {
		return nil, err
	}
	return activations.configured(ctx, r, p, fields)
}

// configured returns what a says at p about those of fields, which are by ID. It leaves out
// a default that is no longer valid.
func (a placedActivations) configured(ctx context.Context, r accessReader, p FieldPlace, fields map[string]CustomField) ([]ConfiguredField, error) {
	references := fieldReferences{users: assignableUsers(r, p)}
	var configured []ConfiguredField
	for _, c := range a.effective() {
		var found bool
		if c.Field, found = fields[c.Field.ID]; !found {
			continue
		}
		var err error
		c.Default, err = c.Field.value(ctx, c.Default, references)
		if errors.Is(err, InvalidFieldValue) {
			c.Default = nil
		} else if err != nil {
			return nil, err
		}
		configured = append(configured, c)
	}
	return configured, nil
}

func fieldsByID(fields []CustomField) map[string]CustomField {
	byID := make(map[string]CustomField, len(fields))
	for _, f := range fields {
		byID[f.ID] = f
	}
	return byID
}

// knownFields returns by ID the custom fields of whose use at p the actor may know:
// those that they may view, and all for whoever defines them.
func knownFields(ctx context.Context, r fieldActivationReader, actor Actor, p FieldPlace) (map[string]CustomField, error) {
	state, err := r.ActorAccess(ctx, actor, p.WorkspaceID, p.ScopeID)
	if err != nil {
		return nil, err
	}
	fields, err := r.CustomFields(ctx, p.WorkspaceID)
	if err != nil {
		return nil, err
	}
	views := state.fieldViewer(actor.UserID, Resource{ID: p.ScopeID, ScopeID: p.ScopeID}, ManageFields)
	return fieldsByID(slices.DeleteFunc(fields, func(f CustomField) bool { return !views(f.Key) })), nil
}

// assignableUsers returns the lookup of fieldReferences for users: each has to be a
// member with an enabled Staff identity who could view a work item at p once it is
// assigned to them. It asks for each user once.
func assignableUsers(r accessReader, p FieldPlace) func(ctx context.Context, ids []string) (bool, error) {
	assignable := map[string]bool{}
	return func(ctx context.Context, ids []string) (bool, error) {
		for _, id := range ids {
			fits, asked := assignable[id]
			if !asked {
				state, err := r.ActorAccess(ctx, Actor{UserID: id, Identity: StaffIdentity}, p.WorkspaceID, p.ScopeID)
				if err != nil && !errors.Is(err, Forbidden) {
					return false, err
				}
				fits = err == nil && state.assignable(id, p.ScopeID)
				assignable[id] = fits
			}
			if !fits {
				return false, nil
			}
		}
		return true, nil
	}
}

// FieldActivationSnapshot reads the custom fields of places and what decides access to
// them at one moment.
type FieldActivationSnapshot interface {
	memberWorkspaceReader
	fieldPlaceReader
}

// fieldPlaceReader also finds the places.
type fieldPlaceReader interface {
	fieldActivationReader
	ProjectReader
	nodeReader
}

// FieldActivationRepo stores which custom fields projects and lists have.
type FieldActivationRepo interface {
	WithFieldActivationSnapshot(context.Context, func(FieldActivationSnapshot) error) error
	WithFieldActivationTransaction(context.Context, func(FieldActivationWriter) error) error
}

// FieldActivationWriter changes entries inside one transaction, with the workspace
// locked.
type FieldActivationWriter interface {
	workspaceLocker
	fieldPlaceReader
	// ReplaceFieldActivations makes entries the only ones of p, in this order.
	ReplaceFieldActivations(ctx context.Context, p FieldPlace, entries []FieldActivation) error
}
