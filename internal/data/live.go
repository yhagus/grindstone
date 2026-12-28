package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"grindstone/internal/biz"
)

const (
	// liveChannel carries a biz.LiveChange as JSON in each message.
	liveChannel = "live:changes"
	// publishTimeout bounds one attempt to announce changes.
	publishTimeout = 3 * time.Second
	liveRetryDelay = time.Second
	// liveSilence is how long a subscription may be quiet before it has to answer a ping.
	liveSilence = 5 * time.Second
)

// viewableItem is what decides who may view a work item, and whether it is in the Trash.
type viewableItem struct {
	biz.ItemAccess
	trashed bool
}

// viewableItems returns the work items with ids that are stored, those in the Trash included.
func viewableItems(ctx context.Context, from interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}, ids []string) (map[string]viewableItem, error) {
	rows, err := from.QueryContext(ctx, `SELECT work_items.id::text, COALESCE(project_nodes.parent_id, project_nodes.project_id)::text, COALESCE(work_items.created_by::text, ''),
			ARRAY_TO_STRING(ARRAY(SELECT user_id FROM work_item_assignees WHERE item_id = work_items.id), ','), work_items.deletion_id IS NOT NULL
		FROM work_items JOIN project_nodes ON project_nodes.id = work_items.list_id WHERE work_items.id = ANY($1::uuid[])`, anyOf(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	placed := make(map[string]viewableItem, len(ids))
	for rows.Next() {
		var id, assignees string
		var p viewableItem
		if err := rows.Scan(&id, &p.ScopeID, &p.CreatorID, &assignees, &p.trashed); err != nil {
			return nil, err
		}
		if assignees != "" {
			p.AssigneeIDs = strings.Split(assignees, ",")
		}
		placed[id] = p
	}
	return placed, rows.Err()
}

// Publisher announces the committed changes of a Store to every API replica through Redis. It
// works in the background, so a change neither waits for it nor fails with it. A nil
// *Publisher announces nothing.
type Publisher struct {
	pool   *sql.DB
	redis  *Redis
	logger *slog.Logger
	wake   chan struct{}
	stop   context.CancelFunc
	done   chan struct{}

	mu      sync.Mutex
	pending biz.LiveChange
}

// NewPublisher starts a publisher. Close it before pool and cache.
func NewPublisher(pool *sql.DB, cache *Redis, logger *slog.Logger) *Publisher {
	ctx, stop := context.WithCancel(context.Background())
	p := &Publisher{pool: pool, redis: cache, logger: logger, wake: make(chan struct{}, 1), stop: stop, done: make(chan struct{})}
	go func() {
		defer close(p.done)
		p.run(ctx)
	}()
	return p
}

// Close announces what is still waiting, in one last attempt.
func (p *Publisher) Close() {
	p.stop()
	<-p.done
	if err := p.publish(context.Background()); err != nil {
		p.logger.Warn("live changes lost at shutdown", "error", err)
	}
}

func (p *Publisher) add(r record) {
	if p == nil {
		return
	}
	change := r.change()
	if change.IsEmpty() {
		return
	}
	p.mu.Lock()
	p.pending = p.pending.Merge(change)
	p.mu.Unlock()
	select {
	case p.wake <- struct{}{}:
	default: // The next message takes everything that waits.
	}
}

func (p *Publisher) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.wake:
		}
		for {
			err := p.publish(ctx)
			if err == nil || ctx.Err() != nil {
				break
			}
			p.logger.Warn("live changes not announced yet", "error", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(liveRetryDelay):
			}
		}
	}
}

