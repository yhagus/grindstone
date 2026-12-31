package data

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"grindstone/internal/conf"
)

// redisLog sends go-redis's internal messages, such as failed pool dials,
// through the application's default slog logger, so production logs stay JSON.
type redisLog struct{}

func (redisLog) Printf(ctx context.Context, format string, v ...any) {
	slog.Default().WarnContext(ctx, fmt.Sprintf(format, v...), "component", "redis")
}

func init() { redis.SetLogger(redisLog{}) }

// RedisServer is where Redis listens and the password it asks for. An empty
// Password sends none.
type RedisServer struct{ Addr, Password string }

// RedisServerOf returns the Redis that cfg names.
func RedisServerOf(cfg *conf.Config) RedisServer {
	return RedisServer{Addr: cfg.RedisAddr, Password: cfg.RedisPassword}
}

type Redis struct{ client *redis.Client }

// OpenRedis connects lazily to server. Close releases the connections.
func OpenRedis(server RedisServer) *Redis {
	return &Redis{client: redis.NewClient(&redis.Options{
		Addr: server.Addr, Password: server.Password, DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second,
		ContextTimeoutEnabled: true, MaxRetries: -1,
	})}
}

func (r *Redis) Close() error                   { return r.client.Close() }
func (r *Redis) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }

// EvictionPolicy returns the maxmemory policy, empty when Redis does not tell.
// It reads INFO, because managed services block CONFIG.
func (r *Redis) EvictionPolicy(ctx context.Context) (string, error) {
	info, err := r.client.InfoMap(ctx, "memory").Result()
	return info["Memory"]["maxmemory_policy"], err
}

func (r *Redis) Get(ctx context.Context, key string) ([]byte, bool, error) {
	value, err := r.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false, nil
	}
	return value, err == nil, err
}
func (r *Redis) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}
func (r *Redis) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// hitScript counts a request in a fixed window that starts with its first hit.
var hitScript = redis.NewScript(`local hits = redis.call('INCR', KEYS[1])
if hits == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return hits`)

// Hit records one request against key and returns the count in its current window.
func (r *Redis) Hit(ctx context.Context, key string, window time.Duration) (int64, error) {
	return hitScript.Run(ctx, r.client, []string{key}, window.Milliseconds()).Int64()
}

func (r *Redis) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return r.client.PExpire(ctx, key, ttl).Err()
}

// Empty reports whether the target Redis database is safe for an offline restore.
func (r *Redis) Empty(ctx context.Context) (bool, error) {
	n, err := r.client.DBSize(ctx).Result()
	return n == 0, err
}
