package biz

import "maps"

// Limits of what one LiveChange names. More than that becomes a wide change, which is
// cheaper to follow than to describe.
const (
	// MaxLiveItems is how many work items one transaction can change before viewers read
	// everything again.
	MaxLiveItems = 100
	// maxMergedItems limits several changes that wait together.
	maxMergedItems = 1000
)

// LiveChange is what committed transactions did, as far as people with an open view have to
// know. It names records and who may view them, and never holds what they contain. API
// replicas send it to each other as JSON. The zero LiveChange says nothing.
type LiveChange struct {
	// Everything is a change that names no workspace, so it can concern each of them.
	Everything bool `json:"everything,omitempty"`
	// Sessions is a change that can end sessions or what they may act as.
	Sessions bool `json:"sessions,omitempty"`
	// Workspaces holds the changes in each workspace by its ID.
	Workspaces map[string]WorkspaceChange `json:"workspaces,omitempty"`
}

// WorkspaceChange is what a LiveChange did in one workspace. A new kind of event gets a
// field here and an entry in liveEvents.
type WorkspaceChange struct {
	// Wide is a change of more than single records, such as one of the tree or of roles.
	Wide  bool         `json:"wide,omitempty"`
	Items []ItemChange `json:"items,omitempty"`
	// Views are the scopes of the places whose shared views changed.
	Views []string `json:"views,omitempty"`
}

// ItemChange is a change of one work item.
type ItemChange struct {
	ID string `json:"id"`
	// Gone is set once the work item is in the Trash or purged.
	Gone bool `json:"gone,omitempty"`
	// Now decides who may view it after the change. It is nil after a purge.
	Now *ItemAccess `json:"now,omitempty"`
	// Before is the same for the time before the change, and nil when that did not differ.
	Before *ItemAccess `json:"before,omitempty"`
}

// ItemAccess is what decides about access to a work item, besides the roles.
type ItemAccess struct {
	ScopeID     string   `json:"scopeId"`
	CreatorID   string   `json:"creatorId,omitempty"`
	AssigneeIDs []string `json:"assigneeIds,omitempty"`
}

// IsEmpty reports whether c says nothing.
func (c LiveChange) IsEmpty() bool {
	return !c.Everything && !c.Sessions && len(c.Workspaces) == 0
}

// Merge returns c followed by next. It changes neither.
func (c LiveChange) Merge(next LiveChange) LiveChange {
	merged := LiveChange{Everything: c.Everything || next.Everything, Sessions: c.Sessions || next.Sessions, Workspaces: maps.Clone(c.Workspaces)}
	if merged.Workspaces == nil {
		merged.Workspaces = map[string]WorkspaceChange{}
	}
	for id, change := range next.Workspaces {
		merged.Workspaces[id] = merged.Workspaces[id].merge(change)
	}
	return merged
}

func (c WorkspaceChange) merge(next WorkspaceChange) WorkspaceChange {
	if c.Wide || next.Wide || len(c.Items)+len(next.Items) > maxMergedItems {
		return WorkspaceChange{Wide: true}
	}
	return WorkspaceChange{Items: append(c.Items[:len(c.Items):len(c.Items)], next.Items...), Views: append(c.Views[:len(c.Views):len(c.Views)], next.Views...)}
}

// LiveEventKind says what a LiveEvent is about.
type LiveEventKind string

const (
	// LiveSubscribed and LiveRefused answer a subscription. LiveRefused also ends one.
	LiveSubscribed LiveEventKind = "subscribed"
	LiveRefused    LiveEventKind = "refused"
	// LiveWorkItems names work items to read again.
	LiveWorkItems LiveEventKind = "work_items"
	// LiveViews says that shared views changed which the viewer finds.
	LiveViews LiveEventKind = "views"
	// LiveRefresh says that anything can have changed, the rights of the viewer included.
	LiveRefresh LiveEventKind = "refresh"
)

// LiveEvent tells one viewer about something in a workspace.
type LiveEvent struct {
	Kind        LiveEventKind
	WorkspaceID string
	// Changed and Removed are only for LiveWorkItems. The viewer may view the former and
	// could view the latter before.
	Changed, Removed []string
}

// liveEvents returns what the change means to the user, whose rights are in state.
func liveEvents(state AccessState, userID string, c WorkspaceChange) []LiveEvent {
	if c.Wide {
		// It says the same as all others together.
		return []LiveEvent{{Kind: LiveRefresh, WorkspaceID: state.WorkspaceID}}
	}
	var events []LiveEvent
	if e := itemEvent(state, userID, c.Items); len(e.Changed)+len(e.Removed) > 0 {
		events = append(events, e)
	}
	for _, scopeID := range c.Views {
		// Every member reaches the workspace itself.
		if scopeID == state.WorkspaceID || state.Decide(userID, scopeID).Reaches() {
			events = append(events, LiveEvent{Kind: LiveViews, WorkspaceID: state.WorkspaceID})
			break
		}
	}
	return events
}

// itemEvent names the work items that the user may view now, and those that a change took
// away from them. The latest change of a work item counts.
func itemEvent(state AccessState, userID string, items []ItemChange) LiveEvent {
	views := func(id string, a *ItemAccess) bool {
		return a != nil && state.DecideOn(userID, Resource{Kind: WorkItemResource, ID: id, ScopeID: a.ScopeID, CreatorID: a.CreatorID, AssigneeIDs: a.AssigneeIDs}).Allows(ViewWorkItem)
	}
	var order []string
	visible := map[string]bool{}
	for _, i := range items {
		now := views(i.ID, i.Now)
		if !now && !views(i.ID, i.Before) {
			continue
		}
		if _, known := visible[i.ID]; !known {
			order = append(order, i.ID)
		}
		visible[i.ID] = now && !i.Gone
	}
	event := LiveEvent{Kind: LiveWorkItems, WorkspaceID: state.WorkspaceID}
	for _, id := range order {
		if visible[id] {
			event.Changed = append(event.Changed, id)
		} else {
			event.Removed = append(event.Removed, id)
		}
	}
	return event
}
