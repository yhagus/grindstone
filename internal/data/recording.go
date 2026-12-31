package data

import (
	"context"
	"database/sql"
	"regexp"
	"slices"
	"strings"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// recordingPool is the connection pool of a Store. Every statement and every commit of the
// Store passes through it, so it sees each change whatever operation makes it, and hands it to
// the publisher once it is committed.
//
// A write to a table that tableEffects does not list counts as a wide change of the locked
// workspace. An operation that forgets to describe its change is therefore announced too, only
// less precisely.
type recordingPool struct {
	*sql.DB
	// publisher is nil while nobody is to know.
	publisher *Publisher
}

// BeginTx implements gorm.ConnPoolBeginner.
func (p *recordingPool) BeginTx(ctx context.Context, opts *sql.TxOptions) (gorm.ConnPool, error) {
	tx, err := p.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &recordingTx{Tx: tx, publisher: p.publisher}, nil
}

// GetDBConn implements gorm.GetDBConnector.
func (p *recordingPool) GetDBConn() (*sql.DB, error) { return p.DB, nil }

func (p *recordingPool) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	result, err := p.DB.ExecContext(ctx, query, args...)
	if err == nil {
		// Without a transaction the statement is committed already.
		var r record
		r.read(query)
		p.publisher.add(r)
	}
	return result, err
}

func (p *recordingPool) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	rows, err := p.DB.QueryContext(ctx, query, args...)
	if err == nil {
		var r record
		r.read(query)
		p.publisher.add(r)
	}
	return rows, err
}

func (p *recordingPool) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	row := p.DB.QueryRowContext(ctx, query, args...)
	if row.Err() == nil {
		var r record
		r.read(query)
		p.publisher.add(r)
	}
	return row
}

// recordingTx is a transaction of a recordingPool. One goroutine uses it, like any transaction.
type recordingTx struct {
	*sql.Tx
	hooks     webhookBatch
	publisher *Publisher
	record    record
}

func (t *recordingTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	t.record.read(query)
	return t.Tx.ExecContext(ctx, query, args...)
}

func (t *recordingTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	t.record.read(query)
	return t.Tx.QueryContext(ctx, query, args...)
}

func (t *recordingTx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	t.record.read(query)
	return t.Tx.QueryRowContext(ctx, query, args...)
}

// Commit implements gorm.TxCommitter.
func (t *recordingTx) Commit() error {
	if err := t.hooks.save(); err != nil {
		_ = t.Rollback()
		return err
	}
	if err := t.Tx.Commit(); err != nil {
		return err
	}
	t.publisher.add(t.record)
	return nil
}

// record is what one transaction changed, as far as live connections care.
type record struct {
	// workspaces are those that the transaction locked.
	workspaces []string
	// items are the IDs of the changed work items in the order of their change, and before
	// what decided about access to those for which that can have changed.
	items  []string
	before map[string]biz.ItemAccess
	// pages are the IDs of the changed pages in the order of their change, and pagesBefore what
	// decided about access to those for which that can have changed.
	pages       []string
	pagesBefore map[string]biz.PageAccess
	// views are the scopes of the places whose shared views changed.
	views []string
	// discussions are the work items and pages whose comments changed.
	discussions []biz.Subject
	// runs are the IDs of the work items about which a run of an automation rule began or went on.
	runs []string
	// approvals are the IDs of the work items whose approval requests changed.
	approvals []string
	// inboxes are the IDs of the users whose notifications changed.
	inboxes []string
	// subscriptions are those that began or ended, and the time entries that changed with their
	// person.
	subscriptions []biz.SubscriptionChange

	// documents holds the latest revision of the pages on which the transaction wrote.
	documents map[string]int64

	// sessionIDs are the sessions that the transaction names, if it does.
	sessionIDs []string

	wroteItems, wrotePages, wroteComments, wroteSessions, wide, anySession bool
}

