// Package cache wraps the Redis client used for rate limits, login lockout, the public API cache,
// the maintenance flag and (from M2) the background job queue.
package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisConfiguration lives in config/redis.yaml (loaded by the app config package).
type RedisConfiguration struct {
	Addr      string `yaml:"addr" env:"COLLINA_REDIS_ADDR"`
	DB        int    `yaml:"db" env:"COLLINA_REDIS_DB"`
	Password  string `yaml:"-" env:"COLLINA_REDIS_PASSWORD"`
	KeyPrefix string `yaml:"key_prefix" env:"COLLINA_REDIS_KEY_PREFIX"`
}

var (
	client *redis.Client
	prefix string
)

// ErrNotInitialised is returned when Redis was never configured.
var ErrNotInitialised = errors.New("redis not initialised")

// Init creates the client and pings it. The client is kept even if the ping fails,
// so it reconnects automatically once Redis is up.
func Init(conf RedisConfiguration) error {
	client = redis.NewClient(&redis.Options{Addr: conf.Addr, DB: conf.DB, Password: conf.Password})
	prefix = conf.KeyPrefix
	return Ping(context.Background())
}

// Client returns the raw client (nil before Init).
func Client() *redis.Client { return client }

// Key namespaces a key with the configured prefix, e.g. Key("ratelimit:login:x") → "collina:ratelimit:login:x".
func Key(k string) string { return prefix + k }

// Ping checks Redis with a short timeout (used by the health check).
func Ping(ctx context.Context) error {
	if client == nil {
		return ErrNotInitialised
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return client.Ping(ctx).Err()
}

// Close closes the client; safe to call before Init.
func Close() {
	if client != nil {
		_ = client.Close()
	}
}
