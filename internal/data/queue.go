package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"grindstone/internal/telemetry"
)

// Asynq stays inside this file so its pre-v1 API reaches no other package.

const (
	deliverTask = "outbox:deliver"
	purgeTask   = "trash:purge"
	reclaimTask = "storage:reclaim"
	sweepTask   = "storage:sweep"
	upkeepTask  = "page:upkeep"
	versionTask = "page:versions"
	// queueRetries covers transient database errors, for a delivery while claiming.
	// Delivery retries are scheduled by the outbox itself.
	queueRetries = 3
	// queueTaskTimeout outlasts biz.DeliveryTimeout and stays below biz.ClaimLease.
	queueTaskTimeout = 2 * time.Minute
	// sweepTimeout lets a sweep go through a bucket with millions of objects.
	sweepTimeout = time.Hour

	// drainTimeout is how long running deliveries may finish after Shutdown
	// starts. Then they are interrupted.
	drainTimeout = 8 * time.Second
	// ShutdownTimeout bounds Shutdown. After drainTimeout it leaves an
	// interrupted delivery time to record its outcome.
	ShutdownTimeout = 14 * time.Second

	// evictionCheckInterval is the pause while Redis does not answer.
	evictionCheckInterval = 10 * time.Second
)

func queueRedis(server RedisServer) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{Addr: server.Addr, Password: server.Password, DialTimeout: time.Second, ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second}
}

// Queue hands the IDs of outbox events, expired deletions, unused files and pages with
// new updates to workers through Redis.
type Queue struct{ client *asynq.Client }

// NewQueue connects lazily to redis. Close releases the connection.
func NewQueue(redis RedisServer) *Queue {
	return &Queue{client: asynq.NewClient(queueRedis(redis))}
}

func (q *Queue) Close() error { return q.client.Close() }

// Enqueue queues the event ID for delivery.
func (q *Queue) Enqueue(ctx context.Context, id string) error {
	// Any error, even one raised after Redis stored the task, leaves the event
	// to the dispatcher. A duplicate task is harmless because claims are exclusive.
	if err := q.enqueue(ctx, deliverTask, id); err != nil {
		return fmt.Errorf("enqueue outbox event: %w", err)
	}
	return nil
}

// EnqueuePurge queues the ID of an expired deletion. A duplicate task is harmless,
// because the purge looks again whether there is something to do.
func (q *Queue) EnqueuePurge(ctx context.Context, deletionID string) error {
	if err := q.enqueue(ctx, purgeTask, deletionID); err != nil {
		return fmt.Errorf("enqueue expired deletion: %w", err)
	}
	return nil
}

// EnqueueReclaim queues the ID of an unused file. A duplicate task is harmless,
// because the worker looks again whether the file is unused.
func (q *Queue) EnqueueReclaim(ctx context.Context, fileID string) error {
	if err := q.enqueue(ctx, reclaimTask, fileID); err != nil {
		return fmt.Errorf("enqueue unused file: %w", err)
	}
	return nil
}

// EnqueuePageUpkeep queues the ID of a page with new updates. A duplicate task is harmless,
// because the upkeep starts from what is stored then.
func (q *Queue) EnqueuePageUpkeep(ctx context.Context, pageID string) error {
	if err := q.enqueue(ctx, upkeepTask, pageID); err != nil {
		return fmt.Errorf("enqueue page upkeep: %w", err)
	}
	return nil
}

// EnqueuePageVersions queues the ID of a page that needs a version or has expired ones. A duplicate
// task is harmless, because the worker looks again whether there is something to do.
func (q *Queue) EnqueuePageVersions(ctx context.Context, pageID string) error {
	if err := q.enqueue(ctx, versionTask, pageID); err != nil {
		return fmt.Errorf("enqueue page versions: %w", err)
	}
	return nil
}

// EnqueueSweep queues one search for objects that no file names.
func (q *Queue) EnqueueSweep(ctx context.Context) error {
	if err := q.enqueue(ctx, sweepTask, "", asynq.Timeout(sweepTimeout)); err != nil {
		return fmt.Errorf("enqueue storage sweep: %w", err)
	}
	return nil
}

