// Package queue wraps the asynq client the API uses to queue background jobs (emails now;
// image processing and site revalidation later). Jobs live in Redis; the worker runs them.
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/OshanDAS/collina-api/pkg/cache"
	"github.com/hibiken/asynq"
)

// MaxRetry is how many times a failed job is retried, with asynq's exponential backoff (TD §8).
const MaxRetry = 5

var client *asynq.Client

// ErrNotInitialised is returned when Enqueue is called before Init.
var ErrNotInitialised = errors.New("queue not initialised")

// RedisOpt builds the asynq connection from the shared Redis config.
func RedisOpt(conf cache.RedisConfiguration) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{Addr: conf.Addr, Password: conf.Password, DB: conf.DB}
}

// Init creates the client. It doesn't connect until the first Enqueue.
func Init(conf cache.RedisConfiguration) {
	client = asynq.NewClient(RedisOpt(conf))
}

// Close closes the client; safe before Init.
func Close() {
	if client != nil {
		_ = client.Close()
	}
}

// Enqueue queues a job of type taskType with payload encoded as JSON.
func Enqueue(ctx context.Context, taskType string, payload interface{}) error {
	if client == nil {
		return ErrNotInitialised
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err = client.EnqueueContext(ctx, asynq.NewTask(taskType, data), asynq.MaxRetry(MaxRetry), asynq.Timeout(time.Minute))
	return err
}
