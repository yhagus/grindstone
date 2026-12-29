package data

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type approvalRequest struct {
	ID, WorkspaceID, ItemID      string
	FromStatusID, FromStatusName string
	ToStatusID, ToStatusName     string
	RequesterID                  *string
	State                        biz.SubmissionState
	CreatedAt                    time.Time
}

// stepDocument is a biz.ApprovalStep as the database stores it.
type stepDocument struct {
	Threshold int      `json:"threshold"`
	UserIDs   []string `json:"userIds,omitempty"`
	RoleIDs   []string `json:"roleIds,omitempty"`
}

type approvalSubmission struct {
	RequestID   string
	Number      int
	Steps       []stepDocument `gorm:"serializer:json"`
	SubmittedBy *string
	SubmittedAt time.Time
	State       biz.SubmissionState
	ClosedAt    *time.Time
	Policy      *string
	// Material and ChangedFields are NULL and not empty where a biz.ApprovalSubmission has none.
	Material      map[string]string `gorm:"serializer:json"`
	UsedAt        *time.Time
	Invalidation  *biz.InvalidationReason
	ChangedFields []string `gorm:"serializer:json"`
}

type approvalDecision struct {
	RequestID        string
	Submission, Step int
	ReviewerID       *string
	Outcome          biz.ApprovalOutcome
	Reason           string
	DecidedAt        time.Time
}

// currentApproval is SQL for whether the work item of "request" can still take its transition, as
// biz.ApprovalRequest.Current says.
const currentApproval = `(item.status_id = request.from_status_id AND item.archived_at IS NULL AND project.archived_at IS NULL
	AND EXISTS (SELECT FROM workflow_transitions AS edge WHERE edge.from_status_id = request.from_status_id AND edge.to_status_id = request.to_status_id))`

// ApprovalRequests implements biz.WorkItemSnapshot.
func (s *Store) ApprovalRequests(ctx context.Context, workspaceID string, q biz.ApprovalQuery) ([]biz.ApprovalRequest, error) {
	db := s.db.WithContext(ctx)
	query := db.Table("approval_requests AS request").Where("request.workspace_id = ?", workspaceID)
	if q.ItemID == "" {
		query = query.Where("request.id = ANY(?::uuid[])", anyOf(q.IDs))
	} else {
		query = query.Where("request.item_id = ?", q.ItemID)
	}
	if q.Limit > 0 {
		query = query.Limit(q.Limit)
	}
	if q.After != "" {
		var last approvalRequest
		err := db.Where("workspace_id = ? AND item_id = ? AND id = ?", workspaceID, q.ItemID, q.After).Take(&last).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, biz.UnknownCursor
		}
		if err != nil {
			return nil, err
		}
		query = query.Where("(request.created_at, request.id) < (?, ?::uuid)", last.CreatedAt, last.ID)
	}
	var rows []struct {
		Request       approvalRequest `gorm:"embedded"`
		RequesterName *string
		IsCurrent     bool
	}
	err := query.Select("request.*, requester.name AS requester_name, " + currentApproval + " AS is_current").
		Joins("JOIN work_items AS item ON item.id = request.item_id AND item.deletion_id IS NULL").Joins("JOIN projects AS project ON project.id = item.project_id").
		Joins("LEFT JOIN users AS requester ON requester.id = request.requester_id").Order("request.created_at DESC, request.id DESC").Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.Request.ID
	}
	latest, err := findSubmissions(db, db.Table("approval_submissions AS submission").
		Where("submission.request_id = ANY(?::uuid[]) AND submission.number = (SELECT max(number) FROM approval_submissions WHERE request_id = submission.request_id)", anyOf(ids)))
	if err != nil {
		return nil, err
	}
	requests := make([]biz.ApprovalRequest, len(rows))
	for i, row := range rows {
		r := row.Request
		requests[i] = biz.ApprovalRequest{ID: r.ID, WorkspaceID: r.WorkspaceID, ItemID: r.ItemID, From: biz.NamedReference{ID: r.FromStatusID, Name: r.FromStatusName}, To: biz.NamedReference{ID: r.ToStatusID, Name: r.ToStatusName},
			Requester: biz.NamedReference{ID: valueOf(r.RequesterID), Name: valueOf(row.RequesterName)}, CreatedAt: r.CreatedAt, Current: row.IsCurrent}
		if found := latest[r.ID]; len(found) > 0 {
			requests[i].Latest = found[0]
		}
	}
	return requests, nil
}

