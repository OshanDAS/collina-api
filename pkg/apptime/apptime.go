// Package apptime keeps one rule: store and compare in UTC, convert to the display
// time zone (Asia/Colombo) only when formatting for people.
package apptime

import "time"

var local = time.UTC

// Init sets the display time zone, e.g. "Asia/Colombo". Unknown names fall back to UTC.
func Init(tz string) {
	if loc, err := time.LoadLocation(tz); err == nil {
		local = loc
	}
}

// Now returns the current time in UTC. Use this for every value written to the database.
func Now() time.Time { return time.Now().UTC() }

// ToLocal converts a time to the display time zone.
func ToLocal(t time.Time) time.Time { return t.In(local) }

// Location returns the display time zone.
func Location() *time.Location { return local }
