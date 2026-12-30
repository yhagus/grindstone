package biz

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	AuditFiles              = "audit"
	ExportAudit             = "audit:export"
	WorkItemFiles           = "work-items"
	FileExportEvent         = "export.generate"
	ExportLimit     Failure = "EXPORT_LIMIT"
	ExportNotReady  Failure = "EXPORT_NOT_READY"
	ExportOutdated  Failure = "EXPORT_OUTDATED"
)

// ExportScope separates the histories of a person, including across workspaces.
type ExportScope struct {
	Kind, WorkspaceID, UserID string
}

// FileExport is a private file, or a request for one. The definition and object
// key never go to clients. A new download needs fresh access to its contents.
type FileExport struct {
	ExportScope
	ID, Format           string
	State                TimesheetExportState
	Failure              ExportFailure
	CreatedAt, ExpiresAt time.Time
	GeneratedAt          *time.Time
	ObjectKey            string
	Size                 int64
	Definition           ExportDefinition
}

// ExportDefinition records the selection, never the result or the caller's grants.
type ExportDefinition struct {
	ReportSource
	ScheduleID string
	Query      WorkItemQuery
	From, To   string
}

// ExportedItem names the item and the fields the file disclosed at generation.
// Never infer this set by repeating the original filter against today's data.
type ExportedItem struct {
	ID, ProjectID string
	Fields        []string
	// Custom holds the original IDs, since a deleted field's key can be reused.
	Custom     map[string]string
	References []string
	People     []string
	Scale      string
}

type FileExportSnapshot interface {
	ReportSchedules(ctx context.Context, scope ExportScope) ([]ReportSchedule, error)
	AnalyticsReader
	clockReader
	Profile(ctx context.Context, id string) (Profile, error)
	AuditEventsForExport(ctx context.Context, from, to string, limit int) ([]AuditEvent, error)
	FileExports(ctx context.Context, scope ExportScope, now time.Time) ([]FileExport, error)
	FileExport(ctx context.Context, id string) (FileExport, error)
	ExportContents(ctx context.Context, e FileExport) (ExportManifest, error)
}

type FileExportWriter interface {
	FileExportSnapshot
	OutboxWriter
	InsertFileExport(ctx context.Context, e FileExport, keep int) error
	InsertReportSchedule(ctx context.Context, schedule ReportSchedule) error
	SetNextReport(ctx context.Context, schedule ReportSchedule) error
	DeleteReportSchedule(ctx context.Context, scope ExportScope, id string) error
}

// FileExportRepo commits a request and its event together, serializing requests
// by owner. Only a pending export can be completed or failed.
type FileExportRepo interface {
	DueReportSchedules(ctx context.Context, limit int) ([]ReportSchedule, error)
	WithFileExportTransaction(ctx context.Context, userID string, fn func(FileExportWriter) error) error
	WithFileExportSnapshot(context.Context, func(FileExportSnapshot) error) error
	CompleteFileExport(ctx context.Context, e FileExport, contents ExportManifest) (bool, error)
	FailFileExport(ctx context.Context, file FileExport, failure ExportFailure) error
}

type FileExportUsecase struct {
	Repo      FileExportRepo
	Outbox    *Outbox
	Audit     *Auditor
	Files     FileStore
	Retention time.Duration
	Logger    *slog.Logger
}

func (scope ExportScope) authorize(ctx context.Context, r FileExportSnapshot, actor Actor) error {
	if scope.Kind == AuditFiles {
		if actor.Identity != AdministratorIdentity || scope.WorkspaceID != "" {
			return Forbidden
		}
		profile, err := r.Profile(ctx, actor.UserID)
		if err != nil {
			return err
		}
		for _, held := range profile.Identities {
			if held.Type == AdministratorIdentity && held.Enabled && slices.Contains(held.Permissions, ExportAudit) {
				return nil
			}
		}
		return Forbidden
	}
	if (scope.Kind != WorkItemFiles && scope.Kind != ReportFiles) || actor.Identity != StaffIdentity {
		return Forbidden
	}
	if _, err := r.MemberWorkspace(ctx, scope.WorkspaceID, actor.UserID); err != nil {
		return err
	}
	return requirePermission(ctx, r, actor, scope.WorkspaceID, scope.WorkspaceID, ExportWorkItems)
}