// ApprovalSubmissions implements biz.WorkItemSnapshot.
func (s *Store) ApprovalSubmissions(ctx context.Context, requestID string, before, limit int) ([]biz.ApprovalSubmission, error) {
	db := s.db.WithContext(ctx)
	query := db.Table("approval_submissions AS submission").Where("submission.request_id = ?", requestID)
	if before > 0 {
		query = query.Where("submission.number < ?", before)
	}
	found, err := findSubmissions(db, query.Order("submission.number DESC").Limit(limit))
	return found[requestID], err
}

// findSubmissions returns the submissions that query selects as "submission", with their decisions and
// the names of everybody and everything, by the ID of their request.
func findSubmissions(db, query *gorm.DB) (map[string][]biz.ApprovalSubmission, error) {
	var rows []struct {
		Submission    approvalSubmission `gorm:"embedded"`
		SubmitterName *string
	}
	err := query.Select("submission.*, submitter.name AS submitter_name").Joins("LEFT JOIN users AS submitter ON submitter.id = submission.submitted_by").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	type round struct {
		RequestID  string
		Submission int
	}
	var requestIDs, numbers, userIDs, roleIDs []string
	for _, row := range rows {
		requestIDs, numbers = append(requestIDs, row.Submission.RequestID), append(numbers, strconv.Itoa(row.Submission.Number))
		for _, step := range row.Submission.Steps {
			userIDs, roleIDs = append(userIDs, step.UserIDs...), append(roleIDs, step.RoleIDs...)
		}
	}
	people, err := namesIn(db, "users", userIDs)
	if err != nil {
		return nil, err
	}
	roles, err := namesIn(db, "roles", roleIDs)
	if err != nil {
		return nil, err
	}
	var decided []struct {
		Decision     approvalDecision `gorm:"embedded"`
		ReviewerName *string
	}
	err = db.Table("approval_decisions AS decision").Select("decision.*, reviewer.name AS reviewer_name").Joins("LEFT JOIN users AS reviewer ON reviewer.id = decision.reviewer_id").
		Where("(decision.request_id, decision.submission) IN (SELECT * FROM unnest(?::uuid[], ?::integer[]))", anyOf(requestIDs), anyOf(numbers)).
		Order("decision.decided_at, decision.step").Scan(&decided).Error
	if err != nil {
		return nil, err
	}
	decisions := map[round][]biz.ApprovalDecision{}
	for _, d := range decided {
		of := round{d.Decision.RequestID, d.Decision.Submission}
		decisions[of] = append(decisions[of], biz.ApprovalDecision{Step: d.Decision.Step, Reviewer: biz.NamedReference{ID: valueOf(d.Decision.ReviewerID), Name: valueOf(d.ReviewerName)},
			Outcome: d.Decision.Outcome, Reason: d.Decision.Reason, At: d.Decision.DecidedAt})
	}
	found := map[string][]biz.ApprovalSubmission{}
	for _, row := range rows {
		s := row.Submission
		made := biz.ApprovalSubmission{Number: s.Number, State: s.State, SubmittedBy: biz.NamedReference{ID: valueOf(s.SubmittedBy), Name: valueOf(row.SubmitterName)}, SubmittedAt: s.SubmittedAt, ClosedAt: s.ClosedAt,
			Decisions: decisions[round{s.RequestID, s.Number}], Policy: valueOf(s.Policy), Material: s.Material, UsedAt: s.UsedAt}
		if s.Invalidation != nil {
			made.Invalidation = &biz.ApprovalInvalidation{Reason: *s.Invalidation, Fields: s.ChangedFields}
		}
		for _, step := range s.Steps {
			made.Steps = append(made.Steps, biz.ApprovalStep{Threshold: step.Threshold, Reviewers: withNames(step.UserIDs, people), Roles: withNames(step.RoleIDs, roles)})
		}
		found[s.RequestID] = append(found[s.RequestID], made)
	}
	return found, nil
}

