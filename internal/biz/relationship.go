package biz

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// Relationship is a link between two work items of a workspace. It says nothing about
// where they are and gives nobody access.
type Relationship struct {
	ID   string
	Kind RelationshipKind
	// FromID is the work item that reads the Name of the kind, and ToID the other one. When
	// the kind is not directional, FromID is the lower of the two.
	FromID, ToID string
}

// maxRelationships is how many a work item can have before it takes no more.
const maxRelationships = 200

// relate returns the link of the kind that the work item with itemID reads from that end,
// without an ID.
func (k RelationshipKind) relate(itemID string, d RelationshipDirection, otherID string) Relationship {
	r := Relationship{Kind: k, FromID: itemID, ToID: otherID}
	if k.Directional && d == Inward || !k.Directional && otherID < itemID {
		r.FromID, r.ToID = otherID, itemID
	}
	return r
}

// direction returns the end at which the work item with itemID, one of the two, is.
func (r Relationship) direction(itemID string) RelationshipDirection {
	if r.Kind.Directional && r.ToID == itemID {
		return Inward
	}
	return Outward
}

// other returns the ID of the work item at the other end of the one with itemID. found is
// false when that is at neither.
func (r Relationship) other(itemID string) (id string, found bool) {
	switch itemID {
	case r.FromID:
		return r.ToID, true
	case r.ToID:
		return r.FromID, true
	default:
		return "", false
	}
}

func (r Relationship) sameAs(other Relationship) bool {
	return r.Kind.ID == other.Kind.ID && r.FromID == other.FromID && r.ToID == other.ToID
}

// readKeys returns the keys that the work item with itemID reads in its relationships.
func readKeys(relationships []Relationship, itemID string) []string {
	keys := make([]string, len(relationships))
	for i, r := range relationships {
		keys[i], _ = r.Kind.reading(r.direction(itemID))
	}
	return keys
}

// LinkReference describes a Relationship in a FieldChange: what the reader's work item
// calls it, and the other one.
type LinkReference struct {
	// Kind has the ID of the kind and the name in the direction that counts.
	Kind NamedReference
	Item ItemReference
}

// reference returns r as the history of the work item with itemID tells it, when i is the
// other one.
func (r Relationship) reference(itemID string, i WorkItem) LinkReference {
	_, name := r.Kind.reading(r.direction(itemID))
	return LinkReference{Kind: NamedReference{r.Kind.ID, name}, Item: i.reference()}
}

// RelationshipField is the only field in an entry of the kinds ItemLinked and ItemUnlinked.
// No grant is about it.
const RelationshipField = "relationship"

// relationshipReader reads what links work items.
type relationshipReader interface {
	// Relationships returns those of the work item in the order of their kinds, outward
	// before inward, and the oldest first. It leaves out those with a work item in the Trash.
	Relationships(ctx context.Context, workspaceID, itemID string) ([]Relationship, error)
	// WorkItems returns those with ids of the workspace, in any order and without custom
	// fields. One in the Trash is not among them. It does not ask whether the caller may see
	// them.
	WorkItems(ctx context.Context, workspaceID string, ids []string) ([]WorkItem, error)
}

// relationshipWriter changes the links of work items.
type relationshipWriter interface {
	relationshipReader
	relationshipKindReader
	// Relationship returns the one with id of the workspace, or NotFound.
	Relationship(ctx context.Context, workspaceID, id string) (Relationship, error)
	// InsertRelationship stores r, which is not there yet.
	InsertRelationship(ctx context.Context, workspaceID string, r Relationship) error
	DeleteRelationship(ctx context.Context, workspaceID, id string) error
	// TouchWorkItems makes UpdatedAt of the work items later. Call it with the users locked
	// whom PeopleAround returns for all but one of them: the deletion of a user can only block
	// it when it changes two.
	TouchWorkItems(ctx context.Context, workspaceID string, ids ...string) error
}

// ItemRelationships are the links of a work item as one user reads them.
type ItemRelationships struct {
	// Editable reports whether the user may edit those of the work item. A link needs the
	// right at both ends.
	Editable bool
	Groups   []RelationshipGroup
}

// RelationshipGroup holds the links of one kind that a work item reads from the same end.
type RelationshipGroup struct {
	Direction RelationshipDirection
	// Key and Name are those that the kind has from there.
	KindID, Key, Name string
	Links             []LinkedWorkItem
	// Hidden is how many more there are with work items that the user may not view.
	Hidden int
}

// LinkedWorkItem is a link with the work item at its other end.
type LinkedWorkItem struct {
	ID string
	// Key is what the kind is called in requirements from the end that is read.
	Key  string
	Item WorkItem
	// Removable reports whether the user may edit the relationships at both ends.
	Removable bool
}

