package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type intakeForm struct {
	ID, WorkspaceID, ProjectID string
	ListID                     *string
	Name, Description          string
	Attachments                biz.AttachmentRule
	ArchivedAt                 *time.Time
	CreatedAt, UpdatedAt       time.Time
}

func (row intakeForm) entity() biz.IntakeForm {
	return biz.IntakeForm{ID: row.ID, WorkspaceID: row.WorkspaceID, ProjectID: row.ProjectID, Name: row.Name, Description: row.Description, ListID: valueOf(row.ListID),
		Attachments: row.Attachments, ArchivedAt: row.ArchivedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

// intakeQuestion is a row of intake_questions. Type and Config are nil for a question with a field.
type intakeQuestion struct {
	ID, WorkspaceID, FormID string
	Position                int
	Type                    *biz.FieldType
	Config                  *fieldConfigDocument `gorm:"serializer:json"`
	FieldID                 *string
	Label, Help             string
	IsRequired              bool
	DefaultValue            *string
}

// WithIntakeFormReader implements biz.IntakeFormRepo.
func (s *Store) WithIntakeFormReader(ctx context.Context, fn func(biz.IntakeFormReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithIntakeFormTransaction runs fn in a transaction covering the intake forms of a project.
func (s *Store) WithIntakeFormTransaction(ctx context.Context, fn func(biz.IntakeFormWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// IntakeForms implements biz.IntakeFormReader.
func (s *Store) IntakeForms(ctx context.Context, workspaceID, projectID string, archived bool, limit int) ([]biz.IntakeForm, error) {
	db := s.db.WithContext(ctx)
	latest := db.Model(&intakeForm{}).Select("id").Where("workspace_id = ? AND project_id = ? AND (archived_at IS NOT NULL) = ?", workspaceID, projectID, archived).
		Order("archived_at DESC, id DESC").Limit(limit)
	return findIntakeForms(db, "id IN (?)", latest)
}

// ProjectLists implements biz.IntakeFormReader.
func (s *Store) ProjectLists(ctx context.Context, workspaceID, projectID string, ids []string) ([]biz.Node, error) {
	var rows []projectNode
	err := projectNodes(s.db.WithContext(ctx), workspaceID).Where("project_id = ? AND kind = ? AND id = ANY(?::uuid[])", projectID, biz.ListNode, anyOf(ids)).Find(&rows).Error
	lists := make([]biz.Node, len(rows))
	for i, row := range rows {
		lists[i] = row.entity()
	}
	return lists, err
}

// IntakeForm implements biz.IntakeFormReader.
func (s *Store) IntakeForm(ctx context.Context, workspaceID, projectID, id string) (biz.IntakeForm, error) {
	found, err := findIntakeForms(s.db.WithContext(ctx), "workspace_id = ? AND project_id = ? AND id = ?", workspaceID, projectID, id)
	if err != nil {
		return biz.IntakeForm{}, err
	}
	if len(found) == 0 {
		return biz.IntakeForm{}, biz.NotFound
	}
	return found[0], nil
}

// IntakeFormProject implements biz.IntakeFormReader.
func (s *Store) IntakeFormProject(ctx context.Context, workspaceID, id string) (string, error) {
	var row intakeForm
	err := s.db.WithContext(ctx).Select("project_id").Where("workspace_id = ? AND id = ?", workspaceID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", biz.NotFound
	}
	return row.ProjectID, err
}

// findIntakeForms returns the forms for which the condition on intake_forms holds, by name.
func findIntakeForms(db *gorm.DB, condition string, args ...any) ([]biz.IntakeForm, error) {
	var rows []intakeForm
	if err := db.Where(condition, args...).Order("name, id").Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	forms, ids, index := make([]biz.IntakeForm, len(rows)), make([]string, len(rows)), make(map[string]int, len(rows))
	for i, row := range rows {
		forms[i], ids[i], index[row.ID] = row.entity(), row.ID, i
	}
	fresh := db.Session(&gorm.Session{NewDB: true})
	var questions []intakeQuestion
	if err := fresh.Where("form_id = ANY(?::uuid[])", anyOf(ids)).Order("form_id, position").Find(&questions).Error; err != nil {
		return nil, err
	}
	var bound []string
	for _, q := range questions {
		if q.FieldID != nil {
			bound = append(bound, *q.FieldID)
		}
	}
	var defined []customField
	if err := fresh.Where("workspace_id = ? AND id = ANY(?::uuid[])", rows[0].WorkspaceID, anyOf(bound)).Find(&defined).Error; err != nil {
		return nil, err
	}
	fields := make(map[string]biz.CustomField, len(defined))
	for _, row := range defined {
		fields[row.ID] = row.entity()
	}
	for _, row := range questions {
		q := biz.IntakeQuestion{ID: row.ID, FieldID: valueOf(row.FieldID), Label: row.Label, Help: row.Help, Required: row.IsRequired}
		if row.Type != nil {
			q.Type, q.Config = *row.Type, row.Config.entity()
		} else {
			q.Type, q.Config = fields[q.FieldID].Type, fields[q.FieldID].Config
		}
		var err error
		if q.Default, err = decodeValue(row.DefaultValue); err != nil {
			return nil, err
		}
		f := &forms[index[row.FormID]]
		f.Questions = append(f.Questions, q)
	}
	return forms, nil
}

func (w workspaceWriter) IntakeForms(ctx context.Context, workspaceID, projectID string, archived bool, limit int) ([]biz.IntakeForm, error) {
	return (&Store{db: w.tx}).IntakeForms(ctx, workspaceID, projectID, archived, limit)
}

func (w workspaceWriter) ProjectLists(ctx context.Context, workspaceID, projectID string, ids []string) ([]biz.Node, error) {
	return (&Store{db: w.tx}).ProjectLists(ctx, workspaceID, projectID, ids)
}

func (w workspaceWriter) CountIntakeForms(ctx context.Context, workspaceID, projectID string) (int, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&intakeForm{}).Where("workspace_id = ? AND project_id = ? AND archived_at IS NULL", workspaceID, projectID).Count(&count).Error
	return int(count), err
}

func (w workspaceWriter) IntakeForm(ctx context.Context, workspaceID, projectID, id string) (biz.IntakeForm, error) {
	return (&Store{db: w.tx}).IntakeForm(ctx, workspaceID, projectID, id)
}

func (w workspaceWriter) IntakeFormProject(ctx context.Context, workspaceID, id string) (string, error) {
	return (&Store{db: w.tx}).IntakeFormProject(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertIntakeForm(ctx context.Context, f biz.IntakeForm) error {
	err := w.tx.WithContext(ctx).Create(&intakeForm{ID: f.ID, WorkspaceID: f.WorkspaceID, ProjectID: f.ProjectID, ListID: nullable(f.ListID), Name: f.Name,
		Description: f.Description, Attachments: f.Attachments}).Error
	if err != nil {
		return err
	}
	return w.insertIntakeQuestions(ctx, f)
}

func (w workspaceWriter) UpdateIntakeForm(ctx context.Context, f biz.IntakeForm) error {
	err := w.changeIntakeForm(ctx, f, map[string]any{"list_id": nullable(f.ListID), "name": f.Name, "description": f.Description, "attachments": f.Attachments})
	if err != nil {
		return err
	}
	if err := w.tx.WithContext(ctx).Where("workspace_id = ? AND form_id = ?", f.WorkspaceID, f.ID).Delete(&intakeQuestion{}).Error; err != nil {
		return err
	}
	return w.insertIntakeQuestions(ctx, f)
}

// insertIntakeQuestions stores the questions of f, which has none yet.
func (w workspaceWriter) insertIntakeQuestions(ctx context.Context, f biz.IntakeForm) error {
	if len(f.Questions) == 0 {
		return nil
	}
	rows := make([]intakeQuestion, len(f.Questions))
	for i, q := range f.Questions {
		value, err := encodeValue(q.Default)
		if err != nil {
			return err
		}
		rows[i] = intakeQuestion{ID: q.ID, WorkspaceID: f.WorkspaceID, FormID: f.ID, Position: i, FieldID: nullable(q.FieldID), Label: q.Label, Help: q.Help,
			IsRequired: q.Required, DefaultValue: value}
		if q.FieldID == "" {
			rows[i].Type, rows[i].Config = &q.Type, new(newFieldConfigDocument(q.Config))
		}
	}
	return w.tx.WithContext(ctx).Create(&rows).Error
}

func (w workspaceWriter) ArchiveIntakeForm(ctx context.Context, f biz.IntakeForm, since *time.Time) error {
	return w.changeIntakeForm(ctx, f, map[string]any{"archived_at": since})
}

// changeIntakeForm stores the columns in changes and makes updated_at later.
func (w workspaceWriter) changeIntakeForm(ctx context.Context, f biz.IntakeForm, changes map[string]any) error {
	changes["updated_at"] = nextUpdate()
	return w.tx.WithContext(ctx).Model(&intakeForm{}).Where("workspace_id = ? AND id = ?", f.WorkspaceID, f.ID).UpdateColumns(changes).Error
}

func (w workspaceWriter) IsFieldAsked(ctx context.Context, f biz.CustomField) (bool, error) {
	var asked bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM intake_questions WHERE workspace_id = ? AND field_id = ?)", f.WorkspaceID, f.ID).Scan(&asked).Error
	return asked, err
}