// tableEffect says what a write to a table means for live connections.
type tableEffect int

const (
	// wideEffect is that of every table that tableEffects does not list.
	wideEffect tableEffect = iota
	// noEffect is for what no open view shows, or what its writer describes itself.
	noEffect
	// itemEffect is for parts of a work item. Its writer names the work item in the record.
	itemEffect
	// pageEffect is for parts of a page. Its writer names the page in the record.
	pageEffect
	// commentEffect is for the discussion of a work item or a page. Its writer names that with
	// noteDiscussion.
	commentEffect
	// sessionEffect is for sessions. A new row ends none. Its writer can name the changed ones
	// in the record, and otherwise each session counts as changed.
	sessionEffect
	// accountEffect is for what else decides whether a session can go on. A new row ends none.
	accountEffect
	// roleEffect is for roles, which count only in a workspace and not in the installation.
	roleEffect
)

var tableEffects = map[string]tableEffect{
	"incoming_webhooks": noEffect, "webhooks": noEffect, "webhook_events": noEffect, "webhook_attempts": noEffect,
	"personal_tokens": noEffect,
	"audit_events":    noEffect, "outbox_events": noEffect, "job_attempts": noEffect, "maintenance_attempts": noEffect, "verification_tokens": noEffect, "spent_refresh_tokens": noEffect,
	"installation_settings": noEffect, "invitations": noEffect, "workspace_invitations": noEffect, "workspace_invitation_roles": noEffect,
	"user_preferences": noEffect, "workspace_navigations": noEffect, "work_item_displays": noEffect,
	// noteSubscriptions and noteInboxes describe these.
	"work_item_subscriptions": noEffect, "page_subscriptions": noEffect, "notifications": noEffect, "reminders": noEffect,
	"notification_settings": noEffect, "notification_choices": noEffect, "push_subscriptions": noEffect,
	// noteTime describes these.
	"time_entries": noEffect, "time_entry_intervals": noEffect,
	// noteRun describes these. What a rule changes counts like any other change.
	"automation_runs": noEffect, "automation_run_actions": noEffect, "automation_run_attempts": noEffect,
	// noteApproval describes these.
	"approval_requests": noEffect, "approval_submissions": noEffect, "approval_decisions": noEffect,
	"work_item_drafts": noEffect, "work_item_templates": noEffect, "recurring_work_items": noEffect, "recurring_work_item_occurrences": noEffect, "work_item_schedules": noEffect, "report_schedules": noEffect, "file_exports": noEffect, "file_export_contents": noEffect, "timesheet_exports": noEffect, "timesheet_export_items": noEffect,
	// A submission and what follows it show, and their writers note that. Before it, the author alone has the request.
	"intake_requests": noEffect, "intake_request_attachments": noEffect,
	// It comes with a change of the request or a message, whose writers note that.
	"intake_request_messages": noEffect, "intake_request_events": noEffect,
	// The work items, pages and places in the Trash change as well.
	"deletions": noEffect, "work_item_activities": noEffect,
	// noteSharedView describes these.
	"saved_views": noEffect, "saved_view_orders": noEffect,
	// Nobody sees a file before its confirmation, and CompleteFile describes that.
	"stored_files": noEffect, "work_item_attachments": noEffect, "page_attachments": noEffect,
	"page_templates": noEffect, "page_template_attachments": noEffect,

	// Only the reader has these.
	"page_visits": noEffect, "saved_reports": noEffect,

	"pages": pageEffect, "page_people": pageEffect,
	// notePublication describes these.
	"publications": noEffect,
	// noteDocument describes what is on a page. The rest nobody sees.
	// The writers of versions name the page in the record.
	"page_versions": noEffect, "page_replacements": noEffect, "page_late_updates": noEffect,
	"page_documents": noEffect, "page_updates": noEffect, "page_clients": noEffect, "page_texts": noEffect, "page_mentions": noEffect,
	// It comes with a comment or a work item, and later only follows its text.
	"page_passages": noEffect,

	"work_items": itemEffect, "work_item_assignees": itemEffect, "work_item_labels": itemEffect, "work_item_keys": itemEffect,
	"work_item_field_values": itemEffect, "work_item_links": itemEffect, "work_item_estimates": itemEffect,
	"cycle_memberships": itemEffect, "module_items": itemEffect,

	"work_item_comments": commentEffect, "comment_reactions": commentEffect, "comment_assignments": commentEffect, "comment_conversions": commentEffect,

	"sessions": sessionEffect,
	"users":    accountEffect, "user_identities": accountEffect, "user_provider_links": accountEffect,
	"sign_in_providers": accountEffect, "sign_in_provider_identities": accountEffect,

	"roles": roleEffect, "role_permissions": roleEffect, "user_roles": roleEffect,
}

