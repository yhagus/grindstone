package main

import (
	"log/slog"
	"time"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/internal/service"
	"grindstone/internal/storage"
)

// newUserServices builds the user and role services on the Standard use
// cases. Ending sessions goes through auth.
func newUserServices(store *data.Store, auth *biz.AuthUsecase, audit *biz.Auditor) (*service.UserService, *service.RoleService) {
	users := &service.UserService{Usecase: biz.UserUsecase{Repo: store, Auth: auth, Verification: auth.Verification, Audit: audit}}
	roles := &service.RoleService{Roles: biz.RoleUsecase{Repo: store, Audit: audit}}
	return users, roles
}

// newAttachments builds the use case for the files of work items. Without the storage keys
// nobody can add one.
func newAttachments(cfg *conf.Config, logger *slog.Logger, items biz.WorkItemUsecase) biz.AttachmentUsecase {
	attachments := biz.AttachmentUsecase{Items: items, Logger: logger}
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
