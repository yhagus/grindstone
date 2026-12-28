package biz

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
)

// MoveImpact is what a move of work items to another list asks for and takes away. The
// sub-items that come along count too.
type MoveImpact struct {
	// Revision differs as soon as anything that decides about the move does.
	Revision string
	// Statuses are those that the destination does not have, and Types those that its project
	// does not offer. Each needs one of its replacements.
	Statuses, Types []MoveShare
	// Fields are the custom fields in which the destination requires a value that work items
	// lack and that has no default.
	Fields []MoveShare
	// Discarded are the labels, estimates, cycles, modules, assignees and values that work items lose.
	Discarded []MoveShare
	// HiddenDiscarded is in how many more fields, which the actor may not view, work items
	// lose something.
	HiddenDiscarded int
}

// MoveShare is something that some of the work items of a move have or lack.
type MoveShare struct {
	// Key is that of the field.
	Key string
	// ID is that of the status, type, label, estimate, cycle, module or person, and empty for a custom field.
	ID, Name string
	Items    int
	// ReplacementIDs are what the actor may choose instead of a status or type.
	ReplacementIDs []string
}

func (s MoveShare) compareName(other MoveShare) int {
	return cmp.Or(cmp.Compare(s.Name, other.Name), cmp.Compare(s.ID, other.ID))
}

// counted returns shares with one more work item for s.
func counted(shares []MoveShare, s MoveShare) []MoveShare {
	at := slices.IndexFunc(shares, func(other MoveShare) bool { return other.Key == s.Key && other.ID == s.ID })
	if at < 0 {
		at, shares = len(shares), append(shares, s)
	}
	shares[at].Items++
	return shares
}

func shareWithID(shares []MoveShare, id string) (_ MoveShare, found bool) {
	at := slices.IndexFunc(shares, func(s MoveShare) bool { return s.ID == id })
	if at < 0 {
		return MoveShare{}, false
	}
	return shares[at], true
}

// UnmappedMove is MoveMappingRequired with what the actor has yet to decide.
type UnmappedMove struct {
	Statuses, Types bool
	// Fields are the keys of the custom fields that need a value. HiddenField is set for
	// one that the actor may not view.
	Fields      []string
	HiddenField bool
	// Loss is set when work items lose something that the actor did not accept.
	Loss bool
}

func (UnmappedMove) Error() string { return MoveMappingRequired.Error() }
func (UnmappedMove) Unwrap() error { return MoveMappingRequired }

// RefusedMoveValues is RefusedValues for the values that somebody names for a move.
type RefusedMoveValues RefusedValues

func (e RefusedMoveValues) Error() string { return RefusedValues(e).Error() }

// movePlan is a move before it happens.
type movePlan struct {
	actor Actor
	// access is what the actor holds in the workspace.
	access AccessState
	to     newItemPlace
	// items are in the order of their creation, and moving has their IDs. add keeps the two
	// alike.
	items  []movingItem
	moving map[string]bool
	impact MoveImpact
}

// movingItem is a work item of a movePlan as it is now.
type movingItem struct {
	ReachedWorkItem
	// after is the work item at the destination, without what it loses, with the defaults
	// that it needs, and still with a status, type and key of its present place.
	after WorkItem
	// lacking are the keys of the custom fields that need a value from the actor.
	lacking []string
}

// moves reports whether the work item with id is among those of p.
func (p movePlan) moves(id string) bool { return p.moving[id] }

// add makes items, none of which is there yet, part of p.
func (p *movePlan) add(items []movingItem) {
	p.items = append(p.items, items...)
	slices.SortFunc(p.items, func(a, b movingItem) int { return strings.Compare(a.ID, b.ID) })
	for _, i := range items {
		p.moving[i.ID] = true
	}
}

// leaving returns the IDs of the work items of p that go to another project.
func (p movePlan) leaving() []string {
	var ids []string
	for _, i := range p.items {
		if i.ProjectID != p.to.project.ID {
			ids = append(ids, i.ID)
		}
	}
	return ids
}

