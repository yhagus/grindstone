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
	// Documents holds the latest revision of the pages on which somebody wrote, by their ID.
	// Only PageRooms cares.
	Documents map[string]int64 `json:"documents,omitempty"`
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
	// Pages are the pages of which something changed, also who may do what there.
	Pages []PageChange `json:"pages,omitempty"`
	// Views are the scopes of the places whose shared views changed.
	Views []string `json:"views,omitempty"`
	// Discussions are the IDs of the work items whose comments changed, and nothing else.
	Discussions []string `json:"discussions,omitempty"`
	// Runs are the IDs of the work items about which a run of an automation rule began or went on.
	Runs []string `json:"runs,omitempty"`
	// Approvals are the IDs of the work items whose approval requests changed.
	Approvals []string `json:"approvals,omitempty"`
	// PageDiscussions are the IDs of the pages whose comments changed, and nothing else.
	PageDiscussions []string `json:"pageDiscussions,omitempty"`
	// Inboxes are the IDs of the users whose notifications changed. Only they learn of it.
	Inboxes []string `json:"inboxes,omitempty"`
	// Subscriptions are those that began or ended, and the time entries that changed, with the
	// user whom it concerns. Only that user learns of it, as of a change of the work item or page.
	Subscriptions []SubscriptionChange `json:"subscriptions,omitempty"`
}

// SubscriptionChange says that a user began to follow a work item or a page, or stopped, or that
// their time on a work item changed. The ID of the other one is empty.
type SubscriptionChange struct {
	ItemID string `json:"itemId,omitempty"`
	PageID string `json:"pageId,omitempty"`
	UserID string `json:"userId"`
}

// concerns reports whether c can mean something to the user. What is private to others does not.
func (c WorkspaceChange) concerns(userID string) bool {
	return c.Wide || len(c.Items)+len(c.Pages)+len(c.Views)+len(c.Discussions)+len(c.PageDiscussions)+len(c.Runs)+len(c.Approvals) > 0 || slices.Contains(c.Inboxes, userID) ||
		slices.ContainsFunc(c.Subscriptions, func(s SubscriptionChange) bool { return s.UserID == userID })
}

// itemsFor returns the changes of work items that concern the user, those of their own
// subscriptions included.
func (c WorkspaceChange) itemsFor(userID string) []ItemChange {
	items := slices.Clone(c.Items)
	for _, s := range c.Subscriptions {
		if s.UserID == userID && s.ItemID != "" {
			items = append(items, ItemChange{ID: s.ItemID})
		}
	}
	return items
}

// pagesFor is itemsFor for pages.
func (c WorkspaceChange) pagesFor(userID string) []PageChange {
	pages := slices.Clone(c.Pages)
	for _, s := range c.Subscriptions {
		if s.UserID == userID && s.PageID != "" {
			pages = append(pages, PageChange{ID: s.PageID})
		}
	}
	return pages
}

// PageChange is a change of one page. Before decides who could view it before the change, and is
// nil when that did not differ. See ItemChange.
type PageChange struct {
	ID     string      `json:"id"`
	Before *PageAccess `json:"before,omitempty"`
}

// PlacedPage is a stored page, which can be in the Trash.
type PlacedPage struct {
	PageAccess
	Trashed bool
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
	return !c.Everything && c.Sessions.IsEmpty() && len(c.Workspaces) == 0 && len(c.Documents) == 0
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
	merged.Documents = maps.Clone(c.Documents)
	for id, revision := range next.Documents {
		if merged.Documents == nil {
			merged.Documents = map[string]int64{}
		}
		merged.Documents[id] = max(merged.Documents[id], revision)
	}
	if len(merged.Documents) > maxMergedItems {
		merged.Documents, merged.Everything = nil, true
	}
	return merged
}

