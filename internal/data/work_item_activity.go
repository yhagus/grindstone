package data

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// changeDocument is a biz.FieldChange as the database stores it.
type changeDocument struct {
	Field   string `json:"field"`
	FieldID string `json:"fieldId,omitempty"`
	Before  any    `json:"before"`
	After   any    `json:"after"`
}

// referenceDocument is a biz.NamedReference within a changeDocument.
type referenceDocument struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// itemDocument is a biz.ItemReference within a changeDocument.
type itemDocument struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Title string `json:"title"`
}

// linkDocument is a biz.LinkReference within a changeDocument.
type linkDocument struct {
	referenceDocument
	Item itemDocument `json:"item"`
}

// changeValue returns a value of a biz.FieldChange as a changeDocument holds it.
func changeValue(value any) any {
	switch value := value.(type) {
	case biz.NamedReference:
		return referenceDocument(value)
	case []biz.NamedReference:
		documents := make([]referenceDocument, len(value))
		for i, r := range value {
			documents[i] = referenceDocument(r)
		}
		return documents
	case biz.ItemReference:
		return itemDocument(value)
	case []biz.ItemReference:
		documents := make([]itemDocument, len(value))
		for i, r := range value {
			documents[i] = itemDocument(r)
		}
		return documents
	case biz.LinkReference:
		return linkDocument{referenceDocument(value.Kind), itemDocument(value.Item)}
	default:
		return value
	}
}

// laterUpdate gives a work item an updated_at that is later than the former one, at @at if
// possible.
const laterUpdate = "updated_at = GREATEST(CAST(@at AS timestamptz), updated_at + interval '1 microsecond')"

// insertActivities ends a statement with an entry of @kind for each row of source, a part of
// the same statement whose id is that of a work item. fields and changes are SQL. The
// statement returns what a biz.RecordedActivity holds, and needs @workspace, @actor and @at.
func insertActivities(source, fields, changes string) string {
	return `
		INSERT INTO work_item_activities(id, workspace_id, item_id, kind, actor_id, at, fields, changes)
		SELECT gen_random_uuid(), CAST(@workspace AS uuid), id, @kind, CAST(@actor AS uuid), CAST(@at AS timestamptz), ` + fields + ", " + changes + `
		FROM ` + source + `
		RETURNING id, item_id`
}

// changedField are the fields and changes of insertActivities for one change of @field.
// before and after are SQL.
func changedField(before, after string) (fields, changes string) {
	return "ARRAY[CAST(@field AS text)]", "jsonb_build_array(jsonb_build_object('field', CAST(@field AS text), 'before', " + before + ", 'after', " + after + "))"
}

type workItemActivity struct {
	ID, WorkspaceID, ItemID string
	Kind                    biz.ActivityKind
	ActorID                 *string
	AutomationRunID         *string
	At                      time.Time
	// Fields is an array as anyOf writes it, and Changes a list of changeDocument as JSON.
	Fields, Changes string
}

func noteItemWebhook(tx *gorm.DB, a biz.WorkItemActivity) {
	group := "work_item"
	switch a.Kind {
	case biz.ItemMoved:
		for _, change := range a.Changes {
			if change.Field == biz.StatusItemField {
				noteWebhook(tx, biz.WebhookEvent{WorkspaceID: a.WorkspaceID, EventGroup: "transition", ResourceID: a.ItemID, ItemID: a.ItemID, ActivityID: a.ID, Action: string(biz.StatusReplaced)})
				break
			}
		}
	case biz.ItemTransitioned, biz.StatusReplaced:
		group = "transition"
	case biz.ApprovalRequested, biz.ApprovalGranted, biz.ApprovalRejected, biz.ApprovalWithdrawn, biz.ApprovalInvalidated:
		group = "approval"
	case biz.ItemCommented, biz.CommentDeleted, biz.ThreadResolved, biz.ThreadReopened, biz.CommentAssigned, biz.CommentUnassigned, biz.CommentAssignmentCompleted, biz.CommentAssignmentReopened, biz.CommentConverted:
		return
	}
	noteWebhook(tx, biz.WebhookEvent{WorkspaceID: a.WorkspaceID, EventGroup: group, ResourceID: a.ItemID, ItemID: a.ItemID, ActivityID: a.ID, Action: string(a.Kind)})
}

func (w workspaceWriter) InsertActivities(ctx context.Context, activities []biz.WorkItemActivity) error {
	rows := make([]workItemActivity, len(activities))
	for n, a := range activities {
		noteItemWebhook(w.tx, a)
		fields, documents := make([]string, len(a.Changes)), make([]changeDocument, len(a.Changes))
		for i, c := range a.Changes {
			fields[i], documents[i] = c.Identity(), changeDocument{Field: c.Field, FieldID: c.FieldID, Before: changeValue(c.Before), After: changeValue(c.After)}
		}
		changes, err := json.Marshal(documents)
		if err != nil {
			return err
		}
		rows[n] = workItemActivity{ID: a.ID, WorkspaceID: a.WorkspaceID, ItemID: a.ItemID, Kind: a.Kind, ActorID: nullable(a.Actor.ID), AutomationRunID: nullable(a.Automation.RunID), At: a.At, Fields: anyOf(fields), Changes: string(changes)}
	}
	return w.tx.WithContext(ctx).CreateInBatches(&rows, 1000).Error
}