// Request queues a new file with the access of its owner at generation.
func (uc FileExportUsecase) Request(ctx context.Context, actor Actor, e FileExport) (_ FileExport, err error) {
	e.UserID, e.WorkspaceID = actor.UserID, strings.ToLower(e.WorkspaceID)
	event := AuditEvent{Action: "work_item.export", TargetType: TargetWorkspace, TargetID: e.WorkspaceID, Details: map[string]any{"format": e.Format}}
	if e.Kind == AuditFiles {
		event.Action, event.TargetType, event.TargetID = "audit.export", TargetSettings, ""
	} else if e.Kind == ReportFiles {
		event.Action = "report.export"
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	err = uc.Repo.WithFileExportTransaction(ctx, actor.UserID, func(w FileExportWriter) error {
		if err := e.authorize(ctx, w, actor); err != nil {
			return err
		}
		if uc.Files == nil {
			return Unavailable
		}
		now, err := w.Now(ctx)
		if err != nil {
			return err
		}
		if e.Kind == AuditFiles {
			if err := e.Definition.validatePeriod(); err != nil {
				return err
			}
		} else if e.Kind == ReportFiles {
			if _, err := e.Definition.ReportSource.evaluate(ctx, w, actor, e.WorkspaceID, now); err != nil {
				return err
			}
		} else if _, _, err := e.selection(ctx, w, actor, now); err != nil {
			return err
		}
		return uc.enqueue(ctx, w, &e, now)
	})
	if err != nil {
		return FileExport{}, err
	}
	event.Details["export_id"] = e.ID
	return e, nil
}

// enqueue shares retention, history and pending limits for immediate and scheduled work.
func (uc FileExportUsecase) enqueue(ctx context.Context, w FileExportWriter, e *FileExport, now time.Time) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	e.ID, e.State = id.String(), ExportPending
	e.CreatedAt, e.ExpiresAt = now, now.Add(uc.Retention)
	history, err := w.FileExports(ctx, e.ExportScope, now)
	if err != nil {
		return err
	}
	pending := 0
	for _, old := range history {
		if old.State == ExportPending && now.Sub(old.CreatedAt) < exportPatience {
			pending++
		}
	}
	if pending >= maxPendingExports {
		return ExportLimit
	}
	if err := w.InsertFileExport(ctx, *e, keptExports); err != nil {
		return err
	}
	_, err = uc.Outbox.Record(ctx, w, OutboxMessage{Kind: FileExportEvent, Payload: []byte(e.ID), ExpiresAt: now.Add(exportPatience)})
	return err
}

func (uc FileExportUsecase) History(ctx context.Context, actor Actor, scope ExportScope) (history []FileExport, err error) {
	scope.UserID, scope.WorkspaceID = actor.UserID, strings.ToLower(scope.WorkspaceID)
	err = uc.Repo.WithFileExportSnapshot(ctx, func(r FileExportSnapshot) error {
		if err := scope.authorize(ctx, r, actor); err != nil {
			return err
		}
		now, err := r.Now(ctx)
		if err != nil {
			return err
		}
		history, err = r.FileExports(ctx, scope, now)
		for i, e := range history {
			if e.State == ExportPending && now.Sub(e.CreatedAt) >= exportPatience {
				history[i].State, history[i].Failure = ExportFailed, ExportNotGenerated
			}
		}
		return err
	})
	return history, err
}

func (uc FileExportUsecase) Download(ctx context.Context, actor Actor, scope ExportScope, id string) (AttachmentDownload, error) {
	scope.UserID, scope.WorkspaceID = actor.UserID, strings.ToLower(scope.WorkspaceID)
	var e FileExport
	err := uc.Repo.WithFileExportSnapshot(ctx, func(r FileExportSnapshot) error {
		if err := scope.authorize(ctx, r, actor); err != nil {
			return err
		}
		now, err := r.Now(ctx)
		if err != nil {
			return err
		}
		e, err = r.FileExport(ctx, strings.ToLower(id))
		if err != nil {
			return err
		}
		if e.ExportScope != scope || !e.ExpiresAt.After(now) {
			return NotFound
		}
		if e.State != ExportReady {
			return ExportNotReady
		}
		if e.Kind == AuditFiles {
			return nil
		}
		return e.checkContents(ctx, r, actor)
	})
	if err != nil {
		return AttachmentDownload{}, err
	}
	if uc.Files == nil {
		return AttachmentDownload{}, Unavailable
	}
	file := AttachmentUsecase{Files: uc.Files, Logger: uc.Logger}
	return file.link(ctx, StoredFile{ID: e.ID, ObjectKey: e.ObjectKey, Content: FileContent{Type: e.contentType(), Size: e.Size}}, e.Kind+"-"+e.GeneratedAt.UTC().Format(time.DateOnly)+"."+e.Format)
}

