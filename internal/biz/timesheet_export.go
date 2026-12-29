package biz

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TimesheetFormat is what a timesheet is written as.
type TimesheetFormat string

const (
	TimesheetCSV  TimesheetFormat = "csv"
	TimesheetXLSX TimesheetFormat = "xlsx"
	TimesheetPDF  TimesheetFormat = "pdf"
)

// ContentType returns the media type of a file in the format.
func (f TimesheetFormat) ContentType() string {
	switch f {
	case TimesheetXLSX:
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case TimesheetPDF:
		return "application/pdf"
	default:
		return "text/csv; charset=utf-8"
	}
}

// TimesheetExportState is how far the file of an export is.
type TimesheetExportState string

const (
	ExportPending TimesheetExportState = "pending"
	ExportReady   TimesheetExportState = "ready"
	ExportFailed  TimesheetExportState = "failed"
)

// ExportFailure is why there is no file.
type ExportFailure string

const (
	// ExportTooLarge is for a report with more rows than the installation allows.
	ExportTooLarge ExportFailure = "TOO_LARGE"
	// ExportAccessLost is for a person who lost ExportTimesheets before the file was there.
	ExportAccessLost ExportFailure = "ACCESS_LOST"
	// ExportNotGenerated is for everything else, which can work with another export.
	ExportNotGenerated ExportFailure = "GENERATION_FAILED"
)

const (
	// TimesheetEvent is the kind of the outbox event that generates the file of an export.
	TimesheetEvent = "timesheet.generate"
	// exportPrefix is that of the objects with files of exports.
	exportPrefix = "exports/"
	// maxPendingExports is how many files a person can wait for in a workspace.
	maxPendingExports = 5
	// keptExports is how many exports a person has in a workspace. One more replaces the oldest.
	keptExports = 20
	// exportPatience is how long workers try to generate a file. It leaves room for every
	// attempt of an outbox event, each of which can wait for ClaimLease.
	exportPatience = time.Hour
	// generationPause is how long an export waits while its worker generates another one.
	generationPause = 2 * time.Second
)

// TimesheetExport is a report that somebody wants to have as a file. Only they see it.
type TimesheetExport struct {
	ID, WorkspaceID, UserID string
	Format                  TimesheetFormat
	Language                Language
	TimesheetPeriod
	State TimesheetExportState
	// Failure is empty unless the export failed.
	Failure ExportFailure
	// ObjectKey names the bytes of a file that is ready, and Size counts them.
	ObjectKey string
	Size      int64
	CreatedAt time.Time
	// GeneratedAt is when the report in the file was read, nil without one.
	GeneratedAt *time.Time
	// ExpiresAt is when the export goes with its file.
	ExpiresAt time.Time
}

func (e TimesheetExport) newObjectKey() string {
	return exportPrefix + e.WorkspaceID + "/" + e.ID + "/" + rand.Text()
}

// fileName is the name under which a browser saves the file.
func (e TimesheetExport) fileName() string {
	return "timesheet-" + e.From + "-" + e.To + "." + string(e.Format)
}

// asOf returns e at the moment now: no worker tries any more to generate an old one.
func (e TimesheetExport) asOf(now time.Time) TimesheetExport {
	if e.State == ExportPending && now.Sub(e.CreatedAt) > exportPatience {
		e.State, e.Failure = ExportFailed, ExportNotGenerated
	}
	return e
}

// timesheetExportReader reads the exports of members.
type timesheetExportReader interface {
	// TimesheetExports returns the exports of the user that did not expire at the moment at, the
	// newest first.
	TimesheetExports(ctx context.Context, workspaceID, userID string, at time.Time) ([]TimesheetExport, error)
	// TimesheetExport returns the export with id, or NotFound.
	TimesheetExport(ctx context.Context, id string) (TimesheetExport, error)
	// ShowsOnlyVisible reports whether the actor may still view everything that the file of the
	// export tells of: the people, the work items in their projects, the time of others on them
	// and their estimates.
	ShowsOnlyVisible(ctx context.Context, actor Actor, e TimesheetExport) (bool, error)
}

// TimesheetExportWriter stores exports inside one transaction, with the workspace locked.
type TimesheetExportWriter interface {
	workspaceLocker
	preferencesReader
	clockReader
	OutboxWriter
	timesheetExportReader
	InsertTimesheetExport(ctx context.Context, e TimesheetExport) error
	// KeepTimesheetExports deletes the exports of the user except the newest ones, keep of them.
	KeepTimesheetExports(ctx context.Context, workspaceID, userID string, keep int) error
}