// Activities implements biz.WorkItemSnapshot.
func (s *Store) Activities(ctx context.Context, workspaceID, itemID string, view biz.ActivityView, after string, limit int) ([]biz.WorkItemActivity, error) {
	ofItem := func() *gorm.DB {
		return s.db.WithContext(ctx).Table("work_item_activities AS entry").Where("entry.workspace_id = ? AND entry.item_id = ?", workspaceID, itemID)
	}
	// Other kinds say something without their fields.
	query := ofItem().Where("(entry.kind <> ? OR ? OR entry.fields && ?::text[])", biz.ItemUpdated, view.AllFields, anyOf(view.Fields))
	if after != "" {
		var last struct {
			ID string
			At time.Time
		}
		err := ofItem().Select("entry.id, entry.at").Where("entry.id = ?", strings.ToLower(after)).Take(&last).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, biz.UnknownCursor
		}
		if err != nil {
			return nil, err
		}
		query = query.Where("(entry.at, entry.id) < (?, ?::uuid)", last.At, last.ID)
	}
	return findActivities(query.Order("entry.at DESC, entry.id DESC").Limit(limit))
}

// findActivities returns the entries that query selects as "entry".
func findActivities(query *gorm.DB) ([]biz.WorkItemActivity, error) {
	var rows []struct {
		ID, WorkspaceID, ItemID, Kind string
		ActorID, ActorName            *string
		AutomationRunID               *string
		Source                        automationSource `gorm:"embedded"`
		At                            time.Time
		Changes                       string
	}
	err := query.Select("entry.id, entry.workspace_id, entry.item_id, entry.kind, entry.actor_id, users.name AS actor_name, entry.at, entry.changes, entry.automation_run_id, " + sourceColumns).
		Joins("LEFT JOIN users ON users.id = entry.actor_id").Joins(sourceJoins("entry")).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	entries := make([]biz.WorkItemActivity, len(rows))
	for i, row := range rows {
		var changes []changeDocument
		if err := json.Unmarshal([]byte(row.Changes), &changes); err != nil {
			return nil, err
		}
		entries[i] = biz.WorkItemActivity{ID: row.ID, WorkspaceID: row.WorkspaceID, ItemID: row.ItemID, Kind: biz.ActivityKind(row.Kind),
			Actor: biz.NamedReference{ID: valueOf(row.ActorID), Name: valueOf(row.ActorName)}, Automation: row.Source.of(row.AutomationRunID), At: row.At}
		for _, c := range changes {
			entries[i].Changes = append(entries[i].Changes, biz.FieldChange(c))
		}
	}
	return entries, nil
}

// Activity returns the entry with id in the history of the work item, or biz.NotFound.
func (s *Store) Activity(ctx context.Context, workspaceID, itemID, id string) (biz.WorkItemActivity, error) {
	entries, err := findActivities(s.db.WithContext(ctx).Table("work_item_activities AS entry").Where("entry.workspace_id = ? AND entry.item_id = ? AND entry.id = ?", workspaceID, itemID, id))
	if err != nil {
		return biz.WorkItemActivity{}, err
	}
	if len(entries) == 0 {
		return biz.WorkItemActivity{}, biz.NotFound
	}
	return entries[0], nil
}

// ReplaceStatuses implements biz.WorkItems. One statement moves the work items and tells
// their history, so nothing can be in between.
func (w workspaceWriter) ReplaceStatuses(ctx context.Context, m biz.StatusMapping) ([]biz.RecordedActivity, error) {
	type mapped struct {
		FromID   string `json:"from_id"`
		FromName string `json:"from_name"`
		ToID     string `json:"to_id"`
		ToName   string `json:"to_name"`
	}
	statuses := make([]mapped, len(m.Statuses))
	for i, s := range m.Statuses {
		statuses[i] = mapped{s.From.ID, s.From.Name, s.To.ID, s.To.Name}
	}
	document, err := json.Marshal(statuses)
	if err != nil {
		return nil, err
	}
	fields, changes := changedField("jsonb_build_object('id', from_id, 'name', from_name)", "jsonb_build_object('id', to_id, 'name', to_name)")
	var recorded []biz.RecordedActivity
	tx := w.tx.WithContext(ctx)
	err = tx.Raw(`WITH mapped AS (
			SELECT * FROM jsonb_to_recordset(CAST(@statuses AS jsonb)) AS status(from_id uuid, from_name text, to_id uuid, to_name text)
		), moved AS (
			UPDATE work_items SET status_id = mapped.to_id, `+laterUpdate+`
			FROM mapped
			WHERE workspace_id = @workspace AND list_id = ANY(CAST(@lists AS uuid[])) AND status_id = mapped.from_id
			RETURNING work_items.id, mapped.*
		)`+insertActivities("moved", fields, changes), map[string]any{"statuses": string(document), "at": m.At, "workspace": m.WorkspaceID, "lists": anyOf(m.ListIDs),
		"kind": biz.StatusReplaced, "actor": m.ActorID, "field": biz.StatusItemField}).Scan(&recorded).Error
	noteActivities(tx, recorded, m.WorkspaceID, biz.StatusReplaced)
	return recorded, err
}
