package data

import (
	"context"
	"encoding/json"
	"log/slog"

	"grindstone/internal/biz"
)

const (
	// presenceChannel carries a biz.PagePresence as JSON in each message. It is apart from
	// liveChannel, because cursors move much more often than anything changes.
	presenceChannel = "live:presence"
	// presenceQueue is how many messages wait while Redis is slow.
	presenceQueue = 1024
)

// Presence carries what API replicas tell each other about the participants of open pages through
// Redis, which keeps none of it.
type Presence struct {
	redis  *Redis
	logger *slog.Logger
	queue  chan biz.PagePresence
	stop   context.CancelFunc
	done   chan struct{}
}

// NewPresence starts to send messages. Close it before cache.
func NewPresence(cache *Redis, logger *slog.Logger) *Presence {
	ctx, stop := context.WithCancel(context.Background())
	p := &Presence{redis: cache, logger: logger, queue: make(chan biz.PagePresence, presenceQueue), stop: stop, done: make(chan struct{})}
	go func() {
		defer close(p.done)
		p.send(ctx)
	}()
	return p
}

// Close sends what waits, unless Redis does not answer. Nothing may call Tell any more.
func (p *Presence) Close() {
	p.stop()
	<-p.done
	for {
		select {
		case m := <-p.queue:
			if err := p.publish(context.Background(), m); err != nil {
				return // The other replicas notice after a while.
			}
		default:
			return
		}
	}
}

// Tell implements biz.PresenceTeller.
func (p *Presence) Tell(m biz.PagePresence) {
	select {
	case p.queue <- m:
	default: // Redis is far behind, and participants give a sign of life again.
	}
}

func (p *Presence) send(ctx context.Context) {
	failing := false
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-p.queue:
			err := p.publish(context.WithoutCancel(ctx), m)
			// Many are lost in an outage, and one line says so.
			if err != nil && !failing {
				p.logger.Warn("participants of pages not announced", "error", err)
			}
			failing = err != nil
		}
	}
}

func (p *Presence) publish(ctx context.Context, m biz.PagePresence) error {
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	message, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return p.redis.client.Publish(ctx, presenceChannel, message).Err()
}

// Run calls receive for each message until ctx ends, and connected each time it begins to listen.
func (p *Presence) Run(ctx context.Context, connected func(), receive func(biz.PagePresence)) {
	p.redis.follow(ctx, p.logger, presenceChannel, connected, func(payload []byte) {
		var m biz.PagePresence
		if err := json.Unmarshal(payload, &m); err != nil {
			p.logger.WarnContext(ctx, "unreadable participants of a page", "error", err)
			return
		}
		receive(m)
	})
}
