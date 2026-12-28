package biz

import (
	"context"
	"slices"
	"strings"
)

// itemBatch is a WorkItemWriter for judging several work items of one workspace, which has to
// be locked. It reads the work items at once and remembers every other answer that they share, so
// that the code for one work item can go through all of them. It does not see what is written
// after an answer: use another one then.
type itemBatch struct {
	WorkItemWriter
	items map[string]WorkItem
	// isVisible tells of the work items that were asked for whether the actor may view them.
	isVisible map[string]bool
	visible   map[string]ItemReference

	access      map[actorScope]AccessState
	fields      map[string][]CustomField
	activations map[FieldPlace][]FieldActivation
	nodes       map[string]Node
	projects    map[string]Project
	workflows   map[string]Workflow
	transitions map[string][]Transition
	choices     map[ChoiceKind][]WorkItemChoice
	selections  map[string]TypeSelection
	scales      map[string]EstimationScale
	labels      map[string][]Label
	memberNames map[string][]NamedReference
	staffNames  map[string][]NamedReference
	workspaces  map[string]AccessState
}

// actorScope is what ActorAccess is asked for.
type actorScope struct {
	actor   Actor
	scopeID string
}

// newItemBatch reads the work items with ids, and which of those to which they refer the actor
// may view.
func newItemBatch(ctx context.Context, w WorkItemWriter, actor Actor, workspaceID string, ids []string) (*itemBatch, error) {
	stored, err := w.DetailedWorkItems(ctx, workspaceID, ids)
	if err != nil {
		return nil, err
	}
	b := &itemBatch{WorkItemWriter: w, items: map[string]WorkItem{}, isVisible: map[string]bool{}, visible: map[string]ItemReference{},
		access: map[actorScope]AccessState{}, fields: map[string][]CustomField{}, activations: map[FieldPlace][]FieldActivation{},
		nodes: map[string]Node{}, projects: map[string]Project{}, workflows: map[string]Workflow{}, transitions: map[string][]Transition{},
		choices: map[ChoiceKind][]WorkItemChoice{}, selections: map[string]TypeSelection{}, scales: map[string]EstimationScale{}, labels: map[string][]Label{}, memberNames: map[string][]NamedReference{},
		staffNames: map[string][]NamedReference{}, workspaces: map[string]AccessState{}}
	var referred []string
	for _, i := range stored {
		b.items[i.ID], referred = i, append(referred, i.referredItems()...)
	}
	if len(referred) == 0 {
		return b, nil
	}
	_, err = b.ItemReferences(ctx, actor, workspaceID, canonicalIDs(referred))
	return b, err
}

// recalled returns the answer that known has for key, or else that of read, which it keeps.
func recalled[K comparable, V any](known map[K]V, key K, read func() (V, error)) (V, error) {
	if answer, found := known[key]; found {
		return answer, nil
	}
	answer, err := read()
	if err == nil {
		known[key] = answer
	}
	return answer, err
}

// WorkItem returns one of the batch, or NotFound.
func (b *itemBatch) WorkItem(_ context.Context, _, id string) (WorkItem, error) {
	i, found := b.items[id]
	if !found {
		return WorkItem{}, NotFound
	}
	return i, nil
}

// ItemReferences remembers the answer for each ID. All calls have to be for the actor of the
// batch.
func (b *itemBatch) ItemReferences(ctx context.Context, actor Actor, workspaceID string, ids []string) ([]ItemReference, error) {
	unknown := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { _, asked := b.isVisible[id]; return asked })
	if len(unknown) > 0 {
		found, err := b.WorkItemWriter.ItemReferences(ctx, actor, workspaceID, unknown)
		if err != nil {
			return nil, err
		}
		for _, id := range unknown {
			b.isVisible[id] = false
		}
		for _, i := range found {
			b.isVisible[i.ID], b.visible[i.ID] = true, i
		}
	}
	var visible []ItemReference
	for _, id := range canonicalIDs(ids) {
		if b.isVisible[id] {
			visible = append(visible, b.visible[id])
		}
	}
	return visible, nil
}

