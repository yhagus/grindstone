package biz

import (
	"context"
	"maps"
	"slices"
)

// AnalyticsPlace identifies a set of selected records with the same rights and custom
// fields. Created and Assigned describe how the caller meets conditional grants.
type AnalyticsPlace struct {
	ScopeID, ProjectID, ListID string
	Created, Assigned          bool
}

// Only offer a field where at least one item in the chosen place can contribute a
// value. The query itself enforces the grant on every item before it filters.
func (v queryViewer) analyticsFields(ctx context.Context, r AnalyticsReader, actor Actor, workspaceID string, q AnalyticsQuery) error {
	places, err := r.AnalyticsPlaces(ctx, actor, workspaceID, q.ProjectID, q.CycleID)
	if err != nil {
		return err
	}
	var ids, custom []string
	for _, p := range places {
		ids = append(ids, p.ProjectID, p.ListID)
	}
	for _, f := range v.fields {
		if f.Custom != nil {
			custom = append(custom, f.Custom.ID)
		}
	}
	entries, err := r.FieldActivationsAt(ctx, workspaceID, canonicalIDs(ids), custom)
	if err != nil {
		return err
	}
	allowed := map[string]bool{}
	for _, p := range places {
		item := Resource{Kind: WorkItemResource, ScopeID: p.ScopeID, ListID: p.ListID}
		if p.Created {
			item.CreatorID = actor.UserID
		}
		if p.Assigned {
			item.AssigneeIDs = []string{actor.UserID}
		}
		d := v.access.DecideOn(actor.UserID, item)
		active := placedActivations{project: entries[p.ProjectID], list: entries[p.ListID]}.effective()
		for key, f := range v.fields {
			if allowed[key] || !d.Permits(Action{Permission: ViewWorkItemField, Target: key}) {
				continue
			}
			allowed[key] = f.Custom == nil || slices.ContainsFunc(active, func(placed ConfiguredField) bool { return placed.Enabled && placed.Field.ID == f.Custom.ID })
		}
	}
	maps.DeleteFunc(v.fields, func(key string, f QueryField) bool { return !f.Open() && !allowed[key] })
	return nil
}