func (e FileExport) contentType() string {
	if e.Format == "json" {
		return "application/json"
	}
	return TimesheetFormat(e.Format).ContentType()
}

func (e FileExport) selection(ctx context.Context, r FileExportSnapshot, actor Actor, now time.Time) (queryViewer, ResolvedQuery, error) {
	viewer, err := readQueryViewer(ctx, r, actor, e.WorkspaceID, e.Definition.Query.TimeZone, now)
	if err != nil {
		return queryViewer{}, ResolvedQuery{}, err
	}
	resolved, err := viewer.resolveQuery(e.Definition.Query)
	return viewer, resolved, err
}

func (e FileExport) checkContents(ctx context.Context, r FileExportSnapshot, actor Actor) error {
	manifest, err := r.ExportContents(ctx, e)
	if err != nil {
		return err
	}
	if e.Kind == ReportFiles {
		return e.checkReport(ctx, r, actor, manifest.ReportDigest)
	}
	contents := manifest.Items
	if len(contents) == 0 {
		return nil
	}
	ids := make([]string, len(contents))
	for i, item := range contents {
		ids[i] = item.ID
	}
	items, _, err := r.MatchingWorkItems(ctx, actor, e.WorkspaceID, ResolvedQuery{WorkItemFilter: WorkItemFilter{Archived: e.Definition.Query.Archived}, ItemIDs: ids, Limit: len(ids)})
	if err != nil {
		return err
	}
	viewer, _, err := e.selection(ctx, r, actor, time.Now())
	if err != nil {
		return selectionError(err, ExportOutdated)
	}
	var people, references []string
	current := make(map[string]WorkItem, len(items))
	for _, item := range items {
		current[item.ID] = item
	}
	for _, shown := range contents {
		item, ok := current[shown.ID]
		if !ok || item.ProjectID != shown.ProjectID {
			return ExportOutdated
		}
		if shown.Scale != "" && item.EstimationScaleID != shown.Scale {
			return ExportOutdated
		}
		people = append(people, shown.People...)
		references = append(references, shown.References...)
		rights := viewer.access.DecideOn(actor.UserID, item.resource())
		for key, id := range shown.Custom {
			field := viewer.fields[key].Custom
			if field == nil || field.ID != id {
				return ExportOutdated
			}
		}
		for _, key := range shown.Fields {
			if !rights.viewsItemField(key) {
				return ExportOutdated
			}
		}
	}
	if len(people) > 0 {
		people = canonicalIDs(people)
		members, err := r.MemberNames(ctx, e.WorkspaceID, people)
		if err != nil {
			return err
		}
		if len(members) != len(people) {
			return ExportOutdated
		}
	}
	if len(references) > 0 {
		references = canonicalIDs(references)
		visible, err := r.ItemReferences(ctx, actor, e.WorkspaceID, references)
		if err != nil {
			return err
		}
		if len(visible) != len(references) {
			return ExportOutdated
		}
	}
	return nil
}

func selectionError(err error, refused Failure) error {
	if _, ok := errors.AsType[RefusedQuery](err); ok {
		return refused
	}
	return err
}

// ExportManifest remembers what must still be visible before signing a link.
type ExportManifest struct {
	Items        []ExportedItem
	ReportDigest string
}

type RecordRenderer interface {
	Report(ctx context.Context, format string, report ReportDocument) ([]byte, error)
	Records(ctx context.Context, format string, columns []string, rows []map[string]any) ([]byte, error)
}

// FileGenerator keeps one large file in memory at a time. A second delivery
// can publish only if the first one never committed.
type FileGenerator struct {
	Repo     FileExportRepo
	Renderer RecordRenderer
	Files    ObjectWriter
	MaxRows  int
	Logger   *slog.Logger
	busy     sync.Mutex
}

func (g *FileGenerator) Handle(ctx context.Context, event OutboxEvent) error {
	if !g.busy.TryLock() {
		return HeldUntil{time.Now().Add(generationPause)}
	}
	defer g.busy.Unlock()
	id := string(event.Payload)
	err := g.generate(ctx, id)
	if err == nil || errors.Is(ctx.Err(), context.Canceled) || event.Attempt < MaxDeliveryAttempts {
		return err
	}
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupCallTimeout)
	defer cancel()
	return errors.Join(err, g.Repo.FailFileExport(record, FileExport{ID: id}, ExportNotGenerated))
}