// written finds the tables that a statement writes. The first group is not empty for a clause
// that only looks like a write, such as FOR UPDATE and DO UPDATE.
var written = regexp.MustCompile(`(?i)\b(for\s+(?:no\s+key\s+)?|do\s+)?(insert\s+into|delete\s+from|update)\s+(?:only\s+)?"?([a-z_]+)`)

// numbering reserves the number of a new work item in its project, which shows nowhere.
const numbering = "UPDATE projects SET next_item_number = next_item_number + "

// read adds what the statement writes.
func (r *record) read(statement string) {
	if strings.HasPrefix(statement, "SELECT") {
		return
	}
	for _, write := range written.FindAllStringSubmatch(strings.ReplaceAll(statement, numbering, ""), -1) {
		if write[1] != "" {
			continue
		}
		switch tableEffects[strings.ToLower(write[3])] {
		case wideEffect:
			r.wide = true
		case itemEffect:
			r.wroteItems = true
		case pageEffect:
			r.wrotePages = true
		case commentEffect:
			r.wroteComments = true
		case sessionEffect:
			r.wroteSessions = r.wroteSessions || !onlyInserts(statement, write[2])
		case accountEffect:
			r.anySession = r.anySession || !onlyInserts(statement, write[2])
		case roleEffect:
			r.wide = r.wide || len(r.workspaces) > 0
		case noEffect:
		}
	}
}

// onlyInserts reports whether the write, which begins with keyword, changes no row that was there.
func onlyInserts(statement, keyword string) bool {
	return strings.HasPrefix(strings.ToUpper(keyword), "INSERT") && !strings.Contains(strings.ToUpper(statement), "DO UPDATE")
}

// change returns the record as connections learn of it.
func (r *record) change() biz.LiveChange {
	c := biz.LiveChange{Sessions: biz.SessionChange{IDs: r.sessionIDs}, Documents: r.documents}
	if r.anySession || r.wroteSessions && len(r.sessionIDs) == 0 {
		c.Sessions = biz.SessionChange{All: true}
	}
	in := biz.WorkspaceChange{Wide: r.wide || r.wroteItems && len(r.items) == 0 || r.wrotePages && len(r.pages) == 0 || r.wroteComments && len(r.discussions) == 0 || len(r.items) > biz.MaxLiveItems || len(r.pages) > biz.MaxLiveItems || len(r.runs) > biz.MaxLiveItems}
	if !in.Wide {
		in.Views, in.Runs, in.Approvals, in.Inboxes = r.views, r.runs, r.approvals, r.inboxes
		for _, on := range r.discussions {
			if on.PageID != "" {
				in.PageDiscussions = append(in.PageDiscussions, on.PageID)
			} else {
				in.Discussions = append(in.Discussions, on.ItemID)
			}
		}
		for _, id := range r.items {
			i := biz.ItemChange{ID: id}
			if before, differs := r.before[id]; differs {
				i.Before = &before
			}
			in.Items = append(in.Items, i)
		}
		for _, id := range r.pages {
			p := biz.PageChange{ID: id}
			if before, differs := r.pagesBefore[id]; differs {
				p.Before = &before
			}
			in.Pages = append(in.Pages, p)
		}
		for _, s := range r.subscriptions {
			// The subscriber learns of a changed work item or page anyway.
			if !slices.Contains(r.items, s.ItemID) && !slices.Contains(r.pages, s.PageID) {
				in.Subscriptions = append(in.Subscriptions, s)
			}
		}
	}
	if !in.Wide && len(in.Items)+len(in.Pages)+len(in.Views)+len(in.Discussions)+len(in.PageDiscussions)+len(in.Runs)+len(in.Approvals)+len(in.Inboxes)+len(in.Subscriptions) == 0 {
		return c
	}
	if len(r.workspaces) == 0 {
		c.Everything = true
		return c
	}
	c.Workspaces = map[string]biz.WorkspaceChange{}
	for _, id := range r.workspaces {
		c.Workspaces[id] = in
	}
	return c
}