// enqueue queues a task. opts come after the usual options and replace them.
func (q *Queue) enqueue(ctx context.Context, kind, id string, opts ...asynq.Option) error {
	opts = append([]asynq.Option{asynq.MaxRetry(queueRetries), asynq.Timeout(queueTaskTimeout)}, opts...)
	_, err := q.client.EnqueueContext(ctx, asynq.NewTask(kind, []byte(id)), opts...)
	return err
}

// ConsumerHosts returns the host name of every process that takes tasks from the
// queue in redis. Each reports every five seconds. One that was killed stays
// listed for up to ten seconds, one that stops leaves at once. It takes no
// context, because asynq's Inspector accepts none: the timeouts of queueRedis
// bound the call instead.
func ConsumerHosts(redis RedisServer) ([]string, error) {
	inspector := asynq.NewInspector(queueRedis(redis))
	defer inspector.Close()
	servers, err := inspector.Servers()
	if err != nil {
		return nil, fmt.Errorf("list queue consumers: %w", err)
	}
	var hosts []string
	for _, server := range servers {
		if server.Status == "active" {
			hosts = append(hosts, server.Host)
		}
	}
	return hosts, nil
}

// QueueTasks are what a QueueServer does with a queued ID.
type QueueTasks struct {
	History *Store
	// Deliver takes the ID of an outbox event.
	Deliver func(ctx context.Context, eventID string) error
	// Purge takes the ID of an expired deletion.
	Purge func(ctx context.Context, deletionID string) error
	// Reclaim takes the ID of an unused file, and Sweep looks for objects that no
	// file names. Both are nil without object storage.
	Reclaim func(ctx context.Context, fileID string) error
	Sweep   func(ctx context.Context) error
	// SettlePage takes the ID of a page with new updates.
	SettlePage func(ctx context.Context, pageID string) error
	// KeepVersions takes the ID of a page that needs a version or has expired ones.
	KeepVersions func(ctx context.Context, pageID string) error
}

// QueueServer runs queued tasks with bounded concurrency.
type QueueServer struct {
	server *asynq.Server
	tasks  QueueTasks
	// draining ends when running tasks must stop.
	draining  context.Context
	interrupt context.CancelFunc

	redis      RedisServer
	logger     *slog.Logger
	background sync.WaitGroup
}

// NewQueueServer prepares a server that runs the tasks queued in redis.
func NewQueueServer(redis RedisServer, concurrency int, logger *slog.Logger, tasks QueueTasks) *QueueServer {
	logger = logger.With("component", "queue")
	draining, interrupt := context.WithCancel(context.Background())
	return &QueueServer{tasks: tasks, draining: draining, interrupt: interrupt, redis: redis, logger: logger, server: asynq.NewServer(queueRedis(redis), asynq.Config{
		Concurrency:     concurrency,
		Queues:          map[string]int{"default": 1},
		ShutdownTimeout: ShutdownTimeout,
		Logger:          queueLogger{logger},
		LogLevel:        asynq.WarnLevel,
		ErrorHandler: asynq.ErrorHandlerFunc(func(_ context.Context, t *asynq.Task, err error) {
			logger.Warn("queued task failed", "task", t.Type(), "error", err)
		}),
	})}
}

