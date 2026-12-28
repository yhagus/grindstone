package biz

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// inboxLatest is how many notifications an entry shows.
const inboxLatest = 5

// InboxPage says which entries of a view to read.
type InboxPage struct {
	View InboxView
	// Until leaves out what came later, and After continues behind an entry. Both are nil for
	// the first page.
	Until *time.Time
	After *InboxPosition
	Limit int
	// Latest is how many notifications each entry has at most.
	Latest int
	// NotificationID leaves out all others, unless it is empty.
	NotificationID string
	// Digest leaves out what does not wait for it, unless it is nil.
	Digest *DigestPeriod
}

// DigestPeriod is the time whose notifications a digest has: after Since, up to Until.
type DigestPeriod struct{ Since, Until time.Time }

// InboxSelection names notifications of one recipient.
type InboxSelection struct {
	// IDs are those of notifications, in whatever state.
	IDs []string
	// GroupKeys, or All, name what is in the view and came until the moment Until, if there is
	// one.
	GroupKeys []string
	All       bool
	View      InboxView
	Until     *time.Time
}

// InboxChange is another state for notifications. Nil leaves a part as it is.
type InboxChange struct {
	Read, Archived *bool
	Snooze         *InboxSnooze
}

// InboxSnooze sets notifications aside until a moment, or ends that when Until is nil.
type InboxSnooze struct{ Until *time.Time }

// InboxSnapshot reads the inbox of an actor at one moment, as far as they may view the sources
// now.
type InboxSnapshot interface {
	memberWorkspaceReader
	workspaceAccessReader
	customFieldReader
	reminderReader
	// StaffNames returns those of the users with ids who are members of the workspace with an
	// enabled Staff identity, by name.
	StaffNames(ctx context.Context, workspaceID string, ids []string) ([]NamedReference, error)
	// PlacedItems returns what decides about access to each of the work items with ids, by ID.
	PlacedItems(ctx context.Context, ids []string) (map[string]PlacedItem, error)
	// AttachedFiles returns the complete files among the attachments of the work item.
	AttachedFiles(ctx context.Context, workspaceID, itemID string, ids []string) ([]NamedReference, error)
	// InboxEntries returns the entries of the page, those with the newest notification first,
	// without the names of fields and without excerpts.
	InboxEntries(ctx context.Context, actor Actor, workspaceID string, page InboxPage) ([]InboxEntry, error)
	// InboxCounts returns how many unread notifications each view has.
	InboxCounts(ctx context.Context, actor Actor, workspaceID string) (map[InboxView]int, error)
}

// InboxRepo stores the state of notifications.
type InboxRepo interface {
	memberWorkspaceReader
	WithInboxSnapshot(context.Context, func(InboxSnapshot) error) error
	// ChangeInbox changes the notifications of the actor that s names and whose source they may
	// view. It ignores any other.
	ChangeInbox(ctx context.Context, actor Actor, workspaceID string, s InboxSelection, c InboxChange) error
}

// InboxUsecase shows and changes the inbox of the actor in a workspace. It returns NotFound to
// anyone who is not a member. An inbox is personal and nothing in it changes what it is
// about, so the audit trail does not record it.
type InboxUsecase struct {
	Repo InboxRepo
}

// InboxEntries is a page of an inbox.
type InboxEntries struct {
	Items []InboxEntry
	// Next is the cursor of the next page, empty on the last one.
	Next string
	// AsOf is the moment up to which all pages reach, and nil when the view is empty.
	AsOf *time.Time
}

// inboxCursor is what a cursor of entries holds, which the client could read and change. It
// gives no access: it is only a place to continue from.
type inboxCursor struct {
	View InboxView `json:"view"`
	// Until is the moment of the first page.
	Until time.Time `json:"until"`
	At    time.Time `json:"at"`
	ID    string    `json:"id"`
}

func (c inboxCursor) String() string {
	// Nothing in it can fail to be JSON.
	document, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(document)
}

// readInboxCursor returns what String wrote for the view, or UnknownCursor.
func readInboxCursor(cursor string, view InboxView) (inboxCursor, error) {
	document, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return inboxCursor{}, UnknownCursor
	}
	var c inboxCursor
	if json.Unmarshal(document, &c) != nil || c.View != view || !datable(c.At) || !datable(c.Until) {
		return inboxCursor{}, UnknownCursor
	}
	if _, valid := canonicalID(c.ID); !valid {
		return inboxCursor{}, UnknownCursor
	}
	return c, nil
}

// Entries returns limit entries of the view after the cursor, or the first ones when that is
// empty. What arrives between two pages is on none of them, so it moves nothing. It returns
// UnknownCursor for a cursor of another view.
func (uc InboxUsecase) Entries(ctx context.Context, actor Actor, workspaceID string, view InboxView, cursor string, limit int) (entries InboxEntries, err error) {
	page := InboxPage{View: view, Limit: limit + 1, Latest: inboxLatest}
	if cursor != "" {
		c, err := readInboxCursor(cursor, view)
		if err != nil {
			return InboxEntries{}, err
		}
		page.Until, page.After = &c.Until, &InboxPosition{At: c.At, ID: c.ID}
	}
	err = uc.Repo.WithInboxSnapshot(ctx, func(r InboxSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		found, err := r.InboxEntries(ctx, actor, workspace.ID, page)
		if err != nil {
			return err
		}
		entries.AsOf = page.Until
		if page.Until == nil && len(found) > 0 {
			entries.AsOf = new(found[0].Position.At)
		}
		if len(found) > limit {
			found = found[:limit]
			last := found[limit-1].Position
			entries.Next = inboxCursor{View: view, Until: *entries.AsOf, At: last.At, ID: last.ID}.String()
		}
		entries.Items = found
		if err := remindOf(ctx, r, actor, workspace.ID, found); err != nil {
			return err
		}
		return describeEntries(ctx, r, workspace.ID, found)
	})
	if err != nil {
		return InboxEntries{}, err
	}
	return entries, nil
}