// namesIn returns the names of the rows of the table with ids, by ID.
func namesIn(db *gorm.DB, table string, ids []string) (map[string]string, error) {
	names := map[string]string{}
	if len(ids) == 0 {
		return names, nil
	}
	slices.Sort(ids)
	var rows []biz.NamedReference
	err := db.Table(table).Select("id, name").Where("id = ANY(?::uuid[])", anyOf(slices.Compact(ids))).Scan(&rows).Error
	for _, row := range rows {
		names[row.ID] = row.Name
	}
	return names, err
}

func withNames(ids []string, names map[string]string) []biz.NamedReference {
	references := make([]biz.NamedReference, len(ids))
	for i, id := range ids {
		references[i] = biz.NamedReference{ID: id, Name: names[id]}
	}
	return references
}

func (w workspaceWriter) ApprovalRequests(ctx context.Context, workspaceID string, q biz.ApprovalQuery) ([]biz.ApprovalRequest, error) {
	return (&Store{db: w.tx}).ApprovalRequests(ctx, workspaceID, q)
}

func (w workspaceWriter) TransitionApprovals(ctx context.Context, i biz.WorkItem, t biz.Transition, policy string) ([]biz.ApprovalRequest, error) {
	return (&Store{db: w.tx}).TransitionApprovals(ctx, i, t, policy)
}

func (w workspaceWriter) ApprovalSubmissions(ctx context.Context, requestID string, before, limit int) ([]biz.ApprovalSubmission, error) {
	return (&Store{db: w.tx}).ApprovalSubmissions(ctx, requestID, before, limit)
}

func (w workspaceWriter) PendingApproval(ctx context.Context, itemID, fromStatusID, toStatusID string) (bool, error) {
	var count int64
	err := w.tx.WithContext(ctx).Model(&approvalRequest{}).
		Where("item_id = ? AND from_status_id = ? AND to_status_id = ? AND state = ?", itemID, fromStatusID, toStatusID, biz.SubmissionPending).Count(&count).Error
	return count > 0, err
}

func (w workspaceWriter) InsertApprovalRequest(ctx context.Context, r biz.ApprovalRequest) error {
	err := w.tx.WithContext(ctx).Exec(`INSERT INTO approval_requests(id, workspace_id, item_id, from_status_id, from_status_name, to_status_id, to_status_name, requester_id, state, created_at)
		VALUES (@id, @workspace, @item, @from, (SELECT name FROM workflow_statuses WHERE id = @from), @to, (SELECT name FROM workflow_statuses WHERE id = @to), @requester, @state, @at)`,
		map[string]any{"id": r.ID, "workspace": r.WorkspaceID, "item": r.ItemID, "from": r.From.ID, "to": r.To.ID, "requester": nullable(r.Requester.ID), "state": r.Latest.State, "at": r.CreatedAt}).Error
	if err != nil {
		return err
	}
	return w.insertSubmission(ctx, r)
}

func stepDocuments(steps []biz.ApprovalStep) []stepDocument {
	documents := make([]stepDocument, len(steps))
	for i, step := range steps {
		documents[i] = stepDocument{Threshold: step.Threshold, UserIDs: idsOf(step.Reviewers), RoleIDs: idsOf(step.Roles)}
	}
	return documents
}

