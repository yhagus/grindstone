package data

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type intakeRequest struct {
	ID, WorkspaceID, ProjectID, FormID, FormName    string
	ListID                                          *string
	ListName, ListScopeID, Title                    string
	Answers                                         []intakeAnswerDocument `gorm:"serializer:json"`
	Attachments                                     biz.AttachmentRule
	SubmittedBy                                     *string
	RequestKey                                      string
	IsAnonymous                                     bool
	DraftToken                                      *string
	CreatedAt                                       time.Time
	SubmittedAt                                     *time.Time
	Status                                          biz.TriageKind
	UpdatedAt                                       time.Time
	SnoozedUntil                                    *time.Time
	DuplicateRequestID, DuplicateItemID, WorkItemID *string
}

// intakeAnswerDocument is an answer with its question as the database stores them.
type intakeAnswerDocument struct {
	QuestionID string              `json:"questionId"`
	FieldID    string              `json:"fieldId,omitempty"`
	Type       biz.FieldType       `json:"type"`
	Config     fieldConfigDocument `json:"config"`
	Label      string              `json:"label"`
	Help       string              `json:"help,omitempty"`
	IsRequired bool                `json:"isRequired,omitempty"`
	Value      json.RawMessage     `json:"value,omitempty"`
}

// foundIntakeRequest is a request with the name of its author, its status as the workspace names it and
// the scope that decides who reaches its list now.
type foundIntakeRequest struct {
	Request                           intakeRequest `gorm:"embedded"`
	SubmitterName                     *string
	ScopeID                           string
	StatusID, StatusName, StatusColor string
}

func (row foundIntakeRequest) entity() (biz.IntakeRequest, error) {
	r := row.Request
	q := biz.IntakeRequest{ID: r.ID, WorkspaceID: r.WorkspaceID, ProjectID: r.ProjectID, Title: r.Title, Form: biz.NamedReference{ID: r.FormID, Name: r.FormName},
		Destination: biz.NamedReference{ID: valueOf(r.ListID), Name: r.ListName}, DestinationScopeID: row.ScopeID, Attachments: r.Attachments,
		SubmittedBy: biz.NamedReference{ID: valueOf(r.SubmittedBy), Name: valueOf(row.SubmitterName)}, Anonymous: r.IsAnonymous, DraftToken: valueOf(r.DraftToken), CreatedAt: r.CreatedAt, SubmittedAt: r.SubmittedAt,
		Status: biz.TriageStatus{ID: row.StatusID, WorkspaceID: r.WorkspaceID, Kind: r.Status, Name: row.StatusName, Color: row.StatusColor}, UpdatedAt: r.UpdatedAt, SnoozedUntil: r.SnoozedUntil,
		DuplicateRequestID: valueOf(r.DuplicateRequestID), DuplicateItemID: valueOf(r.DuplicateItemID), WorkItemID: valueOf(r.WorkItemID)}
	for _, a := range r.Answers {
		answer := biz.IntakeAnswer{Question: biz.IntakeQuestion{ID: a.QuestionID, FieldID: a.FieldID, Type: a.Type, Config: a.Config.entity(), Label: a.Label, Help: a.Help, Required: a.IsRequired}}
		if len(a.Value) > 0 {
			if err := json.Unmarshal(a.Value, &answer.Value); err != nil {
				return biz.IntakeRequest{}, err
			}
		}
		q.Answers = append(q.Answers, answer)
	}
	return q, nil
}

