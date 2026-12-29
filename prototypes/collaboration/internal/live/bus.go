package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// channel is one for all documents. A busy installation would use one for each.
const channel = "collaboration"

// signal is what servers tell each other. Losing one delays the others until
// their next check and loses nothing: PostgreSQL holds the edits.
type signal struct {
	Kind     string `json:"kind"`
	Server   string `json:"server"`
	Document string `json:"document,omitempty"`
	// Presence is an awareness update.
	Presence []byte `json:"presence,omitempty"`
}

const (
	// savedSignal: the document has new updates in PostgreSQL.
	savedSignal = "saved"
	// accessSignal: a session or a role changed.
	accessSignal = "access"
	// presenceSignal: participants of the document came, moved or left.
	presenceSignal = "presence"
	// askSignal: a server opened the document and wants to know who is there.
	askSignal = "ask"
)

type bus struct {
	client *redis.Client
	out    chan signal
	log    *slog.Logger
}

// publish hands s over without waiting for Redis.
func (b *bus) publish(s signal) {
	select {
	case b.out <- s:
	default:
		b.log.Warn("signal dropped, Redis is behind", "kind", s.Kind, "document", s.Document)
	}
}

// send publishes signals until ctx ends.
func (b *bus) send(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case s := <-b.out:
			body, err := json.Marshal(s)
			if err != nil {
				b.log.Error("encode signal", "error", err)
				continue
			}
			ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
			if err := b.client.Publish(ctx, channel, body).Err(); err != nil {
				b.log.Warn("signal lost", "kind", s.Kind, "document", s.Document, "error", err)
			}
			cancel()
		}
	}
}

// receive calls handle for every signal, its own included, until ctx ends. The
// subscription comes back by itself after an outage.
func (b *bus) receive(ctx context.Context, handle func(signal)) {
	subscription := b.client.Subscribe(ctx, channel)
	defer subscription.Close()
	messages := subscription.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case message := <-messages:
			var s signal
			if err := json.Unmarshal([]byte(message.Payload), &s); err != nil {
				b.log.Error("decode signal", "error", err)
				continue
			}
			handle(s)
		}
	}
}