// weigh finds out what the work items of p lose and what they need.
func (p *movePlan) weigh(ctx context.Context, r moveReader) error {
	assignable := assignableUsers(r, p.to.fields())
	defaults := map[string]ItemFieldValue{}
	for _, c := range p.to.configured {
		if c.Enabled && c.Required && c.Default != nil {
			value, err := p.editor(r).valued(ctx, p.placed(WorkItem{}), c.Field, ItemFieldValue{}, c.Default)
			if err != nil {
				return err
			}
			defaults[c.Field.Key] = value
		}
	}
	hidden := map[string]bool{}
	for n := range p.items {
		i := &p.items[n]
		lose := func(s MoveShare) {
			if i.Views(s.Key) {
				p.impact.Discarded = counted(p.impact.Discarded, s)
			} else {
				hidden[s.Key] = true
			}
		}
		i.after = p.placed(i.WorkItem)
		if _, offered := p.to.workflow.status(i.Status.ID); !offered {
			p.impact.Statuses = counted(p.impact.Statuses, MoveShare{Key: StatusItemField, ID: i.Status.ID, Name: i.Status.Name, ReplacementIDs: p.replacements(i.Status)})
		}
		if offered := p.to.settings.offeredTypes(); !p.to.settings.Selection.Offers(i.Type.ID) {
			if i.Views(TypeItemField) {
				p.impact.Types = counted(p.impact.Types, MoveShare{Key: TypeItemField, ID: i.Type.ID, Name: i.Type.Name, ReplacementIDs: choiceIDs(offered)})
			} else {
				// The actor cannot choose instead of something that they may not know, so it is a
				// loss, and the work item gets the type of a new one.
				hidden[TypeItemField], i.after.Type = true, NamedReference{offered[0].ID, offered[0].Name}
			}
		}
		if i.ProjectID != p.to.project.ID {
			for _, l := range i.Labels {
				lose(MoveShare{Key: LabelsField, ID: l.ID, Name: l.Name})
			}
			i.after.Labels = nil
			for _, c := range i.Cycles {
				lose(MoveShare{Key: CyclesField, ID: c.ID, Name: c.Name})
			}
			i.after.Cycles = nil
			for _, m := range i.Modules {
				lose(MoveShare{Key: ModulesField, ID: m.ID, Name: m.Name})
			}
			i.after.Modules = nil
			i.after.EstimationScaleID = p.to.project.EstimationScaleID
			if i.Estimate.ID != "" && i.after.EstimationScaleID != i.EstimationScaleID {
				lose(MoveShare{Key: EstimateField, ID: i.Estimate.ID, Name: i.Estimate.Name})
				i.after.Estimate = NamedReference{}
			}
			if !p.moves(i.Parent.ID) {
				i.after.Parent = ParentReference{}
			}
		}
		i.after.Assignees = nil
		for _, a := range i.Assignees {
			fits, err := assignable(ctx, []string{a.ID})
			if err != nil {
				return err
			}
			if fits {
				i.after.Assignees = append(i.after.Assignees, a)
			} else {
				lose(MoveShare{Key: AssigneesField, ID: a.ID, Name: a.Name})
			}
		}
		for _, v := range i.CustomFields {
			if c, _ := fieldKeyed(p.to.configured, v.Field.Key); !c.Enabled {
				lose(MoveShare{Key: v.Field.Key, Name: v.Field.Name})
				i.after = i.after.withCustomValue(ItemFieldValue{Field: v.Field})
			}
		}
		for _, c := range p.to.configured {
			if _, filled := i.after.customValue(c.Field.Key); filled || !c.Enabled || !c.Required {
				continue
			}
			if value, found := defaults[c.Field.Key]; found {
				i.after = i.after.withCustomValue(value)
				continue
			}
			i.lacking = append(i.lacking, c.Field.Key)
			if p.rightsAfter(*i).viewsItemField(c.Field.Key) {
				p.impact.Fields = counted(p.impact.Fields, MoveShare{Key: c.Field.Key, Name: c.Field.Name})
			}
		}
	}
	p.impact.HiddenDiscarded = len(hidden)
	p.sort()
	var err error
	p.impact.Revision, err = p.revision(ctx, r)
	return err
}

