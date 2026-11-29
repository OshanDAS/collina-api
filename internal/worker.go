package internal

import (
	"context"
	"fmt"
	"time"

	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/jobs"
	"github.com/OshanDAS/collina-api/pkg/apptime"
	"github.com/OshanDAS/collina-api/pkg/database"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/mailer"
	"github.com/OshanDAS/collina-api/pkg/queue"
	"github.com/OshanDAS/collina-api/repositories"
	"github.com/hibiken/asynq"
)

// sessionCleanupEvery is how often the worker deletes expired session rows.
const sessionCleanupEvery = time.Hour

// runWorker processes background jobs from Redis until Ctrl+C / SIGTERM (asynq handles signals).
func runWorker() int {
	initCore()
	l := logger.Base()

	sender, err := mailer.New(appConfig.AppConfig.Mail)
	if err != nil {
		l.Error("Mailer is not configured", logger.SetError(err))
		return 1
	}

	if err := database.Init(); err != nil {
		l.Error("Failed to connect to MySQL", logger.SetError(err))
		return 1
	}
	defer database.Close(database.Connections.Write)
	repositories.InitRepositories(database.Connections.Write)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go cleanupSessions(ctx)

	srv := asynq.NewServer(queue.RedisOpt(appConfig.AppConfig.Redis), asynq.Config{
		Concurrency: 5,
		Logger:      asynqLogger{l},
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
			retried, _ := asynq.GetRetryCount(ctx)
			maxRetry, _ := asynq.GetMaxRetry(ctx)
			l.Error("Job failed", logger.SetString("type", task.Type()), logger.SetInt("retry", retried),
				logger.SetInt("maxRetry", maxRetry), logger.SetError(err))
		}),
	})

	mux := asynq.NewServeMux()
	mux.Handle(jobs.TypeEmailSend, jobs.EmailHandler{Sender: sender})

	l.Info("Collina worker is starting", logger.SetString("mailProvider", appConfig.AppConfig.Mail.Provider))
	if err := srv.Run(mux); err != nil {
		l.Error("Worker stopped with error", logger.SetError(err))
		return 1
	}
	l.Info("Worker stopped")
	return 0
}

// cleanupSessions deletes expired sessions now and then every hour.
func cleanupSessions(ctx context.Context) {
	ticker := time.NewTicker(sessionCleanupEvery)
	defer ticker.Stop()
	for {
		if err := repositories.DataRepository.MemberSession.DeleteExpired(apptime.Now(), nil); err != nil {
			logger.Base().Warn("Session cleanup failed", logger.SetError(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// asynqLogger sends asynq's own log lines to our logger.
type asynqLogger struct{ l *logger.Logger }

func (a asynqLogger) Debug(args ...interface{}) { a.l.Debug(fmt.Sprint(args...)) }
func (a asynqLogger) Info(args ...interface{})  { a.l.Info(fmt.Sprint(args...)) }
func (a asynqLogger) Warn(args ...interface{})  { a.l.Warn(fmt.Sprint(args...)) }
func (a asynqLogger) Error(args ...interface{}) { a.l.Error(fmt.Sprint(args...)) }
func (a asynqLogger) Fatal(args ...interface{}) { a.l.Fatal(fmt.Sprint(args...)) }