// TimesheetRepo reads reports and stores exports.
type TimesheetRepo interface {
	WithTimesheetSnapshot(context.Context, func(TimesheetSnapshot) error) error
	WithTimesheetExportTransaction(context.Context, func(TimesheetExportWriter) error) error
}

// TimesheetExportRepo stores what a worker makes of an export. Each change reports whether it
// happened, which it does only to an export that is pending.
type TimesheetExportRepo interface {
	WithTimesheetSnapshot(context.Context, func(TimesheetSnapshot) error) error
	// CompleteTimesheetExport makes e ready with ObjectKey, Size, GeneratedAt and what the file tells of.
	CompleteTimesheetExport(ctx context.Context, e TimesheetExport, sheet Timesheet) (bool, error)
	FailTimesheetExport(ctx context.Context, id string, reason ExportFailure) (bool, error)
}

// TimesheetUsecase reports the recorded time that the actor may view now, and writes it to files.
// Whoever may not view something gets no number that tells of it. The files need ExportTimesheets
// in the workspace.
type TimesheetUsecase struct {
	Repo   TimesheetRepo
	Outbox *Outbox
	Audit  *Auditor
	// Files is nil in an installation without object storage, where nobody can have a file.
	Files FileStore
	// MaxRows is how many days of people in projects and work items a report can have.
	MaxRows int
	// Retention is how long an export stays.
	Retention time.Duration
	Logger    *slog.Logger
}

// ReachedTimesheet is a report with what its viewer may do with it.
type ReachedTimesheet struct {
	Timesheet
	Exportable bool
}

