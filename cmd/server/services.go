package main

import (
	"log/slog"
	"time"

	"golang.org/x/time/rate"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/internal/export"
	"grindstone/internal/server"
	"grindstone/internal/service"
	"grindstone/internal/storage"
	"grindstone/internal/telemetry"
)

// newUserServices builds the user and role services on the Standard use
// cases. Ending sessions goes through auth.
func newUserServices(store *data.Store, auth *biz.AuthUsecase, outbox *biz.Outbox, audit *biz.Auditor) (*service.UserService, *service.RoleService) {
	users := &service.UserService{Usecase: biz.UserUsecase{Repo: store, Auth: auth, Verification: auth.Verification, Outbox: outbox, Audit: audit}}
	roles := &service.RoleService{Roles: biz.RoleUsecase{Repo: store, Audit: audit}}
	return users, roles
}

// newAttachments builds the use case for the files of work items and pages. Without the
// storage keys nobody can add one.
func newAttachments(cfg *conf.Config, logger *slog.Logger, store *data.Store, items biz.WorkItemUsecase) biz.AttachmentUsecase {
	attachments := biz.AttachmentUsecase{Repo: store, Items: items, Logger: logger}
	if cfg.ValidateStorage() != nil {
		return attachments
	}
	attachments.Files = storage.New(cfg)
	attachments.Limits = storage.Limits(cfg)
	return attachments
}

// newTimesheets builds the use case for the reports of recorded time. Without the storage keys
// nobody can have one as a file.
func newTimesheets(cfg *conf.Config, logger *slog.Logger, store *data.Store, outbox *biz.Outbox, audit *biz.Auditor) biz.TimesheetUsecase {
	timesheets := biz.TimesheetUsecase{Repo: store, Outbox: outbox, Audit: audit, MaxRows: int(cfg.TimesheetMaxRows),
		Retention: time.Duration(cfg.TimesheetExportSeconds) * time.Second, Logger: logger}
	if cfg.ValidateStorage() == nil {
		timesheets.Files = storage.New(cfg)
	}
	return timesheets
}

// newPageExports builds the use case that writes pages into files. Without the storage keys no page has an
// image.
func newPageExports(cfg *conf.Config, logger *slog.Logger, store *data.Store, contents biz.PageContents) *biz.PageExportUsecase {
	var files biz.FileReader
	if cfg.ValidateStorage() == nil {
		files = storage.New(cfg)
	}
	return biz.NewPageExportUsecase(store, contents, files, map[biz.PageFormat]biz.PageRenderer{
		biz.MarkdownPage: export.Markdown{WebAppURL: cfg.WebAppUrl},
		biz.PDFPage:      export.PDF{WebAppURL: cfg.WebAppUrl, MaxImagePixels: cfg.PageExportMaxImagePixels},
	}, biz.PageExportLimits{MaxBytes: cfg.PageExportMaxBytes, MaxImageBytes: cfg.PageExportMaxImageBytes, Concurrent: int(cfg.PageExportConcurrency)}, logger)
}

// newPageLive builds what keeps the open pages of this replica in step.
func newPageLive(cfg *conf.Config, logger *slog.Logger, store *data.Store, contents biz.PageContents, presence *data.Presence, metrics *telemetry.Metrics) server.PageLive {
	limit := cfg.PageMessages
	return server.PageLive{Rooms: biz.NewPageRooms(store, contents, presence, metrics, logger), Feed: presence, MaxBytes: contents.MaxBytes,
		Limit: rate.Limit(float64(limit.Count) / float64(limit.WindowSeconds)), Burst: int(limit.Count)}
}