// WithIntakeRequestReader implements biz.IntakeRequestRepo.
func (s *Store) WithIntakeRequestReader(ctx context.Context, fn func(biz.IntakeRequestReader) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithIntakeRequestTransaction runs fn in a transaction covering the intake requests of a project.
func (s *Store) WithIntakeRequestTransaction(ctx context.Context, fn func(biz.IntakeRequestWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// intakeRequests selects the requests of the workspace as "request", except those of projects in the
// Trash.
func intakeRequests(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("intake_requests AS request").
		Joins("JOIN projects ON projects.id = request.project_id AND projects.deletion_id IS NULL").
		Where("request.workspace_id = ?", workspaceID)
}

// findIntakeRequests returns what query, which starts with intakeRequests, selects. columns are those
// of the request.
func findIntakeRequests(query *gorm.DB, columns string) ([]biz.IntakeRequest, error) {
	var rows []foundIntakeRequest
	err := query.Select(columns + ", users.name AS submitter_name, COALESCE(node.parent_id, node.project_id, request.list_scope_id) AS scope_id, triage.id AS status_id, triage.name AS status_name, triage.color AS status_color").
		Joins("JOIN triage_statuses AS triage ON triage.workspace_id = request.workspace_id AND triage.kind = request.status").
		Joins("LEFT JOIN users ON users.id = request.submitted_by").
		Joins("LEFT JOIN project_nodes AS node ON node.id = request.list_id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	requests := make([]biz.IntakeRequest, len(rows))
	for i, row := range rows {
		if requests[i], err = row.entity(); err != nil {
			return nil, err
		}
	}
	return requests, nil
}

// IntakeRequest implements biz.IntakeRequestReader.
func (s *Store) IntakeRequest(ctx context.Context, workspaceID, id string) (biz.IntakeRequest, error) {
	found, err := findIntakeRequests(intakeRequests(s.db.WithContext(ctx), workspaceID).Where("request.id = ?", id), "request.*")
	if err != nil {
		return biz.IntakeRequest{}, err
	}
	if len(found) == 0 {
		return biz.IntakeRequest{}, biz.NotFound
	}
	return found[0], nil
}

// IntakeRequests implements biz.IntakeRequestReader.
func (s *Store) IntakeRequests(ctx context.Context, workspaceID, projectID string, q biz.IntakeRequestQuery) ([]biz.IntakeRequest, int, error) {
	matching := func() *gorm.DB {
		query := intakeRequests(s.db.WithContext(ctx), workspaceID).Where("request.project_id = ? AND (request.submitted_at IS NULL) = ?", projectID, q.Unsubmitted)
		if q.FormID != "" {
			query = query.Where("request.form_id = ?", q.FormID)
		}
		if q.SubmittedBy != "" {
			query = query.Where("request.submitted_by = ?", q.SubmittedBy)
		}
		if len(q.Statuses) > 0 {
			query = query.Where("request.status IN ?", q.Statuses)
		}
		if q.Title != "" {
			query = query.Where("request.title ILIKE ?", likePattern(q.Title))
		}
		return query
	}
	var total int64
	if err := matching().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	found, err := findIntakeRequests(matching().Order("request.submitted_at DESC, request.created_at DESC, request.id DESC").Limit(q.Limit).Offset(q.Offset),
		"request.id, request.workspace_id, request.project_id, request.form_id, request.form_name, request.list_id, request.list_name, request.title, request.attachments, request.submitted_by, request.is_anonymous, request.created_at, request.submitted_at, request.status, request.updated_at, request.snoozed_until")
	return found, int(total), err
}

func (w workspaceWriter) IntakeRequest(ctx context.Context, workspaceID, id string) (biz.IntakeRequest, error) {
	return (&Store{db: w.tx}).IntakeRequest(ctx, workspaceID, id)
}

func (w workspaceWriter) IntakeRequests(ctx context.Context, workspaceID, projectID string, q biz.IntakeRequestQuery) ([]biz.IntakeRequest, int, error) {
	return (&Store{db: w.tx}).IntakeRequests(ctx, workspaceID, projectID, q)
}

func (w workspaceWriter) KeyedIntakeRequest(ctx context.Context, workspaceID, userID, key string) (string, error) {
	var row intakeRequest
	err := w.tx.WithContext(ctx).Select("id").Where("workspace_id = ? AND submitted_by = ? AND request_key = ?", workspaceID, userID, key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", biz.NotFound
	}
	return row.ID, err
}

func (w workspaceWriter) InsertIntakeRequest(ctx context.Context, q biz.IntakeRequest, key string) error {
	answers := make([]intakeAnswerDocument, len(q.Answers))
	for i, a := range q.Answers {
		answers[i] = intakeAnswerDocument{QuestionID: a.Question.ID, FieldID: a.Question.FieldID, Type: a.Question.Type, Config: newFieldConfigDocument(a.Question.Config),
			Label: a.Question.Label, Help: a.Question.Help, IsRequired: a.Question.Required}
		if a.Value != nil {
			value, err := json.Marshal(a.Value)
			if err != nil {
				return err
			}
			answers[i].Value = value
		}
	}
	tx := w.tx.WithContext(ctx)
	if q.SubmittedAt != nil {
		recordOf(tx).noteWide(q.WorkspaceID)
	}
	return tx.Create(&intakeRequest{ID: q.ID, WorkspaceID: q.WorkspaceID, ProjectID: q.ProjectID, FormID: q.Form.ID, FormName: q.Form.Name, ListID: nullable(q.Destination.ID),
		ListName: q.Destination.Name, ListScopeID: q.DestinationScopeID, Title: q.Title, Answers: answers, Attachments: q.Attachments, SubmittedBy: nullable(q.SubmittedBy.ID),
		RequestKey: key, IsAnonymous: q.Anonymous, DraftToken: nullable(q.DraftToken), CreatedAt: q.CreatedAt, SubmittedAt: q.SubmittedAt, Status: q.Status.Kind, UpdatedAt: q.UpdatedAt}).Error
}

func (w workspaceWriter) SubmitIntakeRequest(ctx context.Context, q biz.IntakeRequest, at time.Time) error {
	tx := w.tx.WithContext(ctx)
	stored := tx.Model(&intakeRequest{}).Where("workspace_id = ? AND id = ? AND submitted_at IS NULL", q.WorkspaceID, q.ID).UpdateColumns(map[string]any{"submitted_at": at, "draft_token": nil, "updated_at": nextUpdate()})
	if stored.Error != nil {
		return stored.Error
	}
	if stored.RowsAffected == 0 {
		return biz.NotFound
	}
	recordOf(tx).noteWide(q.WorkspaceID)
	return nil
}

// WithPublicIntakeSnapshot implements biz.PublicIntakeRepo.
func (s *Store) WithPublicIntakeSnapshot(ctx context.Context, fn func(biz.PublicIntakeSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithPublicIntakeTransaction implements biz.PublicIntakeRepo.
func (s *Store) WithPublicIntakeTransaction(ctx context.Context, fn func(biz.PublicIntakeWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// anonymousRequest returns the anonymous request through the form for which the condition on "request" holds, or
// NotFound.
func (s *Store) anonymousRequest(ctx context.Context, workspaceID, formID, condition, value string) (biz.IntakeRequest, error) {
	found, err := findIntakeRequests(intakeRequests(s.db.WithContext(ctx), workspaceID).Where("request.is_anonymous AND request.form_id = ?", formID).Where(condition, value), "request.*")
	if err != nil {
		return biz.IntakeRequest{}, err
	}
	if len(found) == 0 {
		return biz.IntakeRequest{}, biz.NotFound
	}
	return found[0], nil
}

// DraftIntakeRequest implements biz.AttachmentSnapshot.
func (s *Store) DraftIntakeRequest(ctx context.Context, workspaceID, formID, token string) (biz.IntakeRequest, error) {
	return s.anonymousRequest(ctx, workspaceID, formID, "request.draft_token = ?", token)
}

func (w workspaceWriter) DraftIntakeRequest(ctx context.Context, workspaceID, formID, token string) (biz.IntakeRequest, error) {
	return (&Store{db: w.tx}).DraftIntakeRequest(ctx, workspaceID, formID, token)
}

func (w workspaceWriter) AnonymousIntakeRequest(ctx context.Context, workspaceID, formID, key string) (biz.IntakeRequest, error) {
	return (&Store{db: w.tx}).anonymousRequest(ctx, workspaceID, formID, "request.request_key = ?", key)
}

func (w workspaceWriter) CountAnonymousRequests(ctx context.Context, formID string, since time.Time) (int, error) {
	var taken int64
	err := w.tx.WithContext(ctx).Model(&intakeRequest{}).Where("form_id = ? AND is_anonymous AND created_at > ?", formID, since).Count(&taken).Error
	return int(taken), err
}

// DeleteUnsubmittedIntakeRequests implements biz.FileCleanupRepo.
func (s *Store) DeleteUnsubmittedIntakeRequests(ctx context.Context, createdBefore time.Time) error {
	return s.db.WithContext(ctx).Exec(`DELETE FROM intake_requests WHERE id IN (
			SELECT id FROM intake_requests WHERE submitted_at IS NULL AND created_at < ? FOR UPDATE SKIP LOCKED)`, createdBefore).Error
}
