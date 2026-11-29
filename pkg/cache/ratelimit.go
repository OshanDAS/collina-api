package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Counters for rate limits and login lockout use a fixed window: the first hit creates the key
// with an expiry, later hits only increment it, and Redis deletes it when the window ends.

// Hit adds one to the counter and returns the new count and the time left in the window.
func Hit(ctx context.Context, key string, window time.Duration) (count int64, retryAfter time.Duration, err error) {
	if client == nil {
		return 0, 0, ErrNotInitialised
	}
	k := Key(key)
	pipe := client.TxPipeline()
	incr := pipe.Incr(ctx, k)
	pipe.ExpireNX(ctx, k, window) // only sets the expiry on the first hit
	ttl := pipe.PTTL(ctx, k)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, 0, err
	}
	return incr.Val(), positive(ttl.Val()), nil
}

// Peek returns the counter without changing it (0 when the key doesn't exist).
func Peek(ctx context.Context, key string) (count int64, retryAfter time.Duration, err error) {
	if client == nil {
		return 0, 0, ErrNotInitialised
	}
	k := Key(key)
	pipe := client.Pipeline()
	get := pipe.Get(ctx, k)
	ttl := pipe.PTTL(ctx, k)
	_, _ = pipe.Exec(ctx) // a missing key is a redis.Nil error on get; handled below
	if errors.Is(get.Err(), redis.Nil) {
		return 0, 0, nil
	}
	if get.Err() != nil {
		return 0, 0, get.Err()
	}
	n, err := get.Int64()
	if err != nil {
		return 0, 0, err
	}
	return n, positive(ttl.Val()), nil
}

// Allow counts one request against limit per window. allowed is false once the limit is passed.
func Allow(ctx context.Context, key string, limit int64, window time.Duration) (allowed bool, retryAfter time.Duration, err error) {
	n, ttl, err := Hit(ctx, key, window)
	if err != nil {
		return false, 0, err
	}
	return n <= limit, ttl, nil
}

// Del deletes keys (e.g. clears the failed-login counter after a successful login).
func Del(ctx context.Context, keys ...string) error {
	if client == nil {
		return ErrNotInitialised
	}
	full := make([]string, len(keys))
	for i, k := range keys {
		full[i] = Key(k)
	}
	return client.Del(ctx, full...).Err()
}

func positive(d time.Duration) time.Duration {
	if d < 0 {
		return 0
	}
	return d
}

// Expire resets a key's expiry (e.g. a full lockout period starts at the 5th failed login).
func Expire(ctx context.Context, key string, d time.Duration) error {
	if client == nil {
		return ErrNotInitialised
	}
	return client.Expire(ctx, Key(key), d).Err()
}