// remindOf gives the notifications of reminders what these show now.
func remindOf(ctx context.Context, r InboxSnapshot, actor Actor, workspaceID string, entries []InboxEntry) error {
	var ids []string
	for _, e := range entries {
		for _, n := range e.Latest {
			if n.ReminderID != "" {
				ids = append(ids, n.ReminderID)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	reminders, err := r.Reminders(ctx, workspaceID, actor.UserID, ids)
	if err != nil {
		return err
	}
	shown, err := showReminders(ctx, r, actor, workspaceID, reminders)
	if err != nil {
		return err
	}
	for _, e := range entries {
		for i := range e.Latest {
			if at := slices.IndexFunc(shown, func(m ShownReminder) bool { return m.ID == e.Latest[i].ReminderID }); at >= 0 {
				e.Latest[i].Reminder = &shown[at]
			}
		}
	}
	return nil
}

// describeEntries gives the notifications the names of their fields and their excerpts.
func describeEntries(ctx context.Context, r InboxSnapshot, workspaceID string, entries []InboxEntry) error {
	var shown []*InboxNotification
	for _, e := range entries {
		for i := range e.Latest {
			shown = append(shown, &e.Latest[i])
		}
	}
	if slices.ContainsFunc(shown, func(n *InboxNotification) bool { return len(n.Fields) > 0 }) {
		defined, err := r.CustomFields(ctx, workspaceID)
		if err != nil {
			return err
		}
		for _, n := range shown {
			n.names = namedFields(n.Fields, defined)
		}
	}
	return excerptAll(ctx, r, workspaceID, shown)
}

// namedFields returns the fields with these identities. It leaves out custom ones that are gone.
func namedFields(identities []string, defined []CustomField) []ChangedField {
	var fields []ChangedField
	for _, identity := range identities {
		i := slices.IndexFunc(defined, func(f CustomField) bool { return f.ID == identity })
		if i >= 0 {
			fields = append(fields, ChangedField{Key: defined[i].Key, Name: defined[i].Name})
		} else if _, custom := canonicalID(identity); !custom {
			fields = append(fields, ChangedField{Key: identity})
		}
	}
	return fields
}

// excerptAll gives each notification the excerpt of its text. A reference in it gets its name
// under the same conditions as in the whole text: somebody mentioned who can view the work item,
// and a complete file of it.
func excerptAll(ctx context.Context, r InboxSnapshot, workspaceID string, shown []*InboxNotification) error {
	refs := make([]textReferences, len(shown))
	var people, items []string
	files := map[string][]string{}
	for i, n := range shown {
		refs[i] = referencesIn(n.Text)
		refs[i].mentions = slices.DeleteFunc(refs[i].mentions, func(id string) bool { _, valid := canonicalID(id); return !valid })
		if len(refs[i].mentions) > 0 {
			people, items = append(people, refs[i].mentions...), append(items, n.Item.ID)
		}
		if len(refs[i].attachments) > 0 {
			files[n.Item.ID] = append(files[n.Item.ID], refs[i].attachments...)
		}
	}
	var names []NamedReference
	var state AccessState
	var placed map[string]PlacedItem
	if len(people) > 0 {
		var err error
		if names, err = r.StaffNames(ctx, workspaceID, people); err != nil {
			return err
		}
		if state, err = r.WorkspaceAccess(ctx, workspaceID); err != nil {
			return err
		}
		if placed, err = r.PlacedItems(ctx, items); err != nil {
			return err
		}
	}
	attached := map[string][]NamedReference{}
	for itemID, ids := range files {
		ids = slices.DeleteFunc(ids, func(id string) bool { _, valid := canonicalID(id); return !valid })
		var err error
		if attached[itemID], err = r.AttachedFiles(ctx, workspaceID, itemID, ids); err != nil {
			return err
		}
	}
	for i, n := range shown {
		viewers := slices.DeleteFunc(slices.Clone(names), func(p NamedReference) bool {
			return !slices.Contains(refs[i].mentions, p.ID) || !placed[n.Item.ID].views(state, p.ID, n.Item.ID)
		})
		n.excerpt = excerptOf(n.Text, resolvedReferences{viewers, attached[n.Item.ID]})
	}
	return nil
}

// Counts returns how many unread notifications each view has.
func (uc InboxUsecase) Counts(ctx context.Context, actor Actor, workspaceID string) (counts map[InboxView]int, err error) {
	err = uc.Repo.WithInboxSnapshot(ctx, func(r InboxSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		counts, err = r.InboxCounts(ctx, actor, workspace.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return counts, nil
}

// Change gives the notifications that s names another state and returns the new counts. It
// ignores what the actor does not find.
func (uc InboxUsecase) Change(ctx context.Context, actor Actor, workspaceID string, s InboxSelection, c InboxChange) (map[InboxView]int, error) {
	workspace, err := uc.Repo.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return nil, err
	}
	s.IDs = canonicalIDs(s.IDs)
	s.GroupKeys = slices.Clone(s.GroupKeys)
	for i, key := range s.GroupKeys {
		s.GroupKeys[i] = strings.ToLower(key)
	}
	if err := uc.Repo.ChangeInbox(ctx, actor, workspace.ID, s, c); err != nil {
		return nil, err
	}
	return uc.Counts(ctx, actor, workspace.ID)
}