func (b *itemBatch) ActorAccess(ctx context.Context, actor Actor, workspaceID, scopeID string) (AccessState, error) {
	return recalled(b.access, actorScope{actor, scopeID}, func() (AccessState, error) {
		return b.WorkItemWriter.ActorAccess(ctx, actor, workspaceID, scopeID)
	})
}

func (b *itemBatch) CustomFields(ctx context.Context, workspaceID string) ([]CustomField, error) {
	return recalled(b.fields, workspaceID, func() ([]CustomField, error) { return b.WorkItemWriter.CustomFields(ctx, workspaceID) })
}

func (b *itemBatch) FieldActivations(ctx context.Context, workspaceID, projectID, listID string) ([]FieldActivation, error) {
	return recalled(b.activations, FieldPlace{ProjectID: projectID, ListID: listID}, func() ([]FieldActivation, error) {
		return b.WorkItemWriter.FieldActivations(ctx, workspaceID, projectID, listID)
	})
}

func (b *itemBatch) Node(ctx context.Context, workspaceID string, kind NodeKind, id string) (Node, error) {
	return recalled(b.nodes, string(kind)+id, func() (Node, error) { return b.WorkItemWriter.Node(ctx, workspaceID, kind, id) })
}

func (b *itemBatch) Project(ctx context.Context, workspaceID, id string) (Project, error) {
	return recalled(b.projects, id, func() (Project, error) { return b.WorkItemWriter.Project(ctx, workspaceID, id) })
}

func (b *itemBatch) Workflow(ctx context.Context, workspaceID, id string) (Workflow, error) {
	return recalled(b.workflows, id, func() (Workflow, error) { return b.WorkItemWriter.Workflow(ctx, workspaceID, id) })
}

func (b *itemBatch) TransitionsFrom(ctx context.Context, workspaceID string, statusIDs []string) ([]Transition, error) {
	return recalled(b.transitions, strings.Join(statusIDs, ","), func() ([]Transition, error) {
		return b.WorkItemWriter.TransitionsFrom(ctx, workspaceID, statusIDs)
	})
}

func (b *itemBatch) WorkItemChoices(ctx context.Context, kind ChoiceKind, workspaceID string) ([]WorkItemChoice, error) {
	return recalled(b.choices, kind, func() ([]WorkItemChoice, error) { return b.WorkItemWriter.WorkItemChoices(ctx, kind, workspaceID) })
}

func (b *itemBatch) TypeSelection(ctx context.Context, workspaceID, projectID string) (TypeSelection, error) {
	return recalled(b.selections, projectID, func() (TypeSelection, error) { return b.WorkItemWriter.TypeSelection(ctx, workspaceID, projectID) })
}

func (b *itemBatch) EstimationScale(ctx context.Context, workspaceID, id string) (EstimationScale, error) {
	return recalled(b.scales, id, func() (EstimationScale, error) { return b.WorkItemWriter.EstimationScale(ctx, workspaceID, id) })
}

func (b *itemBatch) Labels(ctx context.Context, workspaceID, projectID string) ([]Label, error) {
	return recalled(b.labels, projectID, func() ([]Label, error) { return b.WorkItemWriter.Labels(ctx, workspaceID, projectID) })
}

// MemberNames returns a copy, because fill sorts it.
func (b *itemBatch) MemberNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error) {
	names, err := recalled(b.memberNames, strings.Join(ids, ","), func() ([]NamedReference, error) { return b.WorkItemWriter.MemberNames(ctx, workspaceID, ids) })
	return slices.Clone(names), err
}

// StaffNames returns a copy, because mentionable shortens it.
func (b *itemBatch) StaffNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error) {
	names, err := recalled(b.staffNames, strings.Join(ids, ","), func() ([]NamedReference, error) { return b.WorkItemWriter.StaffNames(ctx, workspaceID, ids) })
	return slices.Clone(names), err
}

func (b *itemBatch) WorkspaceAccess(ctx context.Context, workspaceID string) (AccessState, error) {
	return recalled(b.workspaces, workspaceID, func() (AccessState, error) { return b.WorkItemWriter.WorkspaceAccess(ctx, workspaceID) })
}
