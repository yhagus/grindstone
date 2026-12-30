package data

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type estimationScale struct {
	ID, WorkspaceID, Name string
	Kind                  biz.EstimationKind
	Position              int
	CreatedAt, UpdatedAt  time.Time
}

// estimationValue is a row of estimation_values and an entry in the document that writes
// them. An amount is a decimal string.
type estimationValue struct {
	ID       string  `json:"id"`
	ScaleID  string  `json:"-"`
	Label    string  `json:"label"`
	Amount   *string `json:"amount"`
	Position int     `json:"position"`
}

// EstimationScales implements biz.EstimationScaleRepo.
func (s *Store) EstimationScales(ctx context.Context, workspaceID string) ([]biz.EstimationScale, error) {
	return findEstimationScales(s.db.WithContext(ctx), "workspace_id = ?", workspaceID)
}

// EstimationScale implements biz.EstimationScaleRepo.
func (s *Store) EstimationScale(ctx context.Context, workspaceID, id string) (biz.EstimationScale, error) {
	found, err := findEstimationScales(s.db.WithContext(ctx), "workspace_id = ? AND id = ?", workspaceID, id)
	if err != nil {
		return biz.EstimationScale{}, err
	}
	if len(found) == 0 {
		return biz.EstimationScale{}, biz.NotFound
	}
	return found[0], nil
}

