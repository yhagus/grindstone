package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"slices"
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

// placedItems returns the work items with ids that are stored, those in the Trash included.
func placedItems(ctx context.Context, from interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}, ids []string) (map[string]biz.PlacedItem, error) {
	rows, err := from.QueryContext(ctx, `SELECT work_items.id::text, COALESCE(project_nodes.parent_id, project_nodes.project_id)::text, COALESCE(work_items.created_by::text, ''),
			ARRAY_TO_STRING(ARRAY(SELECT user_id FROM work_item_assignees WHERE item_id = work_items.id), ','), work_items.deletion_id IS NOT NULL
		FROM work_items JOIN project_nodes ON project_nodes.id = work_items.list_id WHERE work_items.id = ANY($1::uuid[])`, anyOf(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	placed := make(map[string]biz.PlacedItem, len(ids))
	for rows.Next() {
		var id, assignees string
		var p biz.PlacedItem
		if err := rows.Scan(&id, &p.ScopeID, &p.CreatorID, &assignees, &p.Trashed); err != nil {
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
	redis  *Redis
	logger *slog.Logger
	wake   chan struct{}
	stop   context.CancelFunc
	done   chan struct{}

	mu      sync.Mutex
	pending biz.LiveChange
}

// NewPublisher starts a publisher. Close it before cache.
func NewPublisher(cache *Redis, logger *slog.Logger) *Publisher {
	ctx, stop := context.WithCancel(context.Background())
	p := &Publisher{redis: cache, logger: logger, wake: make(chan struct{}, 1), stop: stop, done: make(chan struct{})}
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
	message, err := json.Marshal(waiting)
	if err != nil {
		return err
	}
	return p.redis.client.Publish(ctx, liveChannel, message).Err()
}

// LiveFeed receives what every Publisher announces.
type LiveFeed struct {
	Redis  *Redis
	Logger *slog.Logger
}

// Run calls receive for each change until ctx ends. It calls connected each time it begins to
// listen, because what was announced before that is lost.
func (f LiveFeed) Run(ctx context.Context, connected func(), receive func(biz.LiveChange)) {
	f.Redis.follow(ctx, f.Logger, liveChannel, connected, func(payload []byte) {
		var change biz.LiveChange
		if err := json.Unmarshal(payload, &change); err != nil {
			// Another version can say something that this one does not understand.
			f.Logger.WarnContext(ctx, "unreadable live change", "error", err)
			change = biz.LiveChange{Everything: true, Sessions: biz.SessionChange{All: true}}
		}
		receive(change)
	})
}

// follow calls receive for each message in the channel until ctx ends, and connected each time it
// begins to listen.
func (r *Redis) follow(ctx context.Context, logger *slog.Logger, channel string, connected func(), receive func(payload []byte)) {
	for ctx.Err() == nil {
		err := r.listen(ctx, channel, connected, receive)
		if ctx.Err() != nil {
			return
		}
		logger.WarnContext(ctx, "live changes interrupted", "channel", channel, "error", err)
		select {
		case <-ctx.Done():
		case <-time.After(liveRetryDelay):
		}
	}
}

// listen returns when the connection is lost. The client could connect again by itself, but
// would not tell that messages are missing.
func (r *Redis) listen(ctx context.Context, channel string, connected func(), receive func(payload []byte)) error {
	subscription := r.client.Subscribe(ctx, channel)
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
			receive([]byte(message.Payload))
		}
	}
}

// canGoOn is SQL for whether Authenticate would still accept a token of a session, apart from the
// identity that the token names.
const canGoOn = `sessions.revoked_at IS NULL AND sessions.expires_at > CURRENT_TIMESTAMP(6)
	AND EXISTS (SELECT FROM user_identities JOIN user_provider_links USING (user_id) JOIN sign_in_providers USING (provider)
		JOIN sign_in_provider_identities USING (provider, identity_type)
		WHERE user_id = sessions.user_id AND provider = sessions.provider AND user_identities.enabled AND sign_in_providers.enabled
		AND identity_type = COALESCE(sessions.active_identity, identity_type))`

// liveSessions returns those of sessions that Authenticate would still accept a token of.
func liveSessions(db *gorm.DB, sessions []biz.LiveSession) ([]session, error) {
	ids, generations := make([]string, len(sessions)), make(map[string]int, len(sessions))
	for i, s := range sessions {
		ids[i], generations[s.ID] = s.ID, s.Generation
	}
	var rows []session
	err := db.Select("id", "user_id", "identity_generation", "active_identity").
		Where("id = ANY(?::uuid[])", anyOf(ids)).Where(canGoOn).Find(&rows).Error
	return slices.DeleteFunc(rows, func(row session) bool { return generations[row.ID] != row.IdentityGeneration }), err
}

func (s session) live() biz.LiveSession {
	return biz.LiveSession{ID: s.ID, UserID: s.UserID, Generation: s.IdentityGeneration}
}

// LiveSessions implements biz.LiveRepo.
func (s *Store) LiveSessions(ctx context.Context, sessions []biz.LiveSession) ([]biz.LiveSession, error) {
	rows, err := liveSessions(s.db.WithContext(ctx), sessions)
	live := make([]biz.LiveSession, len(rows))
	for i, row := range rows {
		live[i] = row.live()
	}
	return live, err
}

// LiveRights implements biz.LiveRepo.
func (s *Store) LiveRights(ctx context.Context, workspaceID string, sessions []biz.LiveSession, itemIDs, pageIDs []string) (biz.LiveRights, error) {
	var rights biz.LiveRights
	err := s.WithAccessSnapshot(ctx, func(tx *gorm.DB, _ *Store) error {
		rows, err := liveSessions(tx, sessions)
		if err != nil {
			return err
		}
		userIDs := make([]string, len(rows))
		for i, row := range rows {
			userIDs[i] = row.UserID
		}
		var memberIDs []string
		if err := tx.Model(&workspaceMembership{}).Where("workspace_id = ? AND user_id = ANY(?::uuid[])", workspaceID, anyOf(userIDs)).Pluck("user_id", &memberIDs).Error; err != nil {
			return err
		}
		for _, row := range rows {
			rights.Live = append(rights.Live, row.live())
			if row.entity().ActiveIdentity == biz.StaffIdentity && slices.Contains(memberIDs, row.UserID) {
				rights.Members = append(rights.Members, row.live())
			}
		}
		if len(rights.Members) == 0 {
			return nil // The rest would serve nobody.
		}
		if rights.State, err = (workspaceWriter{tx}).WorkspaceAccess(ctx, workspaceID); err != nil {
			return err
		}
		if len(pageIDs) > 0 {
			if rights.Pages, err = placedPages(tx, workspaceID, pageIDs); err != nil {
				return err
			}
		}
		if len(itemIDs) == 0 {
			return nil
		}
		rights.Items, err = placedItems(ctx, tx.Statement.ConnPool, itemIDs)
		return err
	})
	return rights, err
}