// Start begins processing in the background. Redis outages are retried
// internally, so Start does not wait for Redis.
func (s *QueueServer) Start() error {
	s.background.Go(s.checkEviction)
	return s.server.Start(asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
		id := string(t.Payload())
		run, name, attr := s.tasks.Deliver, "outbox.deliver", "outbox.event_id"
		switch t.Type() {
		case deliverTask:
		case purgeTask:
			run, name, attr = s.tasks.Purge, "trash.purge", "trash.deletion_id"
		case upkeepTask:
			run, name, attr = s.tasks.SettlePage, "page.upkeep", "page.id"
		case versionTask:
			run, name, attr = s.tasks.KeepVersions, "page.versions", "page.id"
		case reclaimTask:
			run, name, attr = s.tasks.Reclaim, "storage.reclaim", "storage.file_id"
		case sweepTask:
			run, name, attr = nil, "storage.sweep", "" // It is about no single file.
			if s.tasks.Sweep != nil {
				run = func(ctx context.Context, _ string) error { return s.tasks.Sweep(ctx) }
			}
		default:
			return fmt.Errorf("unknown task %q", t.Type())
		}
		if run == nil {
			return fmt.Errorf("no object storage for task %q: %w", t.Type(), asynq.SkipRetry)
		}
		attributes := []attribute.KeyValue{attribute.String("messaging.system", "asynq")}
		if attr != "" {
			attributes = append(attributes, attribute.String(attr, id))
		}
		ctx, span := telemetry.Tracer().Start(ctx, name, trace.WithSpanKind(trace.SpanKindConsumer), trace.WithAttributes(attributes...))
		defer span.End()
		// asynq drops a task whose own context ends without waiting for it, so
		// interrupt only the work itself.
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		defer context.AfterFunc(s.draining, cancel)()
		var err error
		if t.Type() == deliverTask {
			err = run(ctx, id)
		} else {
			err = s.maintenance(ctx, name, func() error { return run(ctx, id) })
		}
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "task not finished")
		}
		return err
	}))
}

// A maintenance task has no outbox event. Track its attempts by Asynq ID,
// never by a user resource ID. A stopped worker leaves a bounded lease.
func (s *QueueServer) maintenance(ctx context.Context, kind string, run func() error) error {
	taskID, ok := asynq.GetTaskID(ctx)
	deadline, timed := ctx.Deadline()
	if !ok || !timed {
		return fmt.Errorf("missing maintenance task ID or deadline")
	}
	db := s.tasks.History.db
	var sequence int64
	if err := db.WithContext(ctx).Raw(`INSERT INTO maintenance_attempts (task_id, kind, deadline)
		VALUES (?, ?, ?) RETURNING sequence`, taskID, kind, deadline).Scan(&sequence).Error; err != nil {
		return err
	}
	err := run()
	result := "completed"
	if err != nil {
		result = "maintenance_failed"
	}
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if failure := db.WithContext(record).Exec(`UPDATE maintenance_attempts SET result = ?, finished_at = now()
		WHERE task_id = ? AND sequence = ?`, result, taskID, sequence).Error; failure != nil {
		s.logger.ErrorContext(record, "maintenance outcome not recorded", "kind", kind, "error", failure)
	}
	return err
}

// Shutdown stops fetching tasks and waits for running ones. It interrupts those
// that outlast drainTimeout, so another worker can take them at once.
func (s *QueueServer) Shutdown() {
	defer time.AfterFunc(drainTimeout, s.interrupt).Stop()
	s.server.Shutdown()
	s.interrupt()
	s.background.Wait()
}

// checkEviction warns once when Redis may drop queued tasks to free memory. The
// dispatcher recovers their events, but only after biz.ClaimLease. It asks until
// Redis answers.
func (s *QueueServer) checkEviction() {
	redis := OpenRedis(s.redis)
	defer redis.Close()
	for {
		policy, err := redis.EvictionPolicy(s.draining)
		if err == nil {
			// The other policies spare keys without a lifetime, as tasks are.
			if strings.HasPrefix(policy, "allkeys-") {
				s.logger.Warn("Redis can evict queued jobs: set maxmemory-policy to volatile-lru or noeviction", "policy", policy)
			}
			return
		}
		select {
		case <-s.draining.Done():
			return
		case <-time.After(evictionCheckInterval):
		}
	}
}

type queueLogger struct{ *slog.Logger }

func (l queueLogger) Debug(args ...any) { l.Logger.Debug(fmt.Sprint(args...)) }
func (l queueLogger) Info(args ...any)  { l.Logger.Info(fmt.Sprint(args...)) }
func (l queueLogger) Warn(args ...any)  { l.Logger.Warn(fmt.Sprint(args...)) }
func (l queueLogger) Error(args ...any) { l.Logger.Error(fmt.Sprint(args...)) }

// Fatal follows the asynq.Logger contract, which exits the process.
func (l queueLogger) Fatal(args ...any) {
	l.Logger.Error(fmt.Sprint(args...))
	os.Exit(1)
}
