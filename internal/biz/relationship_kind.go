package biz

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// RelationshipDirection says from which end somebody reads a Relationship.
type RelationshipDirection string

const (
	// Outward is where the relationship starts. Both ends of one that is not directional
	// count as that.
	Outward RelationshipDirection = "outward"
	Inward  RelationshipDirection = "inward"
)

// RelationshipKind is a meaning that links between work items of a workspace can have,
// such as Blocks. Its names confer nothing.
type RelationshipKind struct {
	ID, WorkspaceID string
	// Name is what the work item reads where the relationship starts, and InverseName what
	// the other one reads. InverseName is empty unless Directional is set, because both read
	// the Name then.
	Name, InverseName string
	// Directional never changes.
	Directional bool
	// OutwardKey and InwardKey name the two readings in a Requirement, whatever they are
	// called. They never change, and InwardKey is empty like InverseName.
	OutwardKey, InwardKey string
	CreatedAt             time.Time
	// UpdatedAt is later after every change of the kind.
	UpdatedAt time.Time
}

// maxRelationshipKinds is how many a workspace can have.
const maxRelationshipKinds = 50

// reading returns the key and the name of k from that end.
func (k RelationshipKind) reading(d RelationshipDirection) (key, name string) {
	if d == Inward {
		return k.InwardKey, k.InverseName
	}
	return k.OutwardKey, k.Name
}

func (k RelationshipKind) names() []string {
	if k.Directional {
		return []string{k.Name, k.InverseName}
	}
	return []string{k.Name}
}

// Keys returns those that a Requirement can name.
func (k RelationshipKind) Keys() []string {
	if k.Directional {
		return []string{k.OutwardKey, k.InwardKey}
	}
	return []string{k.OutwardKey}
}

// requireNames returns InvalidInverseName unless k has a second name exactly when it is
// directional, and RelationshipKindNameTaken when another one of kinds has one of its names
// in either direction. People could not tell the two apart.
func (k RelationshipKind) requireNames(kinds []RelationshipKind) error {
	if k.Directional != (k.InverseName != "") || k.InverseName == k.Name {
		return InvalidInverseName
	}
	for _, other := range kinds {
		if other.ID != k.ID && slices.ContainsFunc(other.names(), func(name string) bool { return slices.Contains(k.names(), name) }) {
			return RelationshipKindNameTaken
		}
	}
	return nil
}

// newRelationshipKind gives a kind to store a new UUIDv7 and, unless it is a seeded one
// with its own, keys that follow from it.
func newRelationshipKind(k RelationshipKind) (RelationshipKind, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return RelationshipKind{}, err
	}
	k.ID = id.String()
	if k.OutwardKey == "" {
		k.OutwardKey = "kind_" + strings.ReplaceAll(k.ID, "-", "")
		if k.Directional {
			k.InwardKey = k.OutwardKey + "_inverse"
		}
	}
	return k, nil
}

// relationshipKeys returns those that requirements can name in a workspace with kinds.
func relationshipKeys(kinds []RelationshipKind) []string {
	var keys []string
	for _, k := range kinds {
		keys = append(keys, k.Keys()...)
	}
	return keys
}

// relationshipKindReader reads the kinds of a workspace.
type relationshipKindReader interface {
	// RelationshipKinds returns all kinds of the workspace, the oldest first.
	RelationshipKinds(ctx context.Context, workspaceID string) ([]RelationshipKind, error)
}

// relationshipKindSeeder stores the kinds that a workspace starts with.
type relationshipKindSeeder interface {
	relationshipKindReader
	// InsertRelationshipKind stores k in its workspace, where no other one has its names.
	InsertRelationshipKind(ctx context.Context, k RelationshipKind) error
}

// seedRelationshipKinds adds the starting kinds to the workspace, which is locked or new.
// Transitions can require their keys already, so none is left out: when somebody was faster
// with a name, the seeded one gets a number.
func seedRelationshipKinds(ctx context.Context, w relationshipKindSeeder, workspaceID string) error {
	existing, err := w.RelationshipKinds(ctx, workspaceID)
	if err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, k := range existing {
		for _, name := range k.names() {
			taken[name] = true
		}
	}
	free := func(name string) string {
		numbered := name
		for n := 2; taken[numbered]; n++ {
			numbered = fmt.Sprintf("%s %d", name, n)
		}
		return numbered
	}
	for _, k := range []RelationshipKind{
		{Name: "Blocks", InverseName: "Blocked by", Directional: true, OutwardKey: "blocks", InwardKey: "blocked_by"},
		{Name: "Relates to", OutwardKey: "relates_to"},
		{Name: "Duplicates", InverseName: "Duplicated by", Directional: true, OutwardKey: "duplicates", InwardKey: "duplicated_by"},
		{Name: "Depends on", InverseName: "Required by", Directional: true, OutwardKey: "depends_on", InwardKey: "required_by"},
	} {
		k.WorkspaceID, k.Name, k.InverseName = workspaceID, free(k.Name), free(k.InverseName)
		if k, err = newRelationshipKind(k); err != nil {
			return err
		}
		if err := w.InsertRelationshipKind(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

// RelationshipKindRepo stores the kinds of relationships of workspaces.
type RelationshipKindRepo interface {
	memberWorkspaceReader
	relationshipKindReader
	WithRelationshipKindTransaction(context.Context, func(RelationshipKindWriter) error) error
}

// RelationshipKindWriter changes kinds inside one transaction, with the workspace locked.
type RelationshipKindWriter interface {
	workspaceLocker
	relationshipKindSeeder
	// RelationshipKind returns the kind with id of the workspace, or NotFound.
	RelationshipKind(ctx context.Context, workspaceID, id string) (RelationshipKind, error)
	// RenameRelationshipKind stores the names of k, which no other one has, and makes
	// UpdatedAt later.
	RenameRelationshipKind(ctx context.Context, k RelationshipKind) error
	// IsRelationshipKindUsed reports whether a relationship, also of a work item in the
	// Trash, has the kind or a transition of any workflow requires one of its keys.
	IsRelationshipKindUsed(ctx context.Context, k RelationshipKind) (bool, error)
	// DeleteRelationshipKind removes a kind that nothing uses.
	DeleteRelationshipKind(ctx context.Context, k RelationshipKind) error
}