// Report returns the report about the days and the choice in p for the actor, whose preferences
// decide the rest of it. deviceZone counts while they leave the time zone to the device. A
// project or person that the actor may not view is one without time. Report returns NotFound
// unless the actor is a member, UnknownTimeZone, InvalidPeriodStart, InvalidPeriodEnd and
// TimesheetTooLarge.
func (uc TimesheetUsecase) Report(ctx context.Context, actor Actor, workspaceID string, p TimesheetPeriod, deviceZone string) (report ReachedTimesheet, err error) {
	err = uc.Repo.WithTimesheetSnapshot(ctx, func(r TimesheetSnapshot) error {
		workspace, exports, err := timesheetWorkspace(ctx, r, actor, workspaceID)
		if err != nil {
			return err
		}
		report.Exportable = exports && uc.Files != nil
		preferences, err := r.Preferences(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if p, err = p.inCalendarOf(preferences, deviceZone); err != nil {
			return err
		}
		report.Timesheet, err = readTimesheet(ctx, r, actor, workspace.ID, p, uc.MaxRows)
		return err
	})
	if err != nil {
		return ReachedTimesheet{}, err
	}
	return report, nil
}

// timesheetWorkspace returns the workspace to a member, and whether they may export timesheets
// there. It returns NotFound to anybody else, and Forbidden without a Staff identity.
func timesheetWorkspace(ctx context.Context, r TimesheetSnapshot, actor Actor, workspaceID string) (Workspace, bool, error) {
	workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
	if err != nil {
		return Workspace{}, false, err
	}
	state, err := r.ActorAccess(ctx, actor, workspace.ID, workspace.ID)
	if err != nil {
		return Workspace{}, false, err
	}
	return workspace, state.Decide(actor.UserID, workspace.ID).Allows(ExportTimesheets), nil
}

// exportingWorkspace is timesheetWorkspace that returns Forbidden without ExportTimesheets.
func exportingWorkspace(ctx context.Context, r TimesheetSnapshot, actor Actor, workspaceID string) (Workspace, error) {
	workspace, exports, err := timesheetWorkspace(ctx, r, actor, workspaceID)
	if err == nil && !exports {
		err = Forbidden
	}
	return workspace, err
}

// Export asks for a report as a file, which a worker generates soon with the access that the
// actor has then. language counts while the preferences of the actor leave it to the device.
// Export fails as Report does, except for TimesheetTooLarge, and returns Forbidden without
// ExportTimesheets, Unavailable without object storage and TimesheetExportLimit.
func (uc TimesheetUsecase) Export(ctx context.Context, actor Actor, workspaceID string, format TimesheetFormat, p TimesheetPeriod, deviceZone string, language Language) (_ TimesheetExport, err error) {
	event := AuditEvent{Action: AuditTimesheetExport, TargetType: TargetWorkspace, TargetID: workspaceID,
		Details: map[string]any{"format": string(format), "from": p.From, "to": p.To}}
	for key, id := range map[string]string{"project_id": p.ProjectID, "person_id": p.PersonID} {
		if id != "" {
			event.Details[key] = strings.ToLower(id)
		}
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if uc.Files == nil {
		return TimesheetExport{}, Unavailable
	}
	id, err := uuid.NewV7()
	if err != nil {
		return TimesheetExport{}, err
	}
	e := TimesheetExport{ID: id.String(), UserID: actor.UserID, Format: format, State: ExportPending}
	err = uc.Repo.WithTimesheetExportTransaction(ctx, func(w TimesheetExportWriter) error {
		workspace, err := LockForChange(ctx, w, actor, workspaceID)
		if err != nil {
			return err
		}
		if err := requirePermission(ctx, w, actor, workspace.ID, workspace.ID, ExportTimesheets); err != nil {
			return err
		}
		preferences, err := w.Preferences(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if e.TimesheetPeriod, err = p.inCalendarOf(preferences, deviceZone); err != nil {
			return err
		}
		if _, err := e.days(); err != nil {
			return err
		}
		if e.CreatedAt, err = w.Now(ctx); err != nil {
			return err
		}
		if err := requireExportRoom(ctx, w, workspace.ID, actor.UserID, e.CreatedAt); err != nil {
			return err
		}
		e.WorkspaceID, e.Language, e.ExpiresAt = workspace.ID, cmp.Or(preferences.Language, language).OrDefault(), e.CreatedAt.Add(uc.Retention)
		if err := w.InsertTimesheetExport(ctx, e); err != nil {
			return err
		}
		if err := w.KeepTimesheetExports(ctx, workspace.ID, actor.UserID, keptExports); err != nil {
			return err
		}
		_, err = uc.Outbox.Record(ctx, w, OutboxMessage{Kind: TimesheetEvent, Payload: []byte(e.ID), ExpiresAt: e.CreatedAt.Add(exportPatience)})
		return err
	})
	if err != nil {
		return TimesheetExport{}, err
	}
	event.Details["export_id"] = e.ID
	return e, nil
}

// requireExportRoom returns TimesheetExportLimit while the user waits for as many files as they can.
func requireExportRoom(ctx context.Context, r timesheetExportReader, workspaceID, userID string, now time.Time) error {
	exports, err := r.TimesheetExports(ctx, workspaceID, userID, now)
	if err != nil {
		return err
	}
	pending := 0
	for _, e := range exports {
		if e.asOf(now).State == ExportPending {
			pending++
		}
	}
	if pending >= maxPendingExports {
		return TimesheetExportLimit
	}
	return nil
}

// Exports returns the exports of the actor that did not expire, the newest first. It returns
// NotFound unless they are a member, and Forbidden without ExportTimesheets.
func (uc TimesheetUsecase) Exports(ctx context.Context, actor Actor, workspaceID string) (exports []TimesheetExport, err error) {
	err = uc.Repo.WithTimesheetSnapshot(ctx, func(r TimesheetSnapshot) error {
		workspace, err := exportingWorkspace(ctx, r, actor, workspaceID)
		if err != nil {
			return err
		}
		now, err := r.Now(ctx)
		if err != nil {
			return err
		}
		if exports, err = r.TimesheetExports(ctx, workspace.ID, actor.UserID, now); err != nil {
			return err
		}
		for i := range exports {
			exports[i] = exports[i].asOf(now)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return exports, nil
}

// Download returns a link for the file of the export with id. It returns Unavailable without
// object storage and when that does not answer or lacks the bytes, NotFound for an export that
// expired or is that of somebody else, Forbidden without ExportTimesheets,
// TimesheetExportNotReady, and TimesheetExportOutdated when the file tells of something that the
// actor may no longer view.
func (uc TimesheetUsecase) Download(ctx context.Context, actor Actor, workspaceID, id string) (AttachmentDownload, error) {
	if uc.Files == nil {
		return AttachmentDownload{}, Unavailable
	}
	var e TimesheetExport
	err := uc.Repo.WithTimesheetSnapshot(ctx, func(r TimesheetSnapshot) error {
		workspace, err := exportingWorkspace(ctx, r, actor, workspaceID)
		if err != nil {
			return err
		}
		now, err := r.Now(ctx)
		if err != nil {
			return err
		}
		if e, err = r.TimesheetExport(ctx, strings.ToLower(id)); err != nil {
			return err
		}
		if e.WorkspaceID != workspace.ID || e.UserID != actor.UserID || !e.ExpiresAt.After(now) {
			return NotFound
		}
		if e.State != ExportReady {
			return TimesheetExportNotReady
		}
		visible, err := r.ShowsOnlyVisible(ctx, actor, e)
		if err == nil && !visible {
			err = TimesheetExportOutdated
		}
		return err
	})
	if err != nil {
		return AttachmentDownload{}, err
	}
	file := AttachmentUsecase{Files: uc.Files, Logger: uc.Logger}
	return file.link(ctx, StoredFile{ID: e.ID, ObjectKey: e.ObjectKey, Content: FileContent{Type: e.Format.ContentType(), Size: e.Size}}, e.fileName())
}

// TimesheetDocument is what a file shows.
type TimesheetDocument struct {
	Workspace string
	Language  Language
	Timesheet
}

// TimesheetRenderer writes documents.
type TimesheetRenderer interface {
	// Render returns the bytes of a file in the format. Nothing in it is a formula, whatever the
	// names in the document are.
	Render(ctx context.Context, format TimesheetFormat, d TimesheetDocument) ([]byte, error)
}

// ObjectWriter stores objects that the server makes itself.
type ObjectWriter interface {
	Put(ctx context.Context, key, contentType string, body []byte) error
	// Delete removes the object under key, if there is one.
	Delete(ctx context.Context, key string) error
}

// TimesheetGenerator generates the files of exports in a worker, one at a time, so that several
// large ones do not fill its memory. Any number of generators can run at once and stop at any
// point: an export gets one file.
type TimesheetGenerator struct {
	Repo     TimesheetExportRepo
	Files    ObjectWriter
	Renderer TimesheetRenderer
	MaxRows  int
	Logger   *slog.Logger

	busy sync.Mutex
}

// Handlers returns the consumer of TimesheetEvent.
func (g *TimesheetGenerator) Handlers() map[string]OutboxHandler {
	return map[string]OutboxHandler{TimesheetEvent: g.handle}
}

func (g *TimesheetGenerator) handle(ctx context.Context, event OutboxEvent) error {
	if !g.busy.TryLock() {
		return HeldUntil{time.Now().Add(generationPause)}
	}
	defer g.busy.Unlock()
	id := string(event.Payload)
	err := g.generate(ctx, id)
	// An interrupted attempt does not count, so only the last one that failed ends the export.
	if err == nil || errors.Is(ctx.Err(), context.Canceled) || event.Attempt < MaxDeliveryAttempts {
		return err
	}
	// The attempt can have used up its time.
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupCallTimeout)
	defer cancel()
	_, failed := g.Repo.FailTimesheetExport(record, id, ExportNotGenerated)
	return errors.Join(err, failed)
}

// generate stores the file of the export with id, unless somebody else settled the export
// already. The report and what decides about the access of its owner come from one moment.
func (g *TimesheetGenerator) generate(ctx context.Context, id string) error {
	var e TimesheetExport
	var document TimesheetDocument
	err := g.Repo.WithTimesheetSnapshot(ctx, func(r TimesheetSnapshot) error {
		var err error
		if e, err = r.TimesheetExport(ctx, id); err != nil {
			return err
		}
		if e.State != ExportPending {
			return NotFound
		}
		owner := Actor{UserID: e.UserID, Identity: StaffIdentity}
		workspace, err := exportingWorkspace(ctx, r, owner, e.WorkspaceID)
		if err != nil {
			return err
		}
		document.Workspace, document.Language = workspace.Name, e.Language
		document.Timesheet, err = readTimesheet(ctx, r, owner, workspace.ID, e.TimesheetPeriod, g.MaxRows)
		return err
	})
	switch {
	case errors.Is(err, NotFound):
		return nil // It is settled, or gone with the membership.
	case errors.Is(err, Forbidden):
		_, err = g.Repo.FailTimesheetExport(ctx, id, ExportAccessLost)
		return err
	case errors.Is(err, TimesheetTooLarge):
		_, err = g.Repo.FailTimesheetExport(ctx, id, ExportTooLarge)
		return err
	case err != nil:
		return err
	}
	body, err := g.Renderer.Render(ctx, e.Format, document)
	if err != nil {
		return err
	}
	e.ObjectKey, e.Size, e.GeneratedAt = e.newObjectKey(), int64(len(body)), &document.GeneratedAt
	if err := g.Files.Put(ctx, e.ObjectKey, e.Format.ContentType(), body); err != nil {
		return err
	}
	// When an error leaves open whether the file became that of the export, it stays. The
	// cleanup removes it unless a record names it.
	completed, err := g.Repo.CompleteTimesheetExport(ctx, e, document.Timesheet)
	if err != nil || completed {
		return err
	}
	if err := g.Files.Delete(ctx, e.ObjectKey); err != nil {
		g.Logger.WarnContext(ctx, "an object without a use stays in the storage", "export_id", e.ID, "error", err)
	}
	return nil
}
