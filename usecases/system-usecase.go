package usecases

import (
	"context"

	"github.com/OshanDAS/collina-api/constant"
	"github.com/OshanDAS/collina-api/pkg/apptime"
	"github.com/OshanDAS/collina-api/pkg/cache"
	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/config"
	"github.com/OshanDAS/collina-api/pkg/database"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/OshanDAS/collina-api/transport/http/endpoint"
)

type SystemUsecase struct{}

// Health check hooks — variables so tests can replace them.
var (
	pingDatabase = database.Ping
	pingRedis    = cache.Ping
)

// GetHealth checks MySQL and Redis. It returns healthy=false when either is down.
// (GET /health)
func (uc SystemUsecase) GetHealth(ctx context.Context) (response constant.CommonResponse, healthy bool) {
	l := logger.From(ctx)

	result := endpoint.HealthResult{
		Status:  endpoint.Ok,
		Service: config.AppConf.ServiceName,
		Version: config.AppConf.Version,
		Mode:    config.AppConf.Mode,
		Time:    apptime.Now(),
	}
	result.Checks.Database = endpoint.Up
	result.Checks.Redis = endpoint.Up
	healthy = true

	if err := pingDatabase(); err != nil {
		l.Warn("Health: database is down", logger.SetError(err))
		result.Checks.Database = endpoint.Down
		healthy = false
	}
	if err := pingRedis(ctx); err != nil {
		l.Warn("Health: redis is down", logger.SetError(err))
		result.Checks.Redis = endpoint.Down
		healthy = false
	}

	response = constant.CommonResponse{Result: result, Code: codes.OK, Message: "I'm healthy"}
	if !healthy {
		result.Status = endpoint.Degraded
		response.Result = result
		response.Code = codes.ServiceDegraded
		response.Message = "One or more dependencies are down"
	}
	return response, healthy
}
