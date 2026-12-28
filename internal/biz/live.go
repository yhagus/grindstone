package biz

import (
	"maps"
	"slices"
)

// Limits of what one LiveChange names. More than that becomes a wide change, which is
// cheaper to follow than to describe.
const (
	// MaxLiveItems is how many work items one transaction can change before viewers read
	// everything again.
	MaxLiveItems = 100
	// maxMergedItems limits several changes that wait together.
	maxMergedItems = 1000
	// maxMergedSessions is the same for sessions, after which each one counts as changed.
	maxMergedSessions = 1000
)

// LiveChange is what committed transactions did, as far as people with an open view have to
// know. It names records and who may view them, and never holds what they contain. API
// replicas send it to each other as JSON. The zero LiveChange says nothing.
type LiveChange struct {
	// Everything is a change that names no workspace, so it can concern each of them.
	Everything bool `json:"everything,omitempty"`
	// Sessions are those that the change can have ended, or changed what they may act as.
	Sessions SessionChange `json:"sessions,omitzero"`
	// Workspaces holds the changes in each workspace by its ID.
	Workspaces map[string]WorkspaceChange `json:"workspaces,omitempty"`
}

// SessionChange names sessions. The zero SessionChange names none.
type SessionChange struct {
	// All is a change that can concern each session.
	All bool     `json:"all,omitempty"`
	IDs []string `json:"ids,omitempty"`
}

// IsEmpty reports whether c names no session.
func (c SessionChange) IsEmpty() bool { return !c.All && len(c.IDs) == 0 }

func (c SessionChange) merge(next SessionChange) SessionChange {
	if c.All || next.All || len(c.IDs)+len(next.IDs) > maxMergedSessions {
		return SessionChange{All: true}
	}
	return SessionChange{IDs: slices.Concat(c.IDs, next.IDs)}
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

// ItemChange is a change of one work item. It does not say who may view the work item now:
// that can change again before a viewer learns of it, so LiveRepo.LiveRights tells it then.
type ItemChange struct {
	ID string `json:"id"`
	// Before decides who could view it before the change, and is nil when that did not differ.
	Before *ItemAccess `json:"before,omitempty"`
}

// ItemAccess is what decides about access to a work item, besides the roles.
type ItemAccess struct {
	ScopeID     string   `json:"scopeId"`
	CreatorID   string   `json:"creatorId,omitempty"`
	AssigneeIDs []string `json:"assigneeIds,omitempty"`
}

// PlacedItem is a stored work item, which can be in the Trash.
type PlacedItem struct {
	ItemAccess
	Trashed bool
}

// IsEmpty reports whether c says nothing.
func (c LiveChange) IsEmpty() bool {
	return !c.Everything && c.Sessions.IsEmpty() && len(c.Workspaces) == 0
}

// Merge returns c followed by next. It changes neither.
func (c LiveChange) Merge(next LiveChange) LiveChange {
	merged := LiveChange{Everything: c.Everything || next.Everything, Sessions: c.Sessions.merge(next.Sessions), Workspaces: maps.Clone(c.Workspaces)}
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
	return WorkspaceChange{Items: slices.Concat(c.Items, next.Items), Views: slices.Concat(c.Views, next.Views)}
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
	Kind LiveEventKind
	// WorkspaceID is spelled as the viewer spelled it.
	WorkspaceID string
	// Changed and Removed are only for LiveWorkItems. The viewer may view the former and
	// could view the latter before.
	Changed, Removed []string
}

// liveEvents returns what the change means to the user, whose rights are in state, still
// without a workspace. items are those of the change that are stored.
func liveEvents(state AccessState, items map[string]PlacedItem, userID string, c WorkspaceChange) []LiveEvent {
	if c.Wide {
		// It says the same as all others together.
		return []LiveEvent{{Kind: LiveRefresh}}
	}
	var events []LiveEvent
	if e := itemEvent(state, items, userID, c.Items); len(e.Changed)+len(e.Removed) > 0 {
		events = append(events, e)
	}
	for _, scopeID := range c.Views {
		// Every member reaches the workspace itself.
		if scopeID == state.WorkspaceID || state.Decide(userID, scopeID).Reaches() {
			events = append(events, LiveEvent{Kind: LiveViews})
			break
		}
	}
	return events
}

// itemEvent names the work items that the user may view now, and those that a change took
// away from them.
func itemEvent(state AccessState, items map[string]PlacedItem, userID string, changes []ItemChange) LiveEvent {
	views := func(id string, a ItemAccess) bool {
		return state.DecideOn(userID, Resource{Kind: WorkItemResource, ID: id, ScopeID: a.ScopeID, CreatorID: a.CreatorID, AssigneeIDs: a.AssigneeIDs}).Allows(ViewWorkItem)
	}
	event := LiveEvent{Kind: LiveWorkItems}
	named := map[string]bool{}
	for _, c := range changes {
		if named[c.ID] {
			continue
		}
		item, stored := items[c.ID]
		visible := stored && views(c.ID, item.ItemAccess)
		switch {
		case visible && !item.Trashed:
			event.Changed = append(event.Changed, c.ID)
		case visible || c.Before != nil && views(c.ID, *c.Before):
			event.Removed = append(event.Removed, c.ID)
		default:
			continue // A later change of the same work item can still concern the user.
		}
		named[c.ID] = true
	}
	return event
}