// placed returns i at the destination.
func (p movePlan) placed(i WorkItem) WorkItem {
	i.WorkspaceID, i.ProjectID, i.ListID, i.ScopeID = p.to.list.WorkspaceID, p.to.project.ID, p.to.list.ID, p.to.list.ScopeID()
	return i
}

// rightsAfter returns what the actor may do with i at the destination.
func (p movePlan) rightsAfter(i movingItem) Decision {
	return p.access.DecideOn(p.actor.UserID, i.after.resource())
}

// replacements returns the IDs of the statuses at the destination that the actor may choose
// for work items in from.
func (p movePlan) replacements(from WorkflowStatus) []string {
	var ids []string
	for _, to := range p.to.workflow.Statuses {
		if p.access.mayReplaceStatus(p.actor.UserID, from, to) {
			ids = append(ids, to.ID)
		}
	}
	return ids
}

func choiceIDs(choices []WorkItemChoice) []string {
	ids := make([]string, len(choices))
	for n, c := range choices {
		ids[n] = c.ID
	}
	return ids
}

// editor turns values into those of work items at the destination that have none yet.
func (p movePlan) editor(r itemValuesReader) itemFieldEditor {
	return newItemFieldEditor(r, p.actor, p.to.configured)
}

// sort puts the impact into the order in which people see it.
func (p *movePlan) sort() {
	slices.SortFunc(p.impact.Statuses, MoveShare.compareName)
	slices.SortFunc(p.impact.Types, MoveShare.compareName)
	configured := func(s MoveShare) int {
		return slices.IndexFunc(p.to.configured, func(c ConfiguredField) bool { return c.Field.Key == s.Key })
	}
	slices.SortFunc(p.impact.Fields, func(a, b MoveShare) int { return configured(a) - configured(b) })
	rank := func(s MoveShare) int {
		return slices.Index([]string{AssigneesField, ModulesField, CyclesField, EstimateField, LabelsField}, s.Key)
	}
	slices.SortFunc(p.impact.Discarded, func(a, b MoveShare) int { return cmp.Or(rank(b)-rank(a), a.compareName(b)) })
}

// revision returns an opaque digest of what decides about p. Everything in it is an ID that
// no reply shows or something that the actor may see, so nobody can find out a hidden value
// by trying some.
func (p movePlan) revision(ctx context.Context, r fieldActivationReader) (string, error) {
	activations, err := readActivations(ctx, r, p.to.fields())
	if err != nil {
		return "", err
	}
	fields, err := activations.revision()
	if err != nil {
		return "", err
	}
	facts := []any{p.to.list.ID, p.to.workflow.ID, fields, p.impact}
	for _, i := range p.items {
		facts = append(facts, i.ID, i.UpdatedAt.UnixMicro())
	}
	document, err := json.Marshal(facts)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(document)
	return hex.EncodeToString(digest[:]), nil
}

// requireFillable returns Forbidden unless the actor may edit, at the destination, each
// custom field that values name in the work items that need one. A field that they may not
// view needs the right in any case: the answer would tell them whether it is needed.
func (p movePlan) requireFillable(values map[string]FieldValue) error {
	for key := range values {
		for _, i := range p.items {
			rights := p.rightsAfter(i)
			if needed := slices.Contains(i.lacking, key) || !rights.viewsItemField(key); needed && !rights.Permits(Action{Permission: EditWorkItemField, Target: key}) {
				return Forbidden
			}
		}
	}
	return nil
}