func (w workspaceWriter) insertSubmission(ctx context.Context, r biz.ApprovalRequest) error {
	tx, s := w.tx.WithContext(ctx), r.Latest
	recordOf(tx).noteApproval(r.ItemID)
	row := approvalSubmission{RequestID: r.ID, Number: s.Number, SubmittedBy: nullable(s.SubmittedBy.ID), SubmittedAt: s.SubmittedAt, State: s.State, Steps: stepDocuments(s.Steps)}
	if s.Policy != "" {
		row.Policy, row.Material = &s.Policy, s.Material
	}
	omitted := []string{"Invalidation", "ChangedFields"}
	if s.Policy == "" {
		omitted = append(omitted, "Material")
	}
	return tx.Omit(omitted...).Create(&row).Error
}

func (w workspaceWriter) InsertApprovalSubmission(ctx context.Context, r biz.ApprovalRequest) error {
	if err := w.insertSubmission(ctx, r); err != nil {
		return err
	}
	return w.tx.WithContext(ctx).Model(&approvalRequest{}).Where("id = ?", r.ID).UpdateColumn("state", r.Latest.State).Error
}

func (w workspaceWriter) InsertApprovalDecision(ctx context.Context, r biz.ApprovalRequest) error {
	tx, d := w.tx.WithContext(ctx), r.Latest.Decisions[len(r.Latest.Decisions)-1]
	recordOf(tx).noteApproval(r.ItemID)
	return tx.Create(&approvalDecision{RequestID: r.ID, Submission: r.Latest.Number, Step: d.Step, ReviewerID: nullable(d.Reviewer.ID), Outcome: d.Outcome, Reason: d.Reason, DecidedAt: d.At}).Error
}

// latestSubmissions selects the approval requests of the workspace as "request", each with its latest
// "submission", for outlinedApproval.
func latestSubmissions(db *gorm.DB, workspaceID string) *gorm.DB {
	return db.Table("approval_requests AS request").
		Select("request.id, request.item_id, request.from_status_id, request.to_status_id, request.created_at, submission.number, submission.state, submission.policy, submission.material, submission.submitted_at, submission.used_at").
		Joins("JOIN approval_submissions AS submission ON submission.request_id = request.id AND submission.number = (SELECT max(number) FROM approval_submissions WHERE request_id = request.id)").
		Where("request.workspace_id = ?", workspaceID)
}

// outlinedApproval is an approval request without what only its readers need.
type outlinedApproval struct {
	ID, ItemID, FromStatusID, ToStatusID string
	Number                               int
	State                                biz.SubmissionState
	Policy                               *string
	Material                             map[string]string `gorm:"serializer:json"`
	SubmittedAt                          time.Time
	UsedAt                               *time.Time
}

// findOutlined returns the requests that query selects from latestSubmissions.
func findOutlined(query *gorm.DB, workspaceID string) ([]biz.ApprovalRequest, error) {
	var rows []outlinedApproval
	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}
	found := make([]biz.ApprovalRequest, len(rows))
	for i, row := range rows {
		found[i] = biz.ApprovalRequest{ID: row.ID, WorkspaceID: workspaceID, ItemID: row.ItemID, From: biz.NamedReference{ID: row.FromStatusID}, To: biz.NamedReference{ID: row.ToStatusID},
			Latest: biz.ApprovalSubmission{Number: row.Number, State: row.State, Policy: valueOf(row.Policy), Material: row.Material, SubmittedAt: row.SubmittedAt, UsedAt: row.UsedAt}}
	}
	return found, nil
}

// TransitionApprovals implements biz.WorkItemSnapshot.
func (s *Store) TransitionApprovals(ctx context.Context, i biz.WorkItem, t biz.Transition, policy string) ([]biz.ApprovalRequest, error) {
	db := s.db.WithContext(ctx)
	required := latestSubmissions(db, i.WorkspaceID).
		Where("request.item_id = ? AND request.from_status_id = ? AND request.to_status_id = ? AND submission.policy IS NOT NULL", i.ID, t.FromStatusID, t.ToStatusID)
	return findOutlined(db.Raw(`WITH required AS (?)
		SELECT * FROM required WHERE policy = ? AND (state = 'pending' OR state = 'approved' AND used_at IS NULL)
			OR id = (SELECT id FROM required ORDER BY submitted_at DESC, created_at DESC, id DESC LIMIT 1)
		ORDER BY created_at DESC, id DESC`, required, policy), i.WorkspaceID)
}