// publish sends everything that waits as one message, and keeps it when that fails.
func (p *Publisher) publish(ctx context.Context) (err error) {
	p.mu.Lock()
	waiting := p.pending
	p.pending = biz.LiveChange{}
	p.mu.Unlock()
	if waiting.IsEmpty() {
		return nil
	}
	defer func() {
		if err != nil {
			p.mu.Lock()
			p.pending = waiting.Merge(p.pending)
			p.mu.Unlock()
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	change, err := p.placed(ctx, waiting)
	if err != nil {
		return err
	}
	message, err := json.Marshal(change)
	if err != nil {
		return err
	}
	return p.redis.client.Publish(ctx, liveChannel, message).Err()
}

// placed returns the change with what decides about access to its work items now. That is as of
// this moment, so it can include a later change, which has a message of its own.
func (p *Publisher) placed(ctx context.Context, c biz.LiveChange) (biz.LiveChange, error) {
	var ids []string
	for _, w := range c.Workspaces {
		for _, i := range w.Items {
			ids = append(ids, i.ID)
		}
	}
	if len(ids) == 0 {
		return c, nil
	}
	now, err := viewableItems(ctx, p.pool, ids)
	if err != nil {
		return biz.LiveChange{}, err
	}
	filled := biz.LiveChange{Everything: c.Everything, Sessions: c.Sessions, Workspaces: make(map[string]biz.WorkspaceChange, len(c.Workspaces))}
	for id, w := range c.Workspaces {
		items := make([]biz.ItemChange, len(w.Items))
		for n, i := range w.Items {
			at, stored := now[i.ID]
			if stored {
				i.Now = &at.ItemAccess
			}
			i.Gone = !stored || at.trashed
			items[n] = i
		}
		w.Items = items
		filled.Workspaces[id] = w
	}
	return filled, nil
}

// LiveFeed receives what every Publisher announces.
type LiveFeed struct {
	Redis  *Redis
	Logger *slog.Logger
}

// Run calls receive for each change until ctx ends. It calls connected each time it begins to
// listen, because what was announced before that is lost.
func (f LiveFeed) Run(ctx context.Context, connected func(), receive func(biz.LiveChange)) {
	for ctx.Err() == nil {
		err := f.listen(ctx, connected, receive)
		if ctx.Err() != nil {
			return
		}
		f.Logger.WarnContext(ctx, "live changes interrupted", "error", err)
		select {
		case <-ctx.Done():
		case <-time.After(liveRetryDelay):
		}
	}
}

// listen returns when the connection is lost. The client could connect again by itself, but
// would not tell that messages are missing.
func (f LiveFeed) listen(ctx context.Context, connected func(), receive func(biz.LiveChange)) error {
	subscription := f.Redis.client.Subscribe(ctx, liveChannel)
	defer subscription.Close()
	defer context.AfterFunc(ctx, func() { subscription.Close() })()
	asked := false
	for {
		message, err := subscription.ReceiveTimeout(ctx, liveSilence)
		if timeout, ok := errors.AsType[net.Error](err); ok && timeout.Timeout() && !asked {
			asked = true
			if err := subscription.Ping(ctx); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		asked = false
		switch message := message.(type) {
		case *redis.Subscription:
			connected()
		case *redis.Message:
			var change biz.LiveChange
			if err := json.Unmarshal([]byte(message.Payload), &change); err != nil {
				// Another version can say something that this one does not understand.
				f.Logger.WarnContext(ctx, "unreadable live change", "error", err)
				change = biz.LiveChange{Everything: true, Sessions: true}
			}
			receive(change)
		}
	}
}

// liveSessions returns those of sessions that Authenticate would still accept a token of, and
// that also meet the condition on "sessions".
func liveSessions(db *gorm.DB, sessions []biz.LiveSession, condition string, args ...any) ([]biz.LiveSession, error) {
	ids, generations := make([]string, len(sessions)), make(map[string]int, len(sessions))
	for i, s := range sessions {
		ids[i], generations[s.ID] = s.ID, s.Generation
	}
	var rows []session
	err := db.Select("id", "user_id", "identity_generation").
		Where("id = ANY(?::uuid[]) AND revoked_at IS NULL AND expires_at > CURRENT_TIMESTAMP(6)", anyOf(ids)).
		Where(`EXISTS (SELECT FROM user_identities JOIN user_provider_links USING (user_id) JOIN sign_in_providers USING (provider)
			JOIN sign_in_provider_identities USING (provider, identity_type)
			WHERE user_id = sessions.user_id AND provider = sessions.provider AND user_identities.enabled AND sign_in_providers.enabled
			AND identity_type = COALESCE(sessions.active_identity, identity_type))`).
		Where(condition, args...).Find(&rows).Error
	var live []biz.LiveSession
	for _, row := range rows {
		if generations[row.ID] == row.IdentityGeneration {
			live = append(live, biz.LiveSession{ID: row.ID, UserID: row.UserID, Generation: row.IdentityGeneration})
		}
	}
	return live, err
}

// LiveSessions implements biz.LiveRepo.
func (s *Store) LiveSessions(ctx context.Context, sessions []biz.LiveSession) ([]biz.LiveSession, error) {
	return liveSessions(s.db.WithContext(ctx), sessions, "true")
}

// LiveAccess implements biz.LiveRepo.
func (s *Store) LiveAccess(ctx context.Context, workspaceID string, sessions []biz.LiveSession) (biz.AccessState, []biz.LiveSession, error) {
	var state biz.AccessState
	var members []biz.LiveSession
	err := s.WithAccessSnapshot(ctx, func(tx *gorm.DB, _ *Store) error {
		var err error
		members, err = liveSessions(tx, sessions, `active_identity = ? AND EXISTS (SELECT FROM workspace_memberships
			WHERE workspace_id = ? AND user_id = sessions.user_id)`, biz.StaffIdentity, workspaceID)
		if err != nil || len(members) == 0 {
			return err // The state would serve nobody.
		}
		state, err = workspaceWriter{tx}.WorkspaceAccess(ctx, workspaceID)
		return err
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = biz.NotFound
	}
	return state, members, err
}
