package internal

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/pkg/apptime"
	"github.com/OshanDAS/collina-api/pkg/cache"
	"github.com/OshanDAS/collina-api/pkg/config"
	"github.com/OshanDAS/collina-api/pkg/database"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/pkg/monitoring"
	"github.com/OshanDAS/collina-api/pkg/queue"
	"github.com/OshanDAS/collina-api/repositories"
	"github.com/OshanDAS/collina-api/transport/http"
)

const usage = `Collina API

Usage:
  go run ./cmd/main.go [command] [args]

Commands:
  api                     Start the HTTP API (default when no command is given)
  worker                  Run background jobs (emails); needs Redis
  seed superadmin         Create the first Super Admin from SEED_ADMIN_* env vars (once)
  seed invite --name N --email E --role R
                          Invite a staff member (admin | editor | sales)
  migrate up              Apply all pending database migrations
  migrate down [n]        Roll back the last n migrations (default 1)
  migrate version         Print the current migration version
  migrate force <version> Mark a version as applied after fixing a failed migration
  help                    Show this help
`

// Run is the single entry point for every command. It returns the process exit code.
func Run(args []string) int {
	command := "api"
	if len(args) > 0 {
		command = args[0]
		args = args[1:]
	}

	switch command {
	case "help", "-h", "--help":
		fmt.Print(usage)
		return 0
	case "api":
		return runAPI()
	case "worker":
		return runWorker()
	case "seed":
		return runSeed(args)
	case "migrate":
		return runMigrate(args)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", command, usage)
		return 2
	}
}

// initCore loads configuration and sets up the logger and time zone. Every command needs these.
func initCore() {
	config.LoadDotEnv(".env")
	config.ParseAppConfig()
	config.InitLogConfig()
	logger.Setup(config.AppConf.ServiceName, config.AppConf.Version, config.LogConf)
	appConfig.ParseApplicationConfig()
	apptime.Init(config.AppConf.Timezone)
	monitoring.InitService()
}

func runAPI() int {
	initCore()
	l := logger.Base()

	// MySQL initialization
	if err := database.Init(); err != nil {
		l.Error("Failed to connect to MySQL", logger.SetError(err))
		return 1
	}
	defer database.Close(database.Connections.Write)
	repositories.InitRepositories(database.Connections.Write)

	// Redis initialization. The API still starts without Redis so health can report it,
	// but features that need it (rate limits, cache, jobs) will fail until it is up.
	if err := cache.Init(appConfig.AppConfig.Redis); err != nil {
		l.Warn("Redis is not reachable; continuing without it", logger.SetError(err))
	}
	defer cache.Close()

	// Background job queue (emails). Jobs are run by the `worker` command.
	queue.Init(appConfig.AppConfig.Redis)
	defer queue.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// HTTP transport initialization
	if err := http.ListenAndServe(ctx); err != nil {
		l.Error("HTTP server stopped with error", logger.SetError(err))
		return 1
	}
	l.Info("HTTP server stopped")
	return 0
}
