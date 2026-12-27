package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type workItemChoice struct {
	ID, WorkspaceID, Name, Icon, Color, Description string
	Position                                        int
	CreatedAt, UpdatedAt                            time.Time
}

func (row workItemChoice) entity() biz.WorkItemChoice {
	return biz.WorkItemChoice{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Icon: row.Icon, Color: row.Color,
		Description: row.Description, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

// choiceTable returns the table of the kind. That of priorities has no description.
func choiceTable(kind biz.ChoiceKind) string {
	if kind == biz.PriorityChoice {
		return "work_item_priorities"
	}
	return "work_item_types"
}

// WorkItemChoices implements biz.WorkItemChoiceRepo.
func (s *Store) WorkItemChoices(ctx context.Context, kind biz.ChoiceKind, workspaceID string) ([]biz.WorkItemChoice, error) {
	var rows []workItemChoice
	if err := s.db.WithContext(ctx).Table(choiceTable(kind)).Where("workspace_id = ?", workspaceID).Order("position, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	choices := make([]biz.WorkItemChoice, len(rows))
	for i, row := range rows {
		choices[i] = row.entity()
	}
	return choices, nil
}

// WithWorkItemChoiceTransaction runs fn in a transaction covering the work item types and
// priorities of a workspace.
func (s *Store) WithWorkItemChoiceTransaction(ctx context.Context, fn func(biz.WorkItemChoiceWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) WorkItemChoices(ctx context.Context, kind biz.ChoiceKind, workspaceID string) ([]biz.WorkItemChoice, error) {
	return (&Store{db: w.tx}).WorkItemChoices(ctx, kind, workspaceID)
}

func (w workspaceWriter) WorkItemChoice(ctx context.Context, kind biz.ChoiceKind, workspaceID, id string) (biz.WorkItemChoice, error) {
	var row workItemChoice
	err := w.tx.WithContext(ctx).Table(choiceTable(kind)).Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.WorkItemChoice{}, biz.NotFound
	}
	return row.entity(), err
}

func (w workspaceWriter) InsertWorkItemChoice(ctx context.Context, kind biz.ChoiceKind, c biz.WorkItemChoice) error {
	tx := w.tx.WithContext(ctx)
	var position int
	err := tx.Table(choiceTable(kind)).Where("workspace_id = ?", c.WorkspaceID).Select("COALESCE(MAX(position) + 1, 0)").Scan(&position).Error
	if err != nil {
		return err
	}
	insert := tx.Table(choiceTable(kind))
	if kind == biz.PriorityChoice {
		insert = insert.Omit("Description")
	}
	return nameWriteError(insert.Create(&workItemChoice{ID: c.ID, WorkspaceID: c.WorkspaceID, Name: c.Name, Icon: c.Icon, Color: c.Color,
		Description: c.Description, Position: position}).Error, kind.NameTaken())
}

func (w workspaceWriter) UpdateWorkItemChoice(ctx context.Context, kind biz.ChoiceKind, c biz.WorkItemChoice) error {
	changes := map[string]any{"name": c.Name, "icon": c.Icon, "color": c.Color, "updated_at": nextUpdate()}
	if kind == biz.TypeChoice {
		changes["description"] = c.Description
	}
	return nameWriteError(w.tx.WithContext(ctx).Table(choiceTable(kind)).Where("workspace_id = ? AND id = ?", c.WorkspaceID, c.ID).Updates(changes).Error, kind.NameTaken())
}

func (w workspaceWriter) ArrangeWorkItemChoices(ctx context.Context, kind biz.ChoiceKind, workspaceID string, ids []string) error {
	return w.tx.WithContext(ctx).Exec(`UPDATE `+choiceTable(kind)+` AS choice SET position = place.number - 1
		FROM unnest(?::uuid[]) WITH ORDINALITY AS place (id, number)
		WHERE choice.workspace_id = ? AND choice.id = place.id`, anyOf(ids), workspaceID).Error
}

func (w workspaceWriter) IsOnlyTypeOfProject(ctx context.Context, workspaceID, typeID string) (bool, error) {
	var only bool
	err := w.tx.WithContext(ctx).Raw(`SELECT EXISTS (
		SELECT FROM project_work_item_types WHERE workspace_id = ?
		GROUP BY project_id HAVING count(*) = 1 AND bool_or(type_id = ?))`, workspaceID, typeID).Scan(&only).Error
	return only, err
}

func (w workspaceWriter) DeleteWorkItemChoice(ctx context.Context, kind biz.ChoiceKind, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Table(choiceTable(kind)).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&workItemChoice{}).Error
}

func (w workspaceWriter) MarkWorkItemCatalogsSeeded(ctx context.Context, workspaceID string) error {
	return w.tx.WithContext(ctx).Table("workspaces").Where("id = ?", workspaceID).Update("work_item_catalogs_seeded_at", time.Now().UTC()).Error
}