// recordOf returns the record of the transaction tx. Outside one it returns a record that
// nobody reads.
func recordOf(tx *gorm.DB) *record {
	if t, ok := tx.Statement.ConnPool.(*recordingTx); ok {
		return &t.record
	}
	return &record{}
}

func (r *record) noteWorkspace(id string) {
	if !slices.Contains(r.workspaces, id) {
		r.workspaces = append(r.workspaces, id)
	}
}

// noteWide says that anything can have changed in the workspaces.
func (r *record) noteWide(workspaceIDs ...string) {
	for _, id := range workspaceIDs {
		r.noteWorkspace(id)
		r.wide = true
	}
}

// noteItems names work items that the transaction changes. When a change can also decide who may
// view them, call noteItemsBefore before it instead.
func (r *record) noteItems(ids ...string) {
	if len(r.items) > biz.MaxLiveItems {
		return // Already too many to name.
	}
	for _, id := range ids {
		if !slices.Contains(r.items, id) {
			r.items = append(r.items, id)
		}
	}
}

// notePages is noteItems for pages. When a change can also decide who may view them, call
// notePagesBefore before it instead.
func (r *record) notePages(ids ...string) {
	if len(r.pages) > biz.MaxLiveItems {
		return // Already too many to name.
	}
	for _, id := range ids {
		if !slices.Contains(r.pages, id) {
			r.pages = append(r.pages, id)
		}
	}
}

// noteDocument names the page on which the transaction writes, with the revision that this makes. Whoever
// has the page open gets the update itself, and nobody else learns of it.
func (r *record) noteDocument(pageID string, revision int64) {
	if r.documents == nil {
		r.documents = map[string]int64{}
	}
	r.documents[pageID] = revision
}

// noteDiscussion names the work item or page whose comments the transaction changes.
func (r *record) noteDiscussion(on biz.Subject) {
	if !slices.Contains(r.discussions, on) {
		r.discussions = append(r.discussions, on)
	}
}

// noteRun names the work item of a run of an automation rule that the transaction adds or changes.
func noteRun(tx *gorm.DB, run biz.AutomationRun) {
	r := recordOf(tx)
	r.noteWorkspace(run.WorkspaceID)
	if !slices.Contains(r.runs, run.ItemID) {
		r.runs = append(r.runs, run.ItemID)
	}
}

// noteApproval names the work item of an approval request that the transaction adds or changes.
func (r *record) noteApproval(itemID string) {
	if !slices.Contains(r.approvals, itemID) {
		r.approvals = append(r.approvals, itemID)
	}
}

// noteInboxes names the users whose notifications the transaction changes.
func (r *record) noteInboxes(userIDs ...string) {
	for _, id := range userIDs {
		if !slices.Contains(r.inboxes, id) {
			r.inboxes = append(r.inboxes, id)
		}
	}
}

