package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/transport"

	"grindstone/internal/biz"
	"grindstone/internal/conf"
	"grindstone/internal/data"
	"grindstone/internal/document"
	"grindstone/internal/mail"
	"grindstone/internal/push"
	"grindstone/internal/server"
	"grindstone/internal/service"
	"grindstone/internal/storage"
	"grindstone/internal/telemetry"
	"grindstone/internal/timesheet"
	"grindstone/internal/webhook"
)

// appName names the application in logs and traces.
const appName = "grindstone"

// Roles selected by the first argument: none runs both, "api" serves requests
// only and "worker" runs background processing only.
const (
	roleAPI    = "api"
	roleWorker = "worker"
)

// stopTimeout bounds the drain after SIGTERM. The queue may use all but the
// last second of it. With the final telemetry flush the process ends within 20
// seconds, so give its container a longer stop grace period than that.
const stopTimeout = data.ShutdownTimeout + time.Second

func main() {
	role, err := parseRole(os.Args[1:])
	if err != nil {
		slog.Error("invalid arguments", "error", err)
		os.Exit(2)
	}
	cfg, err := conf.Load()
	if err != nil {
		logger := slog.Default()
		if os.Getenv("APP_ENV") == "production" {
			logger = newLogger("production", slog.LevelInfo)
		}
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	var level slog.Level
	_ = level.UnmarshalText([]byte(cfg.LogLevel)) // Validated by conf.Load.
	logger := newLogger(cfg.AppEnv, level)
	slog.SetDefault(logger)
	if err := run(cfg, logger, role); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func parseRole(args []string) (string, error) {
	switch {
	case len(args) == 0:
		return "", nil
	case len(args) == 1 && (args[0] == roleAPI || args[0] == roleWorker):
		return args[0], nil
	default:
		return "", fmt.Errorf("usage: server [%s|%s]", roleAPI, roleWorker)
	}
}

func run(cfg *conf.Config, logger *slog.Logger, role string) error {
	logger.Debug("configuration loaded", "role", role)
	pool, err := data.Open(cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	cache := data.OpenRedis(data.RedisServerOf(cfg))
	defer cache.Close()
	health := &service.HealthService{Redis: cache.Ping, Database: pool.PingContext}
	publisher := data.NewPublisher(cache, logger)
	defer publisher.Close()
	store, err := data.NewStore(pool, publisher)
	if err != nil {
		return err
	}
	audit := &biz.Auditor{Repo: store, Logger: logger, Context: service.AuditContext}
	verification := biz.VerificationRule{Required: cfg.EmailVerificationEnabled, SendsMail: cfg.SendsMail()}
	auth := &service.AuthService{SecureCookies: cfg.AppEnv == "production", Auth: &biz.AuthUsecase{
		Repo: store, Cache: cache, Audit: audit, Secret: []byte(cfg.JwtSecret), Verification: verification,
		AccessTTL: time.Duration(cfg.AccessTokenSeconds) * time.Second, RefreshTTL: time.Duration(cfg.RefreshTokenSeconds) * time.Second, AbsoluteTTL: time.Duration(cfg.SessionAbsoluteSeconds) * time.Second,
	}}
	if !cfg.SendsMail() {
		logger.Warn("MAIL_MODE=local: no mail is sent and visitors cannot register")
	}
	key, err := encryptionKey(cfg, logger, role)
	if err != nil {
		return err
	}
	outbox, err := biz.NewOutbox(key)
	if err != nil {
		return err
	}
	references, err := biz.NewPublicReferences(key)
	if err != nil {
		return err
	}
	users, roles := newUserServices(store, auth.Auth, outbox, audit)
	auth.Users = users
	auth.Accounts = biz.AccountUsecase{Repo: accountRepo(store, outbox), Outbox: outbox, Auth: auth.Auth, Audit: audit,
		SendsMail: cfg.SendsMail(), VerifyOnRegister: cfg.EmailVerificationEnabled,
		VerificationTTL: time.Duration(cfg.EmailVerificationSeconds) * time.Second,
		ResetTTL:        time.Duration(cfg.PasswordResetSeconds) * time.Second}
	settings := &service.SettingsService{Settings: biz.SettingsUsecase{Repo: store, Audit: audit, Verification: verification}}
	invitations := &service.InvitationService{Invitations: biz.InvitationUsecase{Repo: store, Audit: audit, SendsMail: cfg.SendsMail(),
		TTL: time.Duration(cfg.InvitationSeconds) * time.Second}}
	catalog := workspaceCatalog()
	workspaces := &service.WorkspaceService{Workspaces: biz.WorkspaceUsecase{Repo: store, Catalog: catalog, Audit: audit}}
	workspaceRoles := &service.WorkspaceRoleService{Roles: biz.WorkspaceRoleUsecase{Repo: store, Catalog: catalog, Audit: audit},
		Access: biz.EffectiveAccessUsecase{Repo: store, Catalog: catalog, Resources: resourceKinds(store)}}
	memberships := &service.MembershipService{Memberships: biz.MembershipUsecase{Repo: store, Catalog: catalog, Outbox: outbox, Audit: audit,
		TTL: time.Duration(cfg.InvitationSeconds) * time.Second}}
	projects := &service.ProjectService{Projects: biz.ProjectUsecase{Repo: store, Catalog: catalog, Outbox: outbox, Audit: audit}}
	trees := &service.TreeService{Tree: biz.TreeUsecase{Repo: store, Catalog: catalog, Outbox: outbox, Audit: audit}}
	contents := biz.PageContents{Open: document.Open, Recover: document.Recover, MaxBytes: int(cfg.PageMaxBytes)}
	pages := &service.PageService{Pages: biz.PageUsecase{Repo: store, Catalog: catalog, Contents: contents, Audit: audit},
		Contents: biz.PageContentUsecase{Repo: store, Contents: contents}, Exports: newPageExports(cfg, logger, store, contents)}
	trash := biz.TrashUsecase{Repo: store, Outbox: outbox, Audit: audit}
	categories := &service.StatusCategoryService{Categories: biz.StatusCategoryUsecase{Repo: store, Audit: audit}}
	types := &service.WorkItemTypeService{Types: biz.WorkItemChoiceUsecase{Kind: biz.TypeChoice, Repo: store, Audit: audit}}
	priorities := &service.WorkItemPriorityService{Priorities: biz.WorkItemChoiceUsecase{Kind: biz.PriorityChoice, Repo: store, Audit: audit}}
	scales := &service.EstimationScaleService{Scales: biz.EstimationScaleUsecase{Repo: store, Audit: audit}}
	relationshipKinds := &service.RelationshipKindService{Kinds: biz.RelationshipKindUsecase{Repo: store, Audit: audit}}
	projectWorkItems := &service.ProjectWorkItemService{Settings: biz.WorkItemSettingsUsecase{Repo: store, Outbox: outbox, Audit: audit}}
	customFields := &service.CustomFieldService{Fields: biz.CustomFieldUsecase{Repo: store, Audit: audit}}
	activations := &service.FieldActivationService{Activations: biz.FieldActivationUsecase{Repo: store, Audit: audit}}
	items := &service.WorkItemService{Items: biz.WorkItemUsecase{Repo: store, Outbox: outbox, Audit: audit}}
	cycles := &service.CycleService{Cycles: biz.CycleUsecase{Repo: store, Outbox: outbox, Audit: audit}}
	modules := &service.ModuleService{Modules: biz.ModuleUsecase{Repo: store, Outbox: outbox, Audit: audit}}
	drafts := &service.WorkItemDraftService{Drafts: biz.WorkItemDraftUsecase{Repo: store}}
	templates := &service.WorkItemTemplateService{Templates: biz.WorkItemTemplateUsecase{Repo: store, Audit: audit}}
	savedViews := &service.SavedViewService{Views: biz.SavedViewUsecase{Repo: store, Audit: audit}}
	automations := &service.AutomationService{Rules: biz.AutomationUsecase{Repo: store, Outbox: outbox, Catalog: workspaceRoles.Roles.Catalog, Audit: audit}}
	relationships := &service.RelationshipService{Items: items.Items}
	attachments := &service.AttachmentService{Attachments: newAttachments(cfg, logger, store, items.Items)}
	pageAttachments := &service.PageAttachmentService{Attachments: attachments.Attachments}
	publicPages := &service.PublicPageService{Pages: biz.PublicPageUsecase{Repo: store, Contents: contents, Attachments: attachments.Attachments}}
	intakeForms := &service.IntakeFormService{Forms: biz.IntakeFormUsecase{Repo: store, Audit: audit}}
	publicIntake := &service.PublicIntakeService{Intake: biz.PublicIntakeUsecase{Repo: store, Attachments: attachments.Attachments, Audit: audit,
		MaxPerForm: int(cfg.Throttle.PublicForm.Count), Window: time.Duration(cfg.Throttle.PublicForm.WindowSeconds) * time.Second}}
	intakeRequests := &service.IntakeRequestService{Requests: biz.IntakeRequestUsecase{Repo: store, Audit: audit, TakesFiles: attachments.Attachments.Files != nil}}
	intakeReviews := &service.IntakeReviewService{Reviews: biz.IntakeReviewUsecase{Repo: store, Items: items.Items, Audit: audit}}
	triageStatuses := &service.TriageStatusService{Statuses: biz.TriageStatusUsecase{Repo: store, Audit: audit}}
	intakeAttachments := &service.IntakeAttachmentService{Attachments: attachments.Attachments}
	pageTemplates := &service.PageTemplateService{Templates: biz.PageTemplateUsecase{Repo: store, Contents: contents, Attachments: attachments.Attachments, Audit: audit}}
	comments := &service.CommentService{Comments: biz.CommentUsecase{Items: items.Items, Contents: contents}}
	pageComments := &service.PageCommentService{Comments: comments.Comments, FollowUps: biz.PageFollowUpUsecase{Items: items.Items, Contents: contents}}
	recurring := &service.RecurringWorkItemService{Schedules: biz.RecurringItemUsecase{Repo: store, Audit: audit},
		Occurrences: biz.OccurrenceUsecase{Repo: store, Items: items.Items, Audit: audit}}
	timeEntries := &service.TimeEntryService{Entries: biz.TimeEntryUsecase{Items: items.Items}}
	timesheets := &service.TimesheetService{Timesheets: newTimesheets(cfg, logger, store, outbox, audit)}
	fileExports := &service.FileExportService{Exports: biz.FileExportUsecase{Repo: store, Outbox: outbox, Audit: audit, Files: timesheets.Timesheets.Files,
		Retention: time.Duration(cfg.ExportSeconds) * time.Second, Logger: logger}}
	inbox := &service.InboxService{Inbox: biz.InboxUsecase{Repo: store}}
	reminders := &service.ReminderService{Reminders: biz.ReminderUsecase{Repo: store}}
	channels := biz.NotificationChannels{Email: cfg.SendsMail(), PushKey: push.PublicKey(cfg)}
	notifications := &service.NotificationSettingsService{Settings: biz.NotificationSettingsUsecase{Repo: store, Channels: channels}}
	browsers := &service.PushService{Subscriptions: biz.PushSubscriptionUsecase{Repo: store, Channels: channels}}
	workflows := &service.WorkflowService{Workflows: biz.WorkflowUsecase{Repo: store, Outbox: outbox, Audit: audit}, Roles: workspaceRoles.Roles, Tree: trees.Tree}
	displays := &service.WorkItemDisplayService{Displays: biz.WorkItemDisplayUsecase{Repo: store}}
	navigations := &service.NavigationService{Navigations: biz.NavigationUsecase{Repo: store}}
	preferences := &service.PreferencesService{Preferences: biz.PreferencesUsecase{Repo: store}}
	guard := server.NewGuard(cfg, cache)
	tel, err := telemetry.New(context.Background(), appName, cfg.OtlpEndpoint)
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), telemetry.ShutdownTimeout)
		defer cancel()
		if err := tel.Shutdown(ctx); err != nil {
			logger.Warn("telemetry flush failed", "error", err)
		}
	}()
	observer := server.NewObserver(cfg, tel.Metrics)
	cleanupQueue := data.NewQueue(data.RedisServerOf(cfg))
	defer cleanupQueue.Close()
	services := server.Services{
		Storage: &service.StorageService{
			Controls:    biz.StorageControls{Repo: store, Cleaner: biz.FileCleaner{Repo: store, Queue: cleanupQueue}, Audit: audit, Configured: cfg.ValidateStorage() == nil},
			Diagnostics: storage.NewDiagnostics(cfg, logger, store),
		},
		Webhooks:       &service.WebhookService{Hooks: biz.WebhookUsecase{Repo: store, Audit: audit, Outbox: outbox}},
		PersonalTokens: &service.PersonalTokenService{Tokens: biz.PersonalTokenUsecase{Repo: store, Audit: audit}},
		System:         &service.SystemService{Repo: store, Redis: cache.Ping, Consumers: func() ([]string, error) { return data.ConsumerHosts(data.RedisServerOf(cfg)) }},
		Jobs:           &service.JobService{Jobs: biz.JobUsecase{Repo: store, Audit: audit}},
		Health:         health, Auth: auth, Users: users, Roles: roles, Settings: settings, Invitations: invitations, Workspaces: workspaces, Memberships: memberships, Projects: projects, Trees: trees, Pages: pages, PublicPages: publicPages, PublicViews: &service.PublicViewService{Views: biz.PublicViewUsecase{Repo: store, References: references}}, PublicIntake: publicIntake, PageAttachments: pageAttachments, IntakeForms: intakeForms, IntakeRequests: intakeRequests, IntakeReviews: intakeReviews, TriageStatuses: triageStatuses, IntakeAttachments: intakeAttachments, PageTemplates: pageTemplates, PageVersions: &service.PageVersionService{Versions: biz.PageVersionUsecase{Repo: store, Contents: contents, Audit: audit}}, Trash: &service.TrashService{Trash: trash}, StatusCategories: categories, WorkItemTypes: types, WorkItemPriorities: priorities, EstimationScales: scales, Analytics: &service.AnalyticsService{Analytics: biz.AnalyticsUsecase{Repo: store, Audit: audit}}, Progress: &service.ProgressService{Progress: biz.ProgressUsecase{Repo: store}}, Cycles: cycles, Modules: modules, RelationshipKinds: relationshipKinds, ProjectWorkItems: projectWorkItems, CustomFields: customFields, FieldActivations: activations, WorkItems: items, Relationships: relationships, Attachments: attachments, Comments: comments, TimeEntries: timeEntries, Timesheets: timesheets, FileExports: fileExports, PageComments: pageComments, Inbox: inbox, Notifications: notifications, Push: browsers, Reminders: reminders, WorkItemMoves: &service.WorkItemMoveService{Items: items.Items}, WorkItemDrafts: drafts, WorkItemTemplates: templates, RecurringWorkItems: recurring, Automations: automations, Approvals: &service.ApprovalService{Approvals: biz.ApprovalUsecase{Items: items.Items}}, SavedViews: savedViews, Search: &service.SearchService{Repo: store}, Workflows: workflows, Navigations: navigations, WorkItemDisplays: displays, Preferences: preferences, WorkspaceRoles: workspaceRoles}
	var servers []transport.Server
	if role != roleWorker {
		presence := data.NewPresence(cache, logger)
		defer presence.Close()
		live := server.NewLive(auth.Auth, biz.NewLiveHub(store, logger), newPageLive(cfg, logger, store, contents, presence, tel.Metrics), data.LiveFeed{Redis: cache, Logger: logger}, logger)
		transports := server.NewTransports(cfg, services, guard, observer, live)
		registerResourceFixture(transports, store, outbox, contents)
		servers = append(servers, transports...)
	}
	if role != roleAPI {
		worker, cleanup, err := newWorker(cfg, logger, store, outbox, trash, recurring.Occurrences, intakeReviews.Reviews, contents, channels, tel.Metrics)
		if err != nil {
			return err
		}
		defer cleanup()
		servers = append(servers, worker)
	}
	app := kratos.New(
		kratos.Name(appName),
		kratos.Logger(logger),
		kratos.Server(servers...),
		kratos.StopTimeout(stopTimeout),
	)
	return app.Run()
}