// Relationships returns the links of the work item with id. Of work items that the actor may
// not view it only tells the number.
func (uc WorkItemUsecase) Relationships(ctx context.Context, actor Actor, workspaceID, id string) (read ItemRelationships, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		i, err := r.WorkItem(ctx, workspace.ID, id)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		rights := state.DecideOn(actor.UserID, i.resource())
		if !rights.Allows(ViewWorkItem) {
			return NotFound
		}
		relationships, err := r.Relationships(ctx, workspace.ID, i.ID)
		if err != nil {
			return err
		}
		ids := make([]string, len(relationships))
		for n, link := range relationships {
			ids[n], _ = link.other(i.ID)
		}
		found, err := r.WorkItems(ctx, workspace.ID, ids)
		if err != nil {
			return err
		}
		items := make(map[string]WorkItem, len(found))
		for _, other := range found {
			items[other.ID] = other
		}
		read.Editable = rights.Allows(EditItemRelationships)
		for n, link := range relationships {
			direction := link.direction(i.ID)
			if last := len(read.Groups) - 1; last < 0 || read.Groups[last].KindID != link.Kind.ID || read.Groups[last].Direction != direction {
				key, name := link.Kind.reading(direction)
				read.Groups = append(read.Groups, RelationshipGroup{Direction: direction, KindID: link.Kind.ID, Key: key, Name: name})
			}
			group, other := &read.Groups[len(read.Groups)-1], items[ids[n]]
			there := state.DecideOn(actor.UserID, other.resource())
			if !there.Allows(ViewWorkItem) {
				group.Hidden++
				continue
			}
			group.Links = append(group.Links, LinkedWorkItem{ID: link.ID, Key: group.Key, Item: other, Removable: read.Editable && there.Allows(EditItemRelationships)})
		}
		return nil
	})
	if err != nil {
		return ItemRelationships{}, err
	}
	return read, nil
}

// ItemLink is a directional Relationship as somebody finds it who may view both work items.
type ItemLink struct {
	ID, KindID string
	// FromID is the work item that reads the Name of the kind, and ToID the other one.
	FromID, ToID string
	// Removable reports whether the user may edit the relationships at both ends.
	Removable bool
}

// itemLinkReader finds links for a viewer.
type itemLinkReader interface {
	// VisibleLinks returns the directional links with at least one of ids at an end, as far
	// as the actor may view the work items at both, each once and the oldest first. It leaves
	// out those with a work item in the Trash.
	VisibleLinks(ctx context.Context, actor Actor, workspaceID string, ids []string) ([]ItemLink, error)
}

// Links returns the directional links that the work items with ids have with any other one of
// the workspace, the oldest first. It says nothing about an ID that is not there or that the
// actor may not view, nor about a link with such a work item.
func (uc WorkItemUsecase) Links(ctx context.Context, actor Actor, workspaceID string, ids []string) (links []ItemLink, err error) {
	err = uc.Repo.WithWorkItemSnapshot(ctx, func(r WorkItemSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		links, err = r.VisibleLinks(ctx, actor, workspace.ID, canonicalIDs(ids))
		return err
	})
	if err != nil {
		return nil, err
	}
	return links, nil
}

// NewRelationship describes a link of a work item to create.
type NewRelationship struct {
	KindID string
	// Direction is the end at which the work item itself is.
	Direction RelationshipDirection
	// ItemID is the work item at the other end.
	ItemID string
}

// Link connects the work item with id to another one of the workspace as n says. The history
// of both gets an entry. The actor needs EditItemRelationships on both and has to view the
// other one, but not the first, see ReachedWorkItem.Viewable. Link returns, in this order, NotFound and Forbidden about the work item with id,
// UnavailableLinkedItem for another one that the actor may not view, Forbidden there,
// ProjectArchived and WorkItemArchived for either, UnknownRelationshipKind, RelationshipExists and
// RelationshipLimit.
func (uc WorkItemUsecase) Link(ctx context.Context, actor Actor, workspaceID, id string, n NewRelationship) (_ LinkedWorkItem, err error) {
	id, n.KindID, n.ItemID = strings.ToLower(id), strings.ToLower(n.KindID), strings.ToLower(n.ItemID)
	event := AuditEvent{Action: AuditWorkItemLink, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"item_id": id, "kind_id": n.KindID, "other_item_id": n.ItemID}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	linkID, err := uuid.NewV7()
	if err != nil {
		return LinkedWorkItem{}, err
	}
	var linked LinkedWorkItem
	err = uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		item, err := findLinkStart(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		kinds, err := w.RelationshipKinds(ctx, workspace.ID)
		if err != nil {
			return err
		}
		var unknown error
		kindAt := slices.IndexFunc(kinds, func(k RelationshipKind) bool { return k.ID == n.KindID })
		if kindAt < 0 {
			unknown = UnknownRelationshipKind
		}
		if n.ItemID == item.ID {
			return errors.Join(UnavailableLinkedItem, unknown)
		}
		other, err := requireLinkable(ctx, w, actor, workspace.ID, n.ItemID)
		if errors.Is(err, NotFound) {
			return errors.Join(UnavailableLinkedItem, unknown)
		}
		if err != nil {
			return err
		}
		if err := requireChangeable(ctx, w, item, other); err != nil {
			return err
		}
		if unknown != nil {
			return unknown
		}
		r := kinds[kindAt].relate(item.ID, n.Direction, other.ID)
		r.ID = linkID.String()
		if err := requireRoomFor(ctx, w, workspace.ID, r); err != nil {
			return err
		}
		if err := w.InsertRelationship(ctx, workspace.ID, r); err != nil {
			return err
		}
		key, _ := r.Kind.reading(r.direction(item.ID))
		linked = LinkedWorkItem{ID: r.ID, Key: key, Item: other, Removable: true}
		return uc.recordLinkActivity(ctx, w, ItemLinked, r, actor, item, other)
	})
	if err != nil {
		return LinkedWorkItem{}, err
	}
	return linked, nil
}