// findEstimationScales returns the scales for which the condition holds, with their values.
func findEstimationScales(db *gorm.DB, condition string, args ...any) ([]biz.EstimationScale, error) {
	var rows []estimationScale
	if err := db.Where(condition, args...).Order("position, id").Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	scales, ids, index := make([]biz.EstimationScale, len(rows)), make([]string, len(rows)), make(map[string]int, len(rows))
	for i, row := range rows {
		scales[i] = biz.EstimationScale{ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, Kind: row.Kind, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
		ids[i], index[row.ID] = row.ID, i
	}
	var values []estimationValue
	err := db.Session(&gorm.Session{NewDB: true}).Table("estimation_values").Select("id, scale_id, label, amount::text AS amount").
		Where("scale_id = ANY(?::uuid[])", anyOf(ids)).Order("position").Find(&values).Error
	if err != nil {
		return nil, err
	}
	for _, v := range values {
		scale := &scales[index[v.ScaleID]]
		scale.Values = append(scale.Values, biz.EstimationValue{ID: v.ID, Label: v.Label, Amount: valueOf(v.Amount)})
	}
	return scales, nil
}

// WithEstimationScaleTransaction runs fn in a transaction covering the estimation scales of a
// workspace.
func (s *Store) WithEstimationScaleTransaction(ctx context.Context, fn func(biz.EstimationScaleWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

func (w workspaceWriter) EstimationScales(ctx context.Context, workspaceID string) ([]biz.EstimationScale, error) {
	return (&Store{db: w.tx}).EstimationScales(ctx, workspaceID)
}

func (w workspaceWriter) EstimationScale(ctx context.Context, workspaceID, id string) (biz.EstimationScale, error) {
	return (&Store{db: w.tx}).EstimationScale(ctx, workspaceID, id)
}

func (w workspaceWriter) InsertEstimationScale(ctx context.Context, s biz.EstimationScale) error {
	tx := w.tx.WithContext(ctx)
	var position int
	if err := tx.Model(&estimationScale{}).Where("workspace_id = ?", s.WorkspaceID).Select("COALESCE(MAX(position) + 1, 0)").Scan(&position).Error; err != nil {
		return err
	}
	err := tx.Create(&estimationScale{ID: s.ID, WorkspaceID: s.WorkspaceID, Name: s.Name, Kind: s.Kind, Position: position}).Error
	if err != nil {
		return nameWriteError(err, biz.EstimationScaleNameTaken)
	}
	return saveEstimationValues(tx, s)
}

func (w workspaceWriter) UpdateEstimationScale(ctx context.Context, s biz.EstimationScale) error {
	tx := w.tx.WithContext(ctx)
	err := tx.Model(&estimationScale{}).Where("workspace_id = ? AND id = ?", s.WorkspaceID, s.ID).Updates(map[string]any{"name": s.Name, "updated_at": nextUpdate()}).Error
	if err != nil {
		return nameWriteError(err, biz.EstimationScaleNameTaken)
	}
	return saveEstimationValues(tx, s)
}

// saveEstimationValues makes the values of s its only ones.
func saveEstimationValues(tx *gorm.DB, s biz.EstimationScale) error {
	rows, ids := make([]estimationValue, len(s.Values)), make([]string, len(s.Values))
	for i, v := range s.Values {
		rows[i], ids[i] = estimationValue{ID: v.ID, Label: v.Label, Amount: nullable(v.Amount), Position: i}, v.ID
	}
	document, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	if err := tx.Exec("DELETE FROM estimation_values WHERE scale_id = ? AND id <> ALL(?::uuid[])", s.ID, anyOf(ids)).Error; err != nil {
		return err
	}
	// One statement, so that two values can exchange their labels.
	return tx.Exec(`INSERT INTO estimation_values (id, workspace_id, scale_id, label, amount, position)
		SELECT id, ?, ?, label, amount, position FROM jsonb_to_recordset(?::jsonb) AS entry (id uuid, label text, amount numeric, position integer)
		ON CONFLICT (id) DO UPDATE SET label = excluded.label, amount = excluded.amount, position = excluded.position`,
		s.WorkspaceID, s.ID, string(document)).Error
}

func (w workspaceWriter) UsedEstimationValues(ctx context.Context, workspaceID, scaleID string) ([]string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Table("work_item_estimates").Where("workspace_id = ? AND scale_id = ?", workspaceID, scaleID).Distinct().Pluck("value_id", &ids).Error
	return ids, err
}

func (w workspaceWriter) IsEstimationScaleChosen(ctx context.Context, workspaceID, scaleID string) (bool, error) {
	var chosen bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM projects WHERE workspace_id = ? AND estimation_scale_id = ?)", workspaceID, scaleID).Scan(&chosen).Error
	return chosen, err
}

func (w workspaceWriter) DeleteEstimationScale(ctx context.Context, workspaceID, id string) error {
	return w.tx.WithContext(ctx).Where("workspace_id = ? AND id = ?", workspaceID, id).Delete(&estimationScale{}).Error
}

func (w workspaceWriter) MarkEstimationScalesSeeded(ctx context.Context, workspaceID string) error {
	return w.tx.WithContext(ctx).Table("workspaces").Where("id = ?", workspaceID).Update("estimation_scales_seeded_at", time.Now().UTC()).Error
}

func (w workspaceWriter) SelectEstimationScale(ctx context.Context, workspaceID, projectID, scaleID string) error {
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: workspaceID, EventGroup: "project", ResourceID: projectID, Action: "updated", ProjectID: projectID})
	return w.tx.WithContext(ctx).Model(&project{}).Where("workspace_id = ? AND id = ?", workspaceID, projectID).
		UpdateColumns(map[string]any{"estimation_scale_id": nullable(scaleID), "updated_at": nextUpdate()}).Error
}

// saveEstimate makes the estimate of i the only one in the scale of its project, and leaves
// alone those in other scales.
func saveEstimate(tx *gorm.DB, i biz.WorkItem) error {
	switch {
	case i.EstimationScaleID == "":
		return nil
	case i.Estimate.ID == "":
		return tx.Exec("DELETE FROM work_item_estimates WHERE item_id = ? AND scale_id = ?", i.ID, i.EstimationScaleID).Error
	default:
		return tx.Exec(`INSERT INTO work_item_estimates (workspace_id, item_id, scale_id, value_id) VALUES (?, ?, ?, ?)
			ON CONFLICT (item_id, scale_id) DO UPDATE SET value_id = excluded.value_id`, i.WorkspaceID, i.ID, i.EstimationScaleID, i.Estimate.ID).Error
	}
}