func (c WorkspaceChange) merge(next WorkspaceChange) WorkspaceChange {
	if c.Wide || next.Wide || len(c.Items)+len(next.Items) > maxMergedItems || len(c.Pages)+len(next.Pages) > maxMergedItems || len(c.Discussions)+len(next.Discussions) > maxMergedItems || len(c.Runs)+len(next.Runs) > maxMergedItems || len(c.Approvals)+len(next.Approvals) > maxMergedItems || len(c.Inboxes)+len(next.Inboxes) > maxMergedItems ||
		len(c.PageDiscussions)+len(next.PageDiscussions) > maxMergedItems || len(c.Subscriptions)+len(next.Subscriptions) > maxMergedItems {
		return WorkspaceChange{Wide: true}
	}
	return WorkspaceChange{Items: slices.Concat(c.Items, next.Items), Pages: slices.Concat(c.Pages, next.Pages), Views: slices.Concat(c.Views, next.Views), Discussions: slices.Concat(c.Discussions, next.Discussions), Runs: slices.Concat(c.Runs, next.Runs), Approvals: slices.Concat(c.Approvals, next.Approvals),
		PageDiscussions: slices.Concat(c.PageDiscussions, next.PageDiscussions), Inboxes: slices.Concat(c.Inboxes, next.Inboxes), Subscriptions: slices.Concat(c.Subscriptions, next.Subscriptions)}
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
	// LiveComments names work items whose discussion to read again. Nothing else about them
	// changed.
	LiveComments LiveEventKind = "comments"
	// LiveRuns names work items whose history of automation runs to read again, and with it that of
	// their rules.
	LiveRuns LiveEventKind = "automation_runs"
	// LiveApprovals names work items whose approval requests to read again, and with them their history.
	LiveApprovals LiveEventKind = "approvals"
	// LivePageComments is LiveComments for pages.
	LivePageComments LiveEventKind = "page_comments"
	// LivePages names pages to read again, whose title, place, versions or rights changed for the viewer.
	LivePages LiveEventKind = "pages"
	// LiveInbox says that the notifications or the reminders of the viewer changed. Nobody else gets it.
	LiveInbox LiveEventKind = "inbox"
	// LiveRefresh says that anything can have changed, the rights of the viewer included.
	LiveRefresh LiveEventKind = "refresh"
)

// LiveEvent tells one viewer about something in a workspace.
type LiveEvent struct {
	Kind LiveEventKind
	// WorkspaceID is spelled as the viewer spelled it.
	WorkspaceID string
	// Changed is for LiveWorkItems, LivePages, LiveComments, LivePageComments, LiveRuns and LiveApprovals, and Removed only for the first two. The viewer
	// may view the former and could view the latter before.
	Changed, Removed []string
}

// liveEvents returns what the change means to the user, whose rights are in state, still
// without a workspace. items and pages are those of the change that are stored.
func liveEvents(state AccessState, items map[string]PlacedItem, pages map[string]PlacedPage, userID string, c WorkspaceChange) []LiveEvent {
	if c.Wide {
		// It says the same as all others together.
		return []LiveEvent{{Kind: LiveRefresh}}
	}
	var events []LiveEvent
	if e := itemEvent(state, items, userID, c.itemsFor(userID)); len(e.Changed)+len(e.Removed) > 0 {
		events = append(events, e)
	}
	if e := pageEvent(state, pages, userID, c.pagesFor(userID)); len(e.Changed)+len(e.Removed) > 0 {
		events = append(events, e)
	}
	if e := commentEvent(state, items, userID, c.Discussions); len(e.Changed) > 0 {
		events = append(events, e)
	}
	if e := commentEvent(state, items, userID, c.Approvals); len(e.Changed) > 0 {
		e.Kind = LiveApprovals
		events = append(events, e)
	}
	if e := runEvent(state, items, userID, c.Runs); len(e.Changed) > 0 {
		events = append(events, e)
	}
	if e := pageCommentEvent(state, pages, userID, c.PageDiscussions); len(e.Changed) > 0 {
		events = append(events, e)
	}
	for _, scopeID := range c.Views {
		// Every member reaches the workspace itself.
		if scopeID == state.WorkspaceID || state.Decide(userID, scopeID).Reaches() {
			events = append(events, LiveEvent{Kind: LiveViews})
			break
		}
	}
	if slices.Contains(c.Inboxes, userID) {
		events = append(events, LiveEvent{Kind: LiveInbox})
	}
	return events
}