// Unlink ends the relationship with relationshipID of the work item with id, and tells the
// history of both. It returns, in this order, NotFound and Forbidden about the work item
// with id, NotFound unless it has the relationship and the actor may view the other one,
// Forbidden there, and ProjectArchived and WorkItemArchived for either.
func (uc WorkItemUsecase) Unlink(ctx context.Context, actor Actor, workspaceID, id, relationshipID string) (err error) {
	id, relationshipID = strings.ToLower(id), strings.ToLower(relationshipID)
	event := AuditEvent{Action: AuditWorkItemUnlink, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"item_id": id, "relationship_id": relationshipID}}
	defer func() { uc.auditRefusal(ctx, event, err) }()
	return uc.Repo.WithWorkItemTransaction(ctx, func(w WorkItemWriter) error {
		workspace, err := lockAround(ctx, w, actor, workspaceID, id)
		if err != nil {
			return err
		}
		item, err := findLinkStart(ctx, w, actor, workspace.ID, id)
		if err != nil {
			return err
		}
		r, err := w.Relationship(ctx, workspace.ID, relationshipID)
		if err != nil {
			return err
		}
		otherID, found := r.other(item.ID)
		if !found {
			return NotFound
		}
		other, err := requireLinkable(ctx, w, actor, workspace.ID, otherID)
		if err != nil {
			return err
		}
		if err := requireChangeable(ctx, w, item, other); err != nil {
			return err
		}
		if err := w.DeleteRelationship(ctx, workspace.ID, r.ID); err != nil {
			return err
		}
		return uc.recordLinkActivity(ctx, w, ItemUnlinked, r, actor, item, other)
	})
}

// findLinkStart returns the work item with id that a request names in its path. It returns
// Forbidden unless the actor may edit its relationships, and NotFound when they may not even
// view it.
func findLinkStart(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID, id string) (WorkItem, error) {
	i, err := w.WorkItem(ctx, workspaceID, id)
	if err != nil {
		return WorkItem{}, err
	}
	return i, RequireActions(ctx, w, actor, workspaceID, i.resource(), WorkItemChange{Relationships: true}.Actions()...)
}

// requireLinkable returns the work item with id at the other end. It returns NotFound unless the actor may
// view it, and Forbidden unless they may edit its relationships.
func requireLinkable(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID, id string) (WorkItem, error) {
	i, err := w.WorkItem(ctx, workspaceID, id)
	if err != nil {
		return WorkItem{}, err
	}
	reached, err := reachWorkItem(ctx, w, actor, i)
	if err != nil {
		return WorkItem{}, err
	}
	return i, reached.rights.requireAll(WorkItemChange{Relationships: true}.Actions())
}

// requireActiveProjects returns ProjectArchived when the project of one of items is.
func requireActiveProjects(ctx context.Context, r ProjectReader, items ...WorkItem) error {
	for _, i := range items {
		project, err := r.Project(ctx, i.WorkspaceID, i.ProjectID)
		if err != nil {
			return err
		}
		if err := project.requireActive(); err != nil {
			return err
		}
	}
	return nil
}

// requireRoomFor returns RelationshipExists when the two work items of r have the same link
// already, and RelationshipLimit when one of them takes no more.
func requireRoomFor(ctx context.Context, r relationshipReader, workspaceID string, added Relationship) error {
	from, err := r.Relationships(ctx, workspaceID, added.FromID)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(from, added.sameAs) {
		return RelationshipExists
	}
	to, err := r.Relationships(ctx, workspaceID, added.ToID)
	if err != nil {
		return err
	}
	if max(len(from), len(to)) >= maxRelationships {
		return RelationshipLimit
	}
	return nil
}

// recordLinkActivity gives both work items of r a later UpdatedAt and an entry of the kind
// in their history, each with the name that it reads.
func (uc WorkItemUsecase) recordLinkActivity(ctx context.Context, w WorkItemWriter, kind ActivityKind, r Relationship, actor Actor, item, other WorkItem) error {
	if err := w.TouchWorkItems(ctx, item.WorkspaceID, item.ID, other.ID); err != nil {
		return err
	}
	for _, ends := range [][2]WorkItem{{item, other}, {other, item}} {
		change := FieldChange{Field: RelationshipField, After: r.reference(ends[0].ID, ends[1])}
		if kind == ItemUnlinked {
			change.Before, change.After = change.After, nil
		}
		if err := uc.recordItemActivity(ctx, w, kind, ends[0], actor, []FieldChange{change}); err != nil {
			return err
		}
	}
	return nil
}