// decided returns the work items of p as they are after m, still with their former keys. It
// returns, joined, InvalidStatusReplacement, InvalidTypeReplacement and RefusedMoveValues for
// decisions that the impact does not ask for or that do not fit, then UnmappedMove for the
// missing ones, and then StatusEffectMismatch.
func (p movePlan) decided(ctx context.Context, r itemValuesReader, m WorkItemMove) ([]WorkItem, error) {
	var refused error
	statuses, permitted := map[string]WorkflowStatus{}, true
	for _, s := range m.StatusReplacements {
		from, asked := shareWithID(p.impact.Statuses, s.StatusID)
		to, offered := p.to.workflow.status(s.ReplacementID)
		if !asked || !offered {
			refused = InvalidStatusReplacement
		}
		permitted = permitted && slices.Contains(from.ReplacementIDs, to.ID)
		statuses[s.StatusID] = to
	}
	types := map[string]NamedReference{}
	for _, t := range m.TypeReplacements {
		_, asked := shareWithID(p.impact.Types, t.TypeID)
		to, offered := choiceWithID(p.to.settings.offeredTypes(), t.ReplacementID)
		if !asked || !offered {
			refused = errors.Join(refused, InvalidTypeReplacement)
		}
		types[t.TypeID] = NamedReference{to.ID, to.Name}
	}
	values, err := p.fieldValues(ctx, r, m.FieldValues)
	if _, invalid := errors.AsType[RefusedMoveValues](err); err != nil && !invalid {
		return nil, err
	}
	if refused = errors.Join(refused, err); refused != nil {
		return nil, refused
	}
	if missing := p.missing(m, values); missing.Statuses || missing.Types || len(missing.Fields) > 0 || missing.HiddenField || missing.Loss {
		return nil, missing
	}
	if !permitted {
		return nil, StatusEffectMismatch
	}
	after := make([]WorkItem, len(p.items))
	for n, i := range p.items {
		after[n] = i.after
		if to, replaced := statuses[i.Status.ID]; replaced {
			after[n].Status = to
		}
		if to, replaced := types[i.after.Type.ID]; replaced {
			after[n].Type = to
		}
		for _, key := range i.lacking {
			after[n] = after[n].withCustomValue(values[key])
		}
	}
	return after, nil
}

// fieldValues returns raw as values for the custom fields that the impact names, by key.
func (p movePlan) fieldValues(ctx context.Context, r itemValuesReader, raw map[string]FieldValue) (map[string]ItemFieldValue, error) {
	values, refused := map[string]ItemFieldValue{}, RefusedMoveValues{}
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if !slices.ContainsFunc(p.impact.Fields, func(s MoveShare) bool { return s.Key == key }) {
			refused[key] = InvalidFieldValue
			continue
		}
		c, _ := fieldKeyed(p.to.configured, key)
		value, err := p.editor(r).valued(ctx, p.placed(WorkItem{}), c.Field, ItemFieldValue{}, raw[key])
		switch {
		case errors.Is(err, InvalidFieldValue):
			refused[key] = InvalidFieldValue
		case err != nil:
			return nil, err
		case value.Value == nil:
			refused[key] = FieldValueRequired
		default:
			values[key] = value
		}
	}
	if len(refused) > 0 {
		return nil, refused
	}
	return values, nil
}

// missing returns what the impact asks for and m, with values for the custom fields, leaves
// open.
func (p movePlan) missing(m WorkItemMove, values map[string]ItemFieldValue) UnmappedMove {
	open := UnmappedMove{Statuses: len(m.StatusReplacements) < len(p.impact.Statuses), Types: len(m.TypeReplacements) < len(p.impact.Types),
		Loss: !m.AcceptsLoss && (len(p.impact.Discarded) > 0 || p.impact.HiddenDiscarded > 0)}
	for _, s := range p.impact.Fields {
		if _, given := values[s.Key]; !given {
			open.Fields = append(open.Fields, s.Key)
		}
	}
	for _, i := range p.items {
		for _, key := range i.lacking {
			if _, given := values[key]; !given && !slices.Contains(open.Fields, key) {
				open.HiddenField = true
			}
		}
	}
	return open
}
