package biz

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	InvalidReportWeekday Failure = "INVALID_REPORT_WEEKDAY"
	maxReportSchedules           = 20
)

// ReportSchedule fixes the local time and zone when the user creates it.
// A nil NextAt pauses it. Already queued requests have their own lifecycle.
type ReportSchedule struct {
	ExportScope
	ReportSource
	ID, Format, Frequency, Weekday, TimeOfDay, TimeZone string
	NextAt                                              *time.Time
}

func (s *ReportSchedule) advance(now time.Time) error {
	if (s.Frequency == string(Weekly)) != (s.Weekday != "") {
		return InvalidReportWeekday
	}
	zone, err := time.LoadLocation(s.TimeZone)
	if err != nil {
		return UnknownTimeZone
	}
	calendar := RecurrenceSchedule{
		Recurrence: Recurrence{Pattern: RecurrencePattern(s.Frequency)},
		StartDate:  now.In(zone).Format(time.DateOnly), TimeZone: s.TimeZone, TimeOfDay: s.TimeOfDay,
	}
	if s.Weekday != "" {
		calendar.Weekdays = []string{s.Weekday}
	}
	s.NextAt, err = calendar.next(now)
	return err
}

func (uc FileExportUsecase) Schedules(ctx context.Context, actor Actor, scope ExportScope) (list []ReportSchedule, err error) {
	scope.UserID = actor.UserID
	err = uc.Repo.WithFileExportSnapshot(ctx, func(r FileExportSnapshot) error {
		if err := scope.authorize(ctx, r, actor); err != nil {
			return err
		}
		list, err = r.ReportSchedules(ctx, scope)
		return err
	})
	return list, err
}

func (uc FileExportUsecase) Schedule(ctx context.Context, actor Actor, s ReportSchedule) (_ ReportSchedule, err error) {
	event := AuditEvent{Action: "report.schedule", TargetType: TargetWorkspace, TargetID: s.WorkspaceID, Details: map[string]any{"format": s.Format, "frequency": s.Frequency}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	id, err := uuid.NewV7()
	if err != nil {
		return ReportSchedule{}, err
	}
	s.ID, s.UserID = id.String(), actor.UserID
	err = uc.Repo.WithFileExportTransaction(ctx, actor.UserID, func(w FileExportWriter) error {
		if err := s.authorize(ctx, w, actor); err != nil {
			return err
		}
		if uc.Files == nil {
			return Unavailable
		}
		now, err := w.Now(ctx)
		if err != nil {
			return err
		}
		preferences, err := w.Preferences(ctx, actor.UserID)
		if err != nil {
			return err
		}
		if err := requireTimeZone(s.TimeZone); err != nil {
			return err
		}
		s.TimeZone = cmp.Or(preferences.TimeZone, s.TimeZone, "UTC")
		if err := s.advance(now); err != nil {
			return err
		}
		if _, err := s.evaluate(ctx, w, actor, s.WorkspaceID, now); err != nil {
			return err
		}
		list, err := w.ReportSchedules(ctx, s.ExportScope)
		if err != nil {
			return err
		}
		if len(list) >= maxReportSchedules {
			return ExportLimit
		}
		return w.InsertReportSchedule(ctx, s)
	})
	if err != nil {
		return ReportSchedule{}, err
	}
	event.Details["schedule_id"] = s.ID
	return s, nil
}

func findReportSchedule(ctx context.Context, r FileExportSnapshot, scope ExportScope, id string) (ReportSchedule, error) {
	list, err := r.ReportSchedules(ctx, scope)
	if err != nil {
		return ReportSchedule{}, err
	}
	for _, entry := range list {
		if entry.ID == id {
			return entry, nil
		}
	}
	return ReportSchedule{}, NotFound
}

func (uc FileExportUsecase) PauseSchedule(ctx context.Context, actor Actor, scope ExportScope, id string, paused bool) (s ReportSchedule, err error) {
	scope.UserID = actor.UserID
	event := AuditEvent{Action: "report.schedule_update", TargetType: TargetWorkspace, TargetID: scope.WorkspaceID, Details: map[string]any{"schedule_id": id, "paused": paused}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	err = uc.Repo.WithFileExportTransaction(ctx, actor.UserID, func(w FileExportWriter) error {
		if err := scope.authorize(ctx, w, actor); err != nil {
			return err
		}
		s, err = findReportSchedule(ctx, w, scope, strings.ToLower(id))
		if err != nil || paused == (s.NextAt == nil) {
			return err
		}
		s.NextAt = nil
		if !paused {
			if uc.Files == nil {
				return Unavailable
			}
			now, err := w.Now(ctx)
			if err != nil {
				return err
			}
			if _, err := s.evaluate(ctx, w, actor, s.WorkspaceID, now); err != nil {
				return err
			}
			if err := s.advance(now); err != nil {
				return err
			}
		}
		return w.SetNextReport(ctx, s)
	})
	return s, err
}

func (uc FileExportUsecase) DeleteSchedule(ctx context.Context, actor Actor, scope ExportScope, id string) (err error) {
	scope.UserID = actor.UserID
	event := AuditEvent{Action: "report.schedule_delete", TargetType: TargetWorkspace, TargetID: scope.WorkspaceID, Details: map[string]any{"schedule_id": id}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.WithFileExportTransaction(ctx, actor.UserID, func(w FileExportWriter) error {
		if err := scope.authorize(ctx, w, actor); err != nil {
			return err
		}
		return w.DeleteReportSchedule(ctx, scope, id)
	})
}

// ReportScheduler uses the same owner lock as interactive exports. Rechecking
// the due date under it lets several schedulers safely pick up the same row.
// Advancing and recording the outbox event commit or roll back together.
type ReportScheduler struct {
	Exports  FileExportUsecase
	Interval time.Duration
}

func (d *ReportScheduler) Run(ctx context.Context) error {
	repeat(ctx, d.Interval, d.Exports.Logger, "report schedule dispatch failed", d.dispatch)
	return nil
}

func (d *ReportScheduler) dispatch(ctx context.Context) error {
	due, err := d.Exports.Repo.DueReportSchedules(ctx, scheduleBatch)
	if err != nil {
		return err
	}
	var failures error
	for _, candidate := range due {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := d.queue(ctx, candidate); err != nil && !errors.Is(err, ExportLimit) && !errors.Is(err, NotFound) {
			failures = errors.Join(failures, err)
		}
	}
	return failures
}

func (d *ReportScheduler) queue(ctx context.Context, due ReportSchedule) error {
	return d.Exports.Repo.WithFileExportTransaction(ctx, due.UserID, func(w FileExportWriter) error {
		s, err := findReportSchedule(ctx, w, due.ExportScope, due.ID)
		if err != nil || s.NextAt == nil || !s.NextAt.Equal(*due.NextAt) {
			return err
		}
		now, err := w.Now(ctx)
		if err != nil || s.NextAt.After(now) {
			return err
		}
		actor := Actor{UserID: s.UserID, Identity: StaffIdentity}
		if err := s.authorize(ctx, w, actor); err != nil {
			if !errors.Is(err, Forbidden) && !errors.Is(err, NotFound) {
				return err
			}
			s.NextAt = nil
			return w.SetNextReport(ctx, s)
		}
		e := FileExport{ExportScope: s.ExportScope, Format: s.Format, Definition: ExportDefinition{ReportSource: s.ReportSource, ScheduleID: s.ID}}
		if err := d.Exports.enqueue(ctx, w, &e, now); err != nil {
			return err
		}
		if err := s.advance(now); err != nil {
			return err
		}
		return w.SetNextReport(ctx, s)
	})
}
