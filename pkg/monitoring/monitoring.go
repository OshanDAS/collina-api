// Package monitoring times handler execution. Today it logs durations at debug level;
// Sentry/APM can be hooked in here later without touching handlers.
package monitoring

import (
	"time"

	"github.com/OshanDAS/collina-api/pkg/logger"
)

// Tracker is returned by StartTracking and passed to EndTracking.
type Tracker struct {
	name  string
	start time.Time
}

// InitService prepares monitoring (no-op until an APM provider is added).
func InitService() {}

// StartTracking starts timing an operation:
//
//	performance := monitoring.StartTracking("GetHealth")
//	defer monitoring.EndTracking(performance)
func StartTracking(name string) Tracker {
	return Tracker{name: name, start: time.Now()}
}

// EndTracking logs how long the operation took.
func EndTracking(t Tracker) {
	logger.Base().Debug("performance", logger.SetString("operation", t.name), logger.SetInt64("ms", time.Since(t.start).Milliseconds()))
}