// StandingApprovals implements biz.WorkItemWriter.
func (w workspaceWriter) StandingApprovals(ctx context.Context, workspaceID string, q biz.StandingQuery) ([]biz.ApprovalRequest, error) {
	query := latestSubmissions(w.tx.WithContext(ctx), workspaceID).
		Where("request.state IN ('pending', 'approved') AND (submission.state = 'pending' OR submission.policy IS NOT NULL AND submission.used_at IS NULL)")
	if q.ItemIDs != nil {
		query = query.Where("request.item_id = ANY(?::uuid[])", anyOf(q.ItemIDs))
	}
	if q.ProjectID != "" {
		query = query.Where("request.item_id IN (SELECT id FROM work_items WHERE project_id = ?)", q.ProjectID)
	}
	if q.Fields != nil {
		query = query.Where("jsonb_exists_any(submission.material, ?::text[])", anyOf(q.Fields))
	}
	if q.Transitions != nil {
		from, to := make([]string, len(q.Transitions)), make([]string, len(q.Transitions))
		for i, t := range q.Transitions {
			from[i], to[i] = t.FromStatusID, t.ToStatusID
		}
		query = query.Where("(request.from_status_id, request.to_status_id) IN (SELECT * FROM unnest(?::uuid[], ?::uuid[]))", anyOf(from), anyOf(to))
	}
	return findOutlined(query.Order("request.id"), workspaceID)
}

func (w workspaceWriter) UseApproval(ctx context.Context, r biz.ApprovalRequest, at time.Time) error {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteApproval(r.ItemID)
	return tx.Model(&approvalSubmission{}).Where("request_id = ? AND number = ?", r.ID, r.Latest.Number).UpdateColumn("used_at", at).Error
}

func (w workspaceWriter) CloseApprovals(ctx context.Context, requests ...biz.ApprovalRequest) error {
	type closed struct {
		ID           string                  `json:"id"`
		Number       int                     `json:"number"`
		State        biz.SubmissionState     `json:"state"`
		ClosedAt     *time.Time              `json:"closed_at"`
		Invalidation *biz.InvalidationReason `json:"invalidation"`
		// ChangedFields is null and not empty unless the submission was invalidated.
		ChangedFields []string `json:"changed_fields"`
	}
	tx, rows := w.tx.WithContext(ctx), make([]closed, len(requests))
	for i, r := range requests {
		recordOf(tx).noteApproval(r.ItemID)
		rows[i] = closed{ID: r.ID, Number: r.Latest.Number, State: r.Latest.State, ClosedAt: r.Latest.ClosedAt}
		if ended := r.Latest.Invalidation; ended != nil {
			rows[i].Invalidation, rows[i].ChangedFields = &ended.Reason, append([]string{}, ended.Fields...)
		}
	}
	document, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	const ended = ` FROM jsonb_to_recordset(CAST(? AS jsonb)) AS ended(id uuid, number integer, state text, closed_at timestamptz, invalidation text, changed_fields jsonb) `
	if err := tx.Exec("UPDATE approval_requests SET state = ended.state"+ended+"WHERE approval_requests.id = ended.id", string(document)).Error; err != nil {
		return err
	}
	return tx.Exec("UPDATE approval_submissions SET state = ended.state, closed_at = ended.closed_at, invalidation = ended.invalidation, changed_fields = ended.changed_fields"+ended+
		"WHERE request_id = ended.id AND approval_submissions.number = ended.number", string(document)).Error
}