// noteSubscriptions names the users who began to follow the subject in the transaction, or
// stopped.
func (r *record) noteSubscriptions(on biz.Subject, userIDs ...string) {
	for _, id := range userIDs {
		r.subscriptions = append(r.subscriptions, biz.SubscriptionChange{ItemID: on.ItemID, PageID: on.PageID, UserID: id})
	}
}

// noteTime tells the user, and nobody else, to read the work item again, because their time on it
// changed. Others would learn of hours that they may not view. userID is empty for a deleted
// account.
func (r *record) noteTime(itemID, userID string) {
	if userID != "" {
		r.noteSubscriptions(biz.Subject{ItemID: itemID}, userID)
	}
}

// noteSessions names the sessions that the transaction changes. A transaction that names some has
// to name all of them.
func (r *record) noteSessions(ids ...string) { r.sessionIDs = append(r.sessionIDs, ids...) }

func noteActivities(tx *gorm.DB, recorded []biz.RecordedActivity, workspaceID string, kind biz.ActivityKind) {
	ids := make([]string, len(recorded))
	for i, a := range recorded {
		ids[i] = a.ItemID
		noteItemWebhook(tx, biz.WorkItemActivity{ID: a.ID, WorkspaceID: workspaceID, ItemID: a.ItemID, Kind: kind})
	}
	recordOf(tx).noteItems(ids...)
}

// noteItemsBefore names work items whose place or assignees the transaction is about to change
// or that it deletes, and keeps who may view them until then.
func noteItemsBefore(ctx context.Context, tx *gorm.DB, ids ...string) error {
	r := recordOf(tx)
	r.noteItems(ids...)
	if len(r.items) > biz.MaxLiveItems {
		return nil
	}
	placed, err := placedItems(ctx, tx.Statement.ConnPool, ids)
	if err != nil {
		return err
	}
	if r.before == nil {
		r.before = map[string]biz.ItemAccess{}
	}
	for id, p := range placed {
		if _, known := r.before[id]; !known {
			r.before[id] = p.ItemAccess
		}
	}
	return nil
}

// noteItemsShowing names the work items that show the title or key of one with ids: its sub-items, and
// those that refer to it in a custom field. Call it when these get another title or key, or
// come and go. Viewers of those named learn of a change even when they may not view the
// one with ids, but not of which.
func noteItemsShowing(tx *gorm.DB, workspaceID string, ids ...string) error {
	r := recordOf(tx)
	if len(ids) == 0 || len(r.items) > biz.MaxLiveItems {
		return nil
	}
	var showing []string
	// One more than can be named has the same effect as all of them.
	err := tx.Raw(`SELECT id FROM work_items WHERE workspace_id = @workspace AND deletion_id IS NULL AND id IN (
			SELECT id FROM work_items WHERE workspace_id = @workspace AND parent_id = ANY(CAST(@ids AS uuid[]))
			UNION SELECT item_id FROM work_item_field_values WHERE workspace_id = @workspace AND other_item_id = ANY(CAST(@ids AS uuid[]))
		) LIMIT @most`, map[string]any{"workspace": workspaceID, "ids": anyOf(ids), "most": biz.MaxLiveItems + 1}).Scan(&showing).Error
	r.noteItems(showing...)
	return err
}

// noteSharedView names the place of the view with id unless it is personal. Call it before a
// change that can hide the view and after one that can show it.
func noteSharedView(tx *gorm.DB, id string) error {
	var scopes []string
	err := tx.Raw(`SELECT COALESCE(CASE node.kind WHEN 'folder' THEN node.id ELSE COALESCE(node.parent_id, node.project_id) END, view.project_id, view.workspace_id)
		FROM saved_views AS view LEFT JOIN project_nodes AS node ON node.id = view.node_id
		WHERE view.id = ? AND view.personal_to IS NULL`, id).Scan(&scopes).Error
	r := recordOf(tx)
	r.views = append(r.views, scopes...)
	return err
}
