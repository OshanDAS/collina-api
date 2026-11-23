package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/transport/http/endpoint"
)

func TestGetHealth(t *testing.T) {
	origDB, origRedis := pingDatabase, pingRedis
	t.Cleanup(func() { pingDatabase, pingRedis = origDB, origRedis })

	ok := func() error { return nil }
	okCtx := func(context.Context) error { return nil }
	fail := func(context.Context) error { return errors.New("connection refused") }

	pingDatabase, pingRedis = ok, okCtx
	res, healthy := SystemUsecase{}.GetHealth(context.Background())
	if !healthy || res.Code != codes.OK {
		t.Fatalf("expected healthy, got %+v", res)
	}

	pingRedis = fail
	res, healthy = SystemUsecase{}.GetHealth(context.Background())
	result := res.Result.(endpoint.HealthResult)
	if healthy || res.Code != codes.ServiceDegraded || result.Checks.Redis != endpoint.Down || result.Checks.Database != endpoint.Up {
		t.Fatalf("expected degraded with redis down, got %+v", res)
	}
}