func (g *FileGenerator) generate(ctx context.Context, id string) error {
	var e FileExport
	var columns []string
	var rows []map[string]any
	var contents ExportManifest
	var report ReportDocument
	err := g.Repo.WithFileExportSnapshot(ctx, func(r FileExportSnapshot) error {
		var err error
		if e, err = r.FileExport(ctx, id); err != nil {
			return err
		}
		now, err := r.Now(ctx)
		if err != nil {
			return err
		}
		if e.State != ExportPending || !e.ExpiresAt.After(now) || now.Sub(e.CreatedAt) >= exportPatience {
			return NotFound
		}
		actor := Actor{UserID: e.UserID, Identity: StaffIdentity}
		if e.Kind == AuditFiles {
			actor.Identity = AdministratorIdentity
		}
		if err := e.authorize(ctx, r, actor); err != nil {
			if errors.Is(err, NotFound) {
				return Forbidden
			}
			return err
		}
		e.GeneratedAt = &now
		if e.Kind == AuditFiles {
			columns = []string{"id", "occurredAt", "action", "outcome", "reason", "actorId", "targetType", "targetId", "ip", "requestId", "traceId", "details"}
			rows, err = e.auditRows(ctx, r, g.MaxRows)
			return err
		}
		if e.Kind == ReportFiles {
			report, err = e.Definition.ReportSource.evaluate(ctx, r, actor, e.WorkspaceID, now)
			if errors.Is(err, NotFound) {
				return Forbidden
			}
			if err != nil {
				return err
			}
			if len(report.Result.Rows) > g.MaxRows || len(report.Result.Points) > g.MaxRows {
				return errExportTooLarge
			}
			contents.ReportDigest, err = report.digest()
			return err
		}
		columns = []string{"key", "title", "status", "createdAt", "updatedAt"}
		rows, contents.Items, err = e.workItems(ctx, r, actor, g.MaxRows)
		return err
	})
	switch {
	case errors.Is(err, NotFound):
		return nil
	case errors.Is(err, Forbidden):
		return g.Repo.FailFileExport(ctx, e, ExportAccessLost)
	case errors.Is(err, errExportTooLarge):
		return g.Repo.FailFileExport(ctx, e, ExportTooLarge)
	case err != nil:
		return err
	}
	var body []byte
	if e.Kind == ReportFiles {
		body, err = g.Renderer.Report(ctx, e.Format, report)
	} else {
		body, err = g.Renderer.Records(ctx, e.Format, columns, rows)
	}
	if err != nil {
		return err
	}
	e.ObjectKey, e.Size = exportPrefix+cmp.Or(e.WorkspaceID, e.Kind)+"/"+id+"/"+rand.Text(), int64(len(body))
	if err := g.Files.Put(ctx, e.ObjectKey, e.contentType(), body); err != nil {
		return err
	}
	completed, err := g.Repo.CompleteFileExport(ctx, e, contents)
	if err != nil || completed {
		return err
	}
	if err := g.Files.Delete(ctx, e.ObjectKey); err != nil {
		g.Logger.WarnContext(ctx, "an unused export remains in storage", "export_id", id, "error", err)
	}
	return nil
}

func (e FileExport) workItems(ctx context.Context, r FileExportSnapshot, actor Actor, limit int) ([]map[string]any, []ExportedItem, error) {
	viewer, q, err := e.selection(ctx, r, actor, *e.GeneratedAt)
	if err != nil {
		return nil, nil, selectionError(err, Forbidden)
	}
	for _, f := range viewer.fields {
		if f.Custom != nil {
			q.Fields = append(q.Fields, *f.Custom)
		}
	}
	q.Limit = limit
	items, next, err := r.MatchingWorkItems(ctx, actor, e.WorkspaceID, q)
	if err != nil {
		return nil, nil, err
	}
	if next != nil {
		return nil, nil, errExportTooLarge
	}
	var references []string
	for _, item := range items {
		references = append(references, item.referredItems()...)
	}
	hides, err := hiddenItems(ctx, r, actor, e.WorkspaceID, references)
	if err != nil {
		return nil, nil, err
	}

	rows := make([]map[string]any, 0, len(items))
	contents := make([]ExportedItem, 0, len(items))
	for _, item := range items {
		rights := viewer.access.DecideOn(actor.UserID, item.resource())
		row, shown := exportItem(item.seen(hides), rights, q)
		rows = append(rows, row)
		contents = append(contents, shown)
	}
	return rows, contents, nil
}

