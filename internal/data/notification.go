package data

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// WithNotificationSnapshot implements biz.NotificationRepo.
func (s *Store) WithNotificationSnapshot(ctx context.Context, fn func(biz.NotificationReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// Followers implements biz.NotificationReader.
func (s *Store) Followers(ctx context.Context, on biz.Subject) ([]string, error) {
	var ids []string
	table, column := subscriptions(on)
	err := s.db.WithContext(ctx).Table(table).Where(column+" = ? AND is_following", on.SubjectID()).Order("user_id").Pluck("user_id", &ids).Error
	return ids, err
}

// ThreadAuthors implements biz.NotificationReader.
func (s *Store) ThreadAuthors(ctx context.Context, threadID string) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Table("work_item_comments").Distinct("author_id").Where("(id = ? OR root_id = ?) AND author_id IS NOT NULL", threadID, threadID).Scan(&ids).Error
	return ids, err
}

// FollowMentioned implements biz.NotificationRepo.
func (s *Store) FollowMentioned(ctx context.Context, workspaceID string, on biz.Subject, userIDs []string) error {
	return follow(s.db.WithContext(ctx), workspaceID, on, userIDs...)
}

// lockInboxes returns those of the users who are members of the workspace. Until tx ends, their
// memberships last and nobody else changes their notifications in the workspace, except
// for a deletion of the source. So the notifications of one recipient are committed in the order of created_at,
// and whoever sees one has seen every earlier one.
func lockInboxes(tx *gorm.DB, workspaceID string, userIDs ...string) ([]string, error) {
	var members []string
	err := tx.Raw(`SELECT user_id FROM workspace_memberships WHERE workspace_id = ? AND user_id = ANY(?::uuid[])
		ORDER BY user_id FOR NO KEY UPDATE`, workspaceID, anyOf(userIDs)).Scan(&members).Error
	return members, err
}

// InsertNotifications implements biz.NotificationRepo.
func (s *Store) InsertNotifications(ctx context.Context, workspaceID string, notifications []biz.Notification) error {
	recipients := make([]string, len(notifications))
	var actors []string
	for i, n := range notifications {
		recipients[i] = n.UserID
		if n.Source.ActorID != "" {
			actors = append(actors, n.Source.ActorID)
		}
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Users come before memberships, as lockSettings says. An account that ended leaves no actor.
		if err := (workspaceWriter{tx}).LockUsers(ctx, actors...); err != nil {
			return err
		}
		members, err := lockInboxes(tx, workspaceID, recipients...)
		if err != nil {
			return err
		}
		recordOf(tx).noteWorkspace(workspaceID)
		for _, n := range notifications {
			if !slices.Contains(members, n.UserID) {
				continue
			}
			about := n.Source
			// The clock is read after the wait for the lock.
			created := tx.Exec(`INSERT INTO notifications(id, workspace_id, user_id, kind, event_key, group_key, item_id, page_id, comment_id, activity_id, reminder_id, change, fields, due_date, email, actor_id, automation_run_id, approval_id, approval_submission, approval_step, request_id, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?::text[], ?::date, ?, (SELECT id FROM users WHERE id = ?), ?, ?, NULLIF(?, 0), ?, ?, clock_timestamp())
				ON CONFLICT (user_id, event_key) DO NOTHING`, n.ID, workspaceID, n.UserID, n.Kind, n.EventKey, n.GroupKey, nullable(about.ItemID), nullable(about.PageID), nullable(about.CommentID),
				nullable(about.ActivityID), nullable(about.ReminderID), nullable(string(about.Change)), anyOf(n.Fields), nullable(about.DueDate), n.Email, nullable(about.ActorID), nullable(about.RunID), nullable(about.ApprovalID), about.Submission, about.Step, nullable(about.RequestID))
			if created.Error != nil {
				return created.Error
			}
			if created.RowsAffected == 0 {
				continue
			}
			recordOf(tx).noteInboxes(n.UserID)
			if len(n.Deliveries) > 0 {
				if err := (outboxWriter{tx}).InsertOutboxEvents(ctx, n.Deliveries); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// WithInboxSnapshot implements biz.InboxRepo.
func (s *Store) WithInboxSnapshot(ctx context.Context, fn func(biz.InboxSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// PlacedItems implements biz.InboxSnapshot.
func (s *Store) PlacedItems(ctx context.Context, ids []string) (map[string]biz.PlacedItem, error) {
	return placedItems(ctx, s.db.Statement.ConnPool, ids)
}

// AttachedFiles implements biz.InboxSnapshot.
func (s *Store) AttachedFiles(ctx context.Context, workspaceID string, ids []string) (map[string][]biz.NamedReference, error) {
	var rows []struct{ OwnerID, ID, Name string }
	err := s.db.WithContext(ctx).Raw(`SELECT attachment.owner_id, attachment.id, attachment.name FROM (
			SELECT id, workspace_id, file_id, name, item_id AS owner_id FROM work_item_attachments
			UNION ALL SELECT id, workspace_id, file_id, name, page_id FROM page_attachments
		) AS attachment JOIN stored_files AS file ON file.id = attachment.file_id AND file.completed_at IS NOT NULL
		WHERE attachment.workspace_id = ? AND attachment.id = ANY(?::uuid[])`, workspaceID, anyOf(ids)).Scan(&rows).Error
	files := map[string][]biz.NamedReference{}
	for _, row := range rows {
		files[row.OwnerID] = append(files[row.OwnerID], biz.NamedReference{ID: row.ID, Name: row.Name})
	}
	return files, err
}

// inViews is SQL for whether a row of reachedNotifications is in each view.
var inViews = map[biz.InboxView]string{
	biz.SnoozedInbox:  "archived_at IS NULL AND snoozed_until > CURRENT_TIMESTAMP",
	biz.ArchivedInbox: "archived_at IS NOT NULL",
	biz.UnreadInbox:   isCurrent + " AND read_at IS NULL",
	biz.AllInbox:      isCurrent,
}

const isCurrent = "archived_at IS NULL AND (snoozed_until <= CURRENT_TIMESTAMP) IS NOT FALSE"

// inView returns SQL for whether a row of reachedNotifications is in v.
func inView(v biz.InboxView) string {
	if kind := v.Kind(); kind != "" {
		// The kinds are constants.
		return isCurrent + " AND kind = '" + string(kind) + "'"
	}
	return inViews[v]
}

// reachedNotifications selects the notifications of the actor in the workspace whose source
// they may view now, archived ones included. fields are the changed fields among those of the
// notification that they may view, with commas between them, and surfaced_at is the moment of
// biz.InboxPosition. Everything that reads or changes an inbox starts here, so nothing else
// can have an influence on what a member sees or counts.
func reachedNotifications(db *gorm.DB, actor biz.Actor, workspaceID string) (*gorm.DB, error) {
	var named []struct {
		Field string
		// Key is that of a custom field that still exists.
		Key *string
	}
	err := db.Raw(`SELECT named.field, custom_fields.key FROM (
			SELECT DISTINCT unnest(fields) AS field FROM notifications WHERE workspace_id = ? AND user_id = ?
		) AS named LEFT JOIN custom_fields ON custom_fields.workspace_id = ? AND custom_fields.id::text = named.field
		ORDER BY named.field`, workspaceID, actor.UserID, workspaceID).Scan(&named).Error
	if err != nil {
		return nil, err
	}
	access := workItemAccess
	access.ViewField = biz.ViewWorkItemField
	access.Fields, access.Targets, access.Args = map[string]string{}, map[string]string{}, map[string]any{}
	access.Where = "record.id IN (SELECT item_id FROM notifications WHERE workspace_id = @workspace AND user_id = @user)"
	var shown, viewed []string
	for i, n := range named {
		if biz.ShownItemField(n.Field) {
			shown = append(shown, n.Field)
			continue
		}
		column, name := fmt.Sprintf("viewed_%d", i), fmt.Sprintf("named_%d", i)
		access.Fields[column], access.Args[name] = "CAST(@"+name+" AS text)", n.Field
		// Nobody has a grant for one field that is gone, but some have one for all fields.
		access.Targets[column] = n.Field
		if n.Key != nil {
			access.Targets[column] = *n.Key
		}
		viewed = append(viewed, "item."+column)
	}
	return db.Raw(`SELECT notification.*, GREATEST(notification.created_at, notification.snoozed_until) AS surfaced_at,
			array_to_string(ARRAY(SELECT field FROM unnest(notification.fields) WITH ORDINALITY AS told(field, place) WHERE field = ANY(seen.fields) ORDER BY place), ',') AS seen_fields
		FROM notifications AS notification
		LEFT JOIN (?) AS item ON item.id = notification.item_id
		CROSS JOIN LATERAL (SELECT ?::text[] || ARRAY[`+strings.Join(viewed, ", ")+`]::text[] AS fields) AS seen
		WHERE notification.workspace_id = ? AND notification.user_id = ?
			AND (notification.page_id IS NULL OR notification.page_id IN (?))
			AND (notification.request_id IS NULL OR notification.request_id IN (?))
			AND (notification.item_id IS NULL OR item.id IS NOT NULL AND (notification.fields = '{}' OR notification.fields && array_remove(seen.fields, NULL)))
			AND (notification.comment_id IS NULL OR EXISTS (SELECT FROM work_item_comments WHERE id = notification.comment_id AND deleted_at IS NULL))
			AND (notification.due_date IS NULL OR EXISTS (SELECT FROM work_items WHERE id = notification.item_id AND due_date = notification.due_date))`,
		VisibleRecords(db, actor, workspaceID, access), anyOf(shown), workspaceID, actor.UserID, VisiblePages(db, actor, workspaceID), notifiedRequests(db, actor, workspaceID)), nil
}

// notifiedRequests selects the IDs of the intake requests that the actor may read among those of their
// notifications: their own, and those of the projects whose requests they may review.
func notifiedRequests(db *gorm.DB, actor biz.Actor, workspaceID string) *gorm.DB {
	reviewed := VisibleRecords(db, actor, workspaceID, RecordAccess{
		Table: "(SELECT id, workspace_id, project_id AS scope_id FROM intake_requests)",
		View:  biz.ViewIntake,
		Where: "record.id IN (SELECT request_id FROM notifications WHERE workspace_id = @workspace AND user_id = @user)",
	})
	return db.Raw("SELECT id FROM (?) AS reviewed UNION SELECT id FROM (?) AS own", reviewed,
		intakeRequests(db.Session(&gorm.Session{NewDB: true}), workspaceID).Select("request.id").Where("request.submitted_by = ?", actor.UserID))
}

// excerptSource is how much of the text of a page is read for an excerpt, which can be mostly spaces.
const excerptSource = 1000

// inboxRow is a notification within its entry.
type inboxRow struct {
	ID, Kind, GroupKey      string
	ActorID, ActorName      *string
	AutomationRunID         *string
	Source                  automationSource `gorm:"embedded"`
	ItemID, Key, Title      *string
	PageID, PageTitle       *string
	ProjectID, DueOn        *string
	CommentID, ThreadID     *string
	ReminderID              *string
	RequestID, RequestTitle *string
	TriageKind              biz.TriageKind
	TriageName              string
	ApprovalID              *string
	ApprovalSubmission      int
	ApprovalStep            *int
	SubmissionState         biz.SubmissionState
	FromStatusName          string
	ToStatusName            string
	Change                  *string
	SeenFields              string
	StatusBefore            *string
	StatusAfter             *string
	Text                    *string
	AsleepUntil             *time.Time
	ReadAt, ArchivedAt      *time.Time
	CreatedAt, SurfacedAt   time.Time
	Total, Unread           int
}

func (row inboxRow) entity() biz.InboxNotification {
	n := biz.InboxNotification{ID: row.ID, Kind: biz.NotificationKind(row.Kind), Actor: biz.NamedReference{ID: valueOf(row.ActorID), Name: valueOf(row.ActorName)}, Automation: row.Source.of(row.AutomationRunID),
		ReminderID: valueOf(row.ReminderID),
		Item:       biz.ItemReference{ID: valueOf(row.ItemID), Key: valueOf(row.Key), Title: valueOf(row.Title)}, Page: biz.NamedReference{ID: valueOf(row.PageID), Name: valueOf(row.PageTitle)}, CommentID: valueOf(row.CommentID), ThreadID: valueOf(row.ThreadID),
		ProjectID: valueOf(row.ProjectID), DueDate: valueOf(row.DueOn),
		Change: biz.ActivityKind(valueOf(row.Change)), StatusBefore: valueOf(row.StatusBefore), StatusAfter: valueOf(row.StatusAfter), Text: valueOf(row.Text),
		SnoozedUntil: row.AsleepUntil, IsRead: row.ReadAt != nil, IsArchived: row.ArchivedAt != nil, CreatedAt: row.CreatedAt}
	if row.ApprovalID != nil {
		n.Approval = &biz.NotifiedApproval{RequestID: *row.ApprovalID, Submission: row.ApprovalSubmission, Step: row.ApprovalStep, State: row.SubmissionState, From: row.FromStatusName, To: row.ToStatusName}
	}
	if row.RequestID != nil {
		n.Request = &biz.NotifiedRequest{IntakeRequestReference: biz.IntakeRequestReference{ID: *row.RequestID, ProjectID: valueOf(row.ProjectID), Title: valueOf(row.RequestTitle)},
			Status: biz.TriageStatus{Kind: row.TriageKind, Name: row.TriageName}}
	}
	if row.SeenFields != "" {
		n.Fields = strings.Split(row.SeenFields, ",")
	}
	return n
}

// InboxEntries implements biz.InboxSnapshot.
func (s *Store) InboxEntries(ctx context.Context, actor biz.Actor, workspaceID string, page biz.InboxPage) ([]biz.InboxEntry, error) {
	db := s.db.WithContext(ctx)
	reached, err := reachedNotifications(db, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	chosen := db.Table("(?) AS reached", reached).Where(inView(page.View))
	if page.Until != nil {
		chosen = chosen.Where("surfaced_at <= ?::timestamptz", *page.Until)
	}
	if page.NotificationID != "" {
		chosen = chosen.Where("id = ?", page.NotificationID)
	}
	if page.Digest != nil {
		chosen = chosen.Where("email = ? AND created_at > ?::timestamptz AND created_at <= ?::timestamptz", biz.DailyDelivery, page.Digest.Since, page.Digest.Until)
	}
	numbered := db.Table("(?) AS chosen", chosen).Select(`chosen.*, row_number() OVER (PARTITION BY group_key ORDER BY surfaced_at DESC, id DESC) AS place,
		count(*) OVER (PARTITION BY group_key) AS total, count(*) FILTER (WHERE read_at IS NULL) OVER (PARTITION BY group_key) AS unread`)
	heads := db.Table("numbered").Select("group_key, surfaced_at, id").Where("place = 1")
	if page.After != nil {
		heads = heads.Where("(surfaced_at, id) < (?::timestamptz, ?::uuid)", page.After.At, page.After.ID)
	}
	var rows []inboxRow
	err = db.Raw(`WITH numbered AS (?), heads AS (?)
		SELECT numbered.*, CASE WHEN numbered.snoozed_until > CURRENT_TIMESTAMP THEN numbered.snoozed_until END AS asleep_until, actor.name AS actor_name, `+sourceColumns+`, item.key, item.title, page.title AS page_title, COALESCE(described.project_id, page.project_id, asked.project_id) AS project_id, asked.title AS request_title, asked.status AS triage_kind, triage.name AS triage_name, to_char(numbered.due_date, 'YYYY-MM-DD') AS due_on, COALESCE(comment.root_id, comment.id) AS thread_id,
			CASE WHEN comment.id IS NOT NULL THEN comment.body WHEN numbered.kind = @mention AND numbered.page_id IS NOT NULL THEN left(written.text, @excerpt) WHEN numbered.kind = @mention THEN described.description END AS text,
			status.before ->> 'name' AS status_before, status.after ->> 'name' AS status_after,
			submission.state AS submission_state, request.from_status_name, request.to_status_name
		FROM heads JOIN numbered ON numbered.group_key = heads.group_key AND numbered.place <= @latest
		LEFT JOIN users AS actor ON actor.id = numbered.actor_id
		`+sourceJoins("numbered")+`
		LEFT JOIN (?) AS item ON item.id = numbered.item_id
		LEFT JOIN work_items AS described ON described.id = numbered.item_id
		LEFT JOIN pages AS page ON page.id = numbered.page_id
		LEFT JOIN page_texts AS written ON written.page_id = numbered.page_id
		LEFT JOIN work_item_comments AS comment ON comment.id = numbered.comment_id
		LEFT JOIN intake_requests AS asked ON asked.id = numbered.request_id
		LEFT JOIN triage_statuses AS triage ON triage.workspace_id = asked.workspace_id AND triage.kind = asked.status
		LEFT JOIN approval_requests AS request ON request.id = numbered.approval_id
		LEFT JOIN approval_submissions AS submission ON submission.request_id = numbered.approval_id AND submission.number = numbered.approval_submission
		LEFT JOIN LATERAL (
			SELECT told.before, told.after FROM work_item_activities AS entry, jsonb_to_recordset(entry.changes) AS told(field text, before jsonb, after jsonb)
			WHERE numbered.kind = @status AND entry.id = numbered.activity_id AND told.field = @field
		) AS status ON true
		ORDER BY heads.surfaced_at DESC, heads.id DESC, numbered.place`, numbered, heads.Order("surfaced_at DESC, id DESC").Limit(page.Limit), keyedWorkItems(db),
		map[string]any{"mention": biz.MentionNotification, "status": biz.StatusNotification, "field": biz.StatusItemField, "latest": page.Latest, "excerpt": excerptSource}).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	var entries []biz.InboxEntry
	for _, row := range rows {
		if n := len(entries); n == 0 || entries[n-1].GroupKey != row.GroupKey {
			entries = append(entries, biz.InboxEntry{GroupKey: row.GroupKey, Count: row.Total, Unread: row.Unread, Position: biz.InboxPosition{At: row.SurfacedAt, ID: row.ID}})
		}
		last := &entries[len(entries)-1]
		last.Latest = append(last.Latest, row.entity())
	}
	return entries, nil
}

// InboxCounts implements biz.InboxSnapshot.
func (s *Store) InboxCounts(ctx context.Context, actor biz.Actor, workspaceID string) (map[biz.InboxView]int, error) {
	db := s.db.WithContext(ctx)
	reached, err := reachedNotifications(db, actor, workspaceID)
	if err != nil {
		return nil, err
	}
	views := make([]string, len(biz.InboxViews))
	for i, v := range biz.InboxViews {
		views[i] = "SELECT '" + string(v) + "' AS view, count(*) AS unread FROM unread WHERE " + inView(v)
	}
	var rows []struct {
		View   biz.InboxView
		Unread int
	}
	err = db.Raw("WITH unread AS MATERIALIZED (SELECT * FROM (?) AS reached WHERE read_at IS NULL) "+strings.Join(views, " UNION ALL "), reached).Scan(&rows).Error
	counts := make(map[biz.InboxView]int, len(rows))
	for _, row := range rows {
		counts[row.View] = row.Unread
	}
	return counts, err
}

// ChangeInbox implements biz.InboxRepo.
func (s *Store) ChangeInbox(ctx context.Context, actor biz.Actor, workspaceID string, selected biz.InboxSelection, c biz.InboxChange) error {
	changes := map[string]any{}
	for column, set := range map[string]*bool{"read_at": c.Read, "archived_at": c.Archived} {
		switch {
		case set == nil:
		case *set:
			changes[column] = gorm.Expr("COALESCE(" + column + ", CURRENT_TIMESTAMP)")
		default:
			changes[column] = nil
		}
	}
	if c.Snooze != nil {
		changes["snoozed_until"] = c.Snooze.Until
	}
	if len(changes) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockInboxes(tx, workspaceID, actor.UserID); err != nil {
			return err
		}
		reached, err := reachedNotifications(tx, actor, workspaceID)
		if err != nil {
			return err
		}
		chosen := tx.Table("(?) AS reached", reached).Select("id").Where("id = ANY(?::uuid[]) OR (?)", anyOf(selected.IDs), inEntries(selected).expression())
		// A row that somebody else holds goes with its source.
		free := tx.Table("notifications").Select("id").Where("id IN (?)", chosen).Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
		changed := tx.Table("notifications").Where("id IN (?)", free).UpdateColumns(changes)
		if changed.RowsAffected > 0 {
			recordOf(tx).noteWorkspace(workspaceID)
			recordOf(tx).noteInboxes(actor.UserID)
		}
		return changed.Error
	})
}

// inEntries returns the condition for what selected names besides single notifications.
func inEntries(selected biz.InboxSelection) fragment {
	if !selected.All && len(selected.GroupKeys) == 0 {
		return fragment{sql: "false"}
	}
	conditions := []fragment{{sql: inView(selected.View)}}
	if !selected.All {
		conditions = append(conditions, fragment{"group_key = ANY(?::text[])", []any{anyOf(selected.GroupKeys)}})
	}
	if selected.Until != nil {
		conditions = append(conditions, fragment{"surfaced_at <= ?::timestamptz", []any{*selected.Until}})
	}
	return combined(conditions, " AND ", "true")
}