// views reports whether the user may view the work item with id where a says.
func (a ItemAccess) views(state AccessState, userID, id string) bool {
	return state.DecideOn(userID, a.resource(id)).Allows(ViewWorkItem)
}

// resource returns the work item with id as access to it is decided, except for the identity of a rule.
func (a ItemAccess) resource(id string) Resource {
	return Resource{Kind: WorkItemResource, ID: id, ScopeID: a.ScopeID, CreatorID: a.CreatorID, AssigneeIDs: a.AssigneeIDs}
}

// commentEvent names those of the work items with ids, which had a change in their discussion or in
// their approval requests, that the user may view now.
func commentEvent(state AccessState, items map[string]PlacedItem, userID string, ids []string) LiveEvent {
	event := LiveEvent{Kind: LiveComments}
	for _, id := range ids {
		item, stored := items[id]
		if stored && !item.Trashed && !slices.Contains(event.Changed, id) && item.views(state, userID, id) {
			event.Changed = append(event.Changed, id)
		}
	}
	return event
}

// runEvent names those of the work items with ids, which had a run of an automation rule, that the
// user may view now while they may see the rules of a place around them.
func runEvent(state AccessState, items map[string]PlacedItem, userID string, ids []string) LiveEvent {
	event := commentEvent(state, items, userID, ids)
	event.Kind = LiveRuns
	event.Changed = slices.DeleteFunc(event.Changed, func(id string) bool {
		return !slices.ContainsFunc(state.path(RulePlace{ScopeID: items[id].ScopeID}), func(scopeID string) bool {
			return state.Decide(userID, scopeID).viewsAutomations()
		})
	})
	return event
}

// pageCommentEvent is commentEvent for pages.
func pageCommentEvent(state AccessState, pages map[string]PlacedPage, userID string, ids []string) LiveEvent {
	event := LiveEvent{Kind: LivePageComments}
	for _, id := range ids {
		page, stored := pages[id]
		if stored && !page.Trashed && !slices.Contains(event.Changed, id) && state.DecideOnPage(userID, page.PageAccess).Allows(ViewPage) {
			event.Changed = append(event.Changed, id)
		}
	}
	return event
}

// itemEvent names the work items that the user may view now, and those that a change took
// away from them.
func itemEvent(state AccessState, items map[string]PlacedItem, userID string, changes []ItemChange) LiveEvent {
	event := LiveEvent{Kind: LiveWorkItems}
	named := map[string]bool{}
	for _, c := range changes {
		if named[c.ID] {
			continue
		}
		item, stored := items[c.ID]
		visible := stored && item.views(state, userID, c.ID)
		switch {
		case visible && !item.Trashed:
			event.Changed = append(event.Changed, c.ID)
		case visible || c.Before != nil && c.Before.views(state, userID, c.ID):
			event.Removed = append(event.Removed, c.ID)
		default:
			continue // A later change of the same work item can still concern the user.
		}
		named[c.ID] = true
	}
	return event
}

// pageEvent is itemEvent for pages.
func pageEvent(state AccessState, pages map[string]PlacedPage, userID string, changes []PageChange) LiveEvent {
	views := func(a PageAccess) bool { return state.DecideOnPage(userID, a).Allows(ViewPage) }
	event := LiveEvent{Kind: LivePages}
	named := map[string]bool{}
	for _, c := range changes {
		if named[c.ID] {
			continue
		}
		page, stored := pages[c.ID]
		visible := stored && views(page.PageAccess)
		switch {
		case visible && !page.Trashed:
			event.Changed = append(event.Changed, c.ID)
		case visible || c.Before != nil && views(*c.Before):
			event.Removed = append(event.Removed, c.ID)
		default:
			continue
		}
		named[c.ID] = true
	}
	return event
}