// exportItem records grants even when a field only determined a match or order.
func exportItem(item WorkItem, rights Decision, q ResolvedQuery) (map[string]any, ExportedItem) {
	row := map[string]any{"key": item.Key, "title": item.Title, "status": item.Status.Name,
		"createdAt": item.CreatedAt.UTC().Format(time.RFC3339Nano), "updatedAt": item.UpdatedAt.UTC().Format(time.RFC3339Nano)}
	shown := ExportedItem{ID: item.ID, ProjectID: item.ProjectID, Custom: map[string]string{}}
	remember := func(key string) {
		if !slices.Contains(shown.Fields, key) {
			shown.Fields = append(shown.Fields, key)
		}
		if key == EstimateField {
			shown.Scale = item.EstimationScaleID
		}
	}
	add := func(key, column, value string) {
		if value != "" && rights.viewsItemField(key) {
			row[column] = value
			remember(key)
		}
	}
	add(StartDateField, "startDate", item.StartDate)
	add(DueDateField, "dueDate", item.DueDate)
	add(TypeItemField, "type", item.Type.Name)
	add(PriorityItemField, "priority", item.Priority.Name)
	add(EstimateField, "estimate", item.Estimate.Name)
	add(ReviewLinkItemField, "reviewLink", item.ReviewLink)
	if rights.viewsItemField(AssigneesField) {
		var names []string
		for _, a := range item.Assignees {
			names = append(names, a.Name)
			shown.People = append(shown.People, a.ID)
		}
		add(AssigneesField, "assignees", strings.Join(names, ", "))
	}
	for _, v := range item.CustomFields {
		key := v.Field.Key
		if !rights.viewsItemField(key) {
			continue
		}
		shown.Custom[key] = v.Field.ID
		for _, r := range v.Items {
			shown.References = append(shown.References, r.ID)
		}
		for _, u := range v.Users {
			shown.People = append(shown.People, u.ID)
		}
		value := fmt.Sprint(v.Value)
		if ids, ok := v.Value.([]string); ok {
			value = strings.Join(ids, ", ")
		}
		add(key, "custom."+key, value)
	}
	use := func(f QueryField) {
		if f.Open() || !rights.viewsItemField(f.Key) {
			return
		}
		remember(f.Key)
		if f.Custom != nil {
			shown.Custom[f.Key] = f.Custom.ID
		}
	}
	var visit func(ResolvedExpression)
	visit = func(e ResolvedExpression) {
		if e.Condition != nil {
			use(e.Condition.Field)
		}
		for _, node := range e.All {
			visit(node)
		}
		for _, node := range e.Any {
			visit(node)
		}
	}
	if q.Expression != nil {
		visit(*q.Expression)
	}
	for _, order := range q.Sorts {
		use(order.Field)
	}
	return row, shown
}

// Audit dates name whole UTC days. Both ends may be left open.
func (d ExportDefinition) validatePeriod() error {
	if d.From != "" {
		if start, err := time.Parse(time.DateOnly, d.From); err != nil || !datable(start) {
			return InvalidPeriodStart
		}
	}
	if d.To != "" {
		if end, err := time.Parse(time.DateOnly, d.To); err != nil || !datable(end) || d.To < d.From {
			return InvalidPeriodEnd
		}
	}
	if d.From != "" && d.To != "" {
		_, err := (TimesheetPeriod{From: d.From, To: d.To}).days()
		return err
	}
	return nil
}

var errExportTooLarge = errors.New("export exceeds the row limit")

func (e FileExport) auditRows(ctx context.Context, r FileExportSnapshot, limit int) ([]map[string]any, error) {
	events, err := r.AuditEventsForExport(ctx, e.Definition.From, e.Definition.To, limit+1)
	if err != nil {
		return nil, err
	}
	if len(events) > limit {
		return nil, errExportTooLarge
	}
	rows := make([]map[string]any, len(events))
	for i, event := range events {
		rows[i] = map[string]any{"id": event.ID, "occurredAt": event.OccurredAt.UTC().Format(time.RFC3339Nano), "action": string(event.Action), "outcome": string(event.Outcome),
			"reason": event.Reason, "actorId": event.ActorID, "targetType": event.TargetType, "targetId": event.TargetID,
			"ip": event.IP, "requestId": event.RequestID, "traceId": event.TraceID, "details": event.Details}
	}
	return rows, nil
}
