// Package migrations embeds the golang-migrate SQL files so the binary can run
// `migrate up` without the files on disk. Never edit a migration that has been applied;
// add a new numbered file instead.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
