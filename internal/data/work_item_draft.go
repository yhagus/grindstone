package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// savedValuesDocument is what a draft or template holds, as the database stores it. A field
// that is left out is not there.
type savedValuesDocument struct {
	StatusID *string            `json:"statusId,omitempty"`
	ParentID *string            `json:"parentId,omitempty"`
	Fields   itemValuesDocument `json:"fields"`
}

type itemValuesDocument struct {
	Title             *string                   `json:"title,omitempty"`
	TypeID            *string                   `json:"typeId,omitempty"`
	PriorityID        *string                   `json:"priorityId,omitempty"`
	Description       *string                   `json:"description,omitempty"`
	EstimateID        *string                   `json:"estimateId,omitempty"`
	LabelIDs          *[]string                 `json:"labelIds,omitempty"`
	AssigneeIDs       *[]string                 `json:"assignees,omitempty"`
	PrimaryAssigneeID *string                   `json:"primaryAssigneeId,omitempty"`
	StartDate         *string                   `json:"startDate,omitempty"`
	DueDate           *string                   `json:"dueDate,omitempty"`
	ReviewLink        *string                   `json:"reviewLink,omitempty"`
	CustomFields      map[string]biz.FieldValue `json:"customFields,omitempty"`
}

func newSavedValuesDocument(v biz.SavedItemValues) savedValuesDocument {
	return savedValuesDocument{StatusID: v.StatusID, ParentID: v.ParentID, Fields: itemValuesDocument(v.WorkItemValues)}
}

func (d savedValuesDocument) entity() biz.SavedItemValues {
	return biz.SavedItemValues{StatusID: d.StatusID, ParentID: d.ParentID, WorkItemValues: biz.WorkItemValues(d.Fields)}
}

type workItemDraft struct {
	ID, WorkspaceID, UserID string
	ListID, TemplateID      *string
	ItemValues              savedValuesDocument `gorm:"serializer:json"`
	UpdatedAt               time.Time
}

func (row workItemDraft) entity() biz.WorkItemDraft {
	return biz.WorkItemDraft{ID: row.ID, WorkspaceID: row.WorkspaceID, UserID: row.UserID, ListID: valueOf(row.ListID), TemplateID: valueOf(row.TemplateID),
		Values: row.ItemValues.entity(), UpdatedAt: row.UpdatedAt}
}

// WorkItemDraft implements biz.WorkItemDraftRepo.
func (s *Store) WorkItemDraft(ctx context.Context, workspaceID, userID, id string) (biz.WorkItemDraft, error) {
	var row workItemDraft
	err := s.db.WithContext(ctx).Where("workspace_id = ? AND user_id = ? AND id = ?", workspaceID, userID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.WorkItemDraft{}, biz.NotFound
	}
	return row.entity(), err
}

// WorkItemDrafts implements biz.WorkItemDraftRepo.
func (s *Store) WorkItemDrafts(ctx context.Context, workspaceID, userID string) ([]biz.WorkItemDraft, error) {
	var rows []workItemDraft
	err := s.db.WithContext(ctx).Select("id, workspace_id, user_id, list_id, template_id, item_values #- '{fields,description}' #- '{fields,customFields}' AS item_values, updated_at").
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Order("updated_at DESC, id DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	drafts := make([]biz.WorkItemDraft, len(rows))
	for i, row := range rows {
		drafts[i] = row.entity()
	}
	return drafts, nil
}

// WithWorkItemDraftTransaction runs fn in a transaction covering the drafts of a member.
func (s *Store) WithWorkItemDraftTransaction(ctx context.Context, fn func(biz.WorkItemDraftWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) WorkItemDraft(ctx context.Context, workspaceID, userID, id string) (biz.WorkItemDraft, error) {
	return (&Store{db: w.tx}).WorkItemDraft(ctx, workspaceID, userID, id)
}

func (w workspaceWriter) CountWorkItemDrafts(ctx context.Context, workspaceID, userID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&workItemDraft{}).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) InsertWorkItemDraft(ctx context.Context, d biz.WorkItemDraft) error {
	return w.tx.WithContext(ctx).Create(&workItemDraft{ID: d.ID, WorkspaceID: d.WorkspaceID, UserID: d.UserID, ListID: nullable(d.ListID), TemplateID: nullable(d.TemplateID),
		ItemValues: newSavedValuesDocument(d.Values)}).Error
}

func (w workspaceWriter) UpdateWorkItemDraft(ctx context.Context, d biz.WorkItemDraft) error {
	values, err := storedSavedValues(d.Values)
	if err != nil {
		return err
	}
	changes := map[string]any{"list_id": nullable(d.ListID), "template_id": nullable(d.TemplateID), "item_values": values, "updated_at": nextUpdate()}
	return w.tx.WithContext(ctx).Model(&workItemDraft{}).Where("workspace_id = ? AND id = ?", d.WorkspaceID, d.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) DeleteWorkItemDraft(ctx context.Context, d biz.WorkItemDraft) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", d.WorkspaceID, d.ID).Delete(&workItemDraft{}).Error
}