// encryptionKey returns the configured key. A development process that runs both roles
// may do without one; it then gets a key of its own, so its pending mail is
// unreadable elsewhere. A single role needs the key it shares with the other.
func encryptionKey(cfg *conf.Config, logger *slog.Logger, role string) ([]byte, error) {
	key, err := hex.DecodeString(cfg.OutboxEncryptionKey)
	if err != nil {
		return nil, errors.New("invalid OUTBOX_ENCRYPTION_KEY")
	}
	if len(key) == 0 && role != "" {
		return nil, fmt.Errorf("the %s role needs the OUTBOX_ENCRYPTION_KEY of the other role: run make setup", role)
	}
	if len(key) == 0 {
		logger.Warn("OUTBOX_ENCRYPTION_KEY unset: pending mail will not survive a restart")
		key = make([]byte, 32)
		rand.Read(key)
	}
	return key, nil
}

// newWorker wires the dispatchers of the outbox, the Trash, the reminders, the recurring work items, the snoozed intake requests, the notifications, the pages and the object storage
// and the queue processor. The returned cleanup closes the queue client after the worker stops.
func newWorker(cfg *conf.Config, logger *slog.Logger, store *data.Store, outbox *biz.Outbox, trash biz.TrashUsecase, recurring biz.OccurrenceUsecase, reviews biz.IntakeReviewUsecase, contents biz.PageContents, channels biz.NotificationChannels, jobs biz.JobRecorder) (*server.Worker, func(), error) {
	logger = logger.With("component", "worker")
	queue := data.NewQueue(data.RedisServerOf(cfg))
	send := mail.LocalSender{}.Send
	external := biz.NotificationDelivery{Repo: store}
	if cfg.SendsMail() {
		smtp := &mail.SMTPSender{Addr: cfg.SmtpAddr, Username: cfg.SmtpUsername, Password: cfg.SmtpPassword,
			From: cfg.MailFrom, WebAppURL: cfg.WebAppUrl, Links: biz.TokenLinks{Store: store}}
		send, external.Mail = smtp.Send, smtp
	}
	if channels.PushKey != "" {
		sender, err := push.New(cfg)
		if err != nil {
			return nil, nil, err
		}
		external.Push = sender
	}
	retryable := fixtureHandlers(store)
	handlers := map[string]biz.OutboxHandler{}
	maps.Copy(handlers, resourceFixtureHandlers(store, outbox))
	notifier := biz.Notifier{Repo: store, Outbox: outbox, Channels: channels}
	maps.Copy(retryable, notifier.Handlers())
	maps.Copy(handlers, retryable)
	maps.Copy(handlers, external.Handlers())
	automations := biz.AutomationRunner{Repo: store, Items: biz.WorkItemUsecase{Repo: store, Outbox: outbox}}
	maps.Copy(handlers, automations.Handlers())
	for _, kind := range mail.Kinds() {
		handlers[kind] = send
	}
	hooks := biz.WebhookDelivery{Repo: store, Outbox: outbox, Send: webhook.Send, Interval: time.Duration(cfg.OutboxDispatchIntervalSeconds) * time.Second, Logger: logger}
	handlers[biz.WebhookJob] = hooks.Deliver
	giveUps := automations.GiveUps()
	giveUps[biz.WebhookJob] = hooks.GiveUp
	deliveries := &biz.OutboxWorker{Repo: store, Outbox: outbox, Handlers: handlers, Retryable: retryable, GiveUps: giveUps, Logger: logger, Jobs: jobs}
	dispatcher := &biz.OutboxDispatcher{Repo: store, Queue: queue, Logger: logger,
		Interval: time.Duration(cfg.OutboxDispatchIntervalSeconds) * time.Second}
	expiry := &biz.TrashExpiry{Trash: trash, Logger: logger, Jobs: jobs}
	cleaner := &biz.TrashCleaner{Repo: store, Queue: queue, Logger: logger,
		Interval: time.Duration(cfg.TrashCleanupIntervalSeconds) * time.Second}
	reminders := &biz.ReminderDispatcher{Repo: store, Logger: logger,
		Interval: time.Duration(cfg.ReminderDispatchIntervalSeconds) * time.Second}
	occurrences := &biz.OccurrenceDispatcher{Occurrences: recurring, Logger: logger,
		Interval: time.Duration(cfg.RecurrenceDispatchIntervalSeconds) * time.Second}
	// A snooze is the reminder of a review, so both keep one pace.
	snoozes := &biz.IntakeSnoozeDispatcher{Reviews: reviews, Logger: logger,
		Interval: time.Duration(cfg.ReminderDispatchIntervalSeconds) * time.Second}
	notifications := &biz.NotificationScheduler{Repo: store, Notifier: notifier, Logger: logger,
		Interval: time.Duration(cfg.NotificationIntervalSeconds) * time.Second}
	upkeep := &biz.PageUpkeep{Repo: store, Contents: contents, CompactAfter: int(cfg.PageCompactAfter), Outbox: outbox, Logger: logger, Jobs: jobs}
	keeper := &biz.PageKeeper{Repo: store, Queue: queue, Logger: logger,
		Interval: time.Duration(cfg.PageUpkeepIntervalSeconds) * time.Second}
	policy := biz.PageVersionPolicy{After: time.Duration(cfg.PageVersionAfterSeconds) * time.Second, AfterEdits: int(cfg.PageVersionAfterEdits)}
	versions := &biz.PageVersionKeeper{Repo: store, Contents: contents, Policy: policy, Logger: logger, Jobs: jobs}
	versioner := &biz.PageVersionDispatcher{Repo: store, Queue: queue, Policy: policy, Logger: logger,
		Interval: time.Duration(cfg.PageVersionIntervalSeconds) * time.Second}
	tasks, dispatchers := data.QueueTasks{History: store, Deliver: deliveries.Deliver, Purge: expiry.Purge, SettlePage: upkeep.Settle, KeepVersions: versions.Keep}, []server.Dispatcher{dispatcher, hooks, cleaner, reminders, occurrences, snoozes, notifications, keeper, versioner}
	if cfg.ValidateStorage() == nil {
		objects := storage.New(cfg)
		generator := &biz.TimesheetGenerator{Repo: store, Files: objects, Renderer: timesheet.Renderer{}, MaxRows: int(cfg.TimesheetMaxRows), Logger: logger}
		maps.Copy(handlers, generator.Handlers())
		exports := &biz.FileGenerator{Repo: store, Renderer: timesheet.Renderer{}, Files: objects, MaxRows: int(cfg.ExportMaxRows), Logger: logger}
		handlers[biz.FileExportEvent] = exports.Handle
		dispatchers = append(dispatchers, &biz.ReportScheduler{
			Exports:  biz.FileExportUsecase{Repo: store, Outbox: outbox, Retention: time.Duration(cfg.ExportSeconds) * time.Second, Logger: logger},
			Interval: time.Duration(cfg.RecurrenceDispatchIntervalSeconds) * time.Second,
		})
		files := &biz.FileCleanup{Repo: store, Files: objects, Logger: logger, Jobs: jobs,
			OrphanAge: orphanAge(cfg)}
		tasks.Reclaim, tasks.Sweep = files.Reclaim, files.Sweep
		dispatchers = append(dispatchers, &biz.FileCleaner{Repo: store, Queue: queue, Logger: logger,
			Interval: time.Duration(cfg.StorageCleanupIntervalSeconds) * time.Second})
	}
	processor := data.NewQueueServer(data.RedisServerOf(cfg), int(cfg.WorkerConcurrency), logger, tasks)
	return server.NewWorker(processor, dispatchers...), func() { queue.Close() }, nil
}

// orphanAge returns how old an object without a record has to be before the cleanup takes it
// for lost. A confirmation copies the bytes before it commits their record, both within
// REQUEST_TIMEOUT. Twice that leaves room for clocks that differ.
func orphanAge(cfg *conf.Config) time.Duration {
	return time.Duration(max(int64(cfg.StorageUploadExpirySeconds), 2*int64(cfg.RequestTimeoutSeconds))) * time.Second
}

func newLogger(mode string, level slog.Level) *slog.Logger {
	opts := &slog.HandlerOptions{Level: level, ReplaceAttr: redact}
	var handler slog.Handler = slog.NewTextHandler(os.Stderr, opts)
	if mode == "production" {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	}
	return slog.New(telemetry.LogHandler{Handler: handler}).With("environment", mode)
}

func redact(_ []string, attr slog.Attr) slog.Attr {
	key := strings.ToLower(attr.Key)
	for _, sensitive := range []string{"password", "secret", "token", "authorization", "cookie", "key", "credential", "dsn"} {
		if strings.Contains(key, sensitive) {
			return slog.String(attr.Key, "[REDACTED]")
		}
	}
	return attr
}
