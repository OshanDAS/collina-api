package main

import (
	"os"

	bootstrap "github.com/OshanDAS/collina-api/internal"
)

// Commands:
//
//	go run ./cmd/main.go                 start the HTTP API (default)
//	go run ./cmd/main.go api             start the HTTP API
//	go run ./cmd/main.go worker          run background jobs (emails)
//	go run ./cmd/main.go seed superadmin create the first Super Admin
//	go run ./cmd/main.go seed invite ... invite a staff member
//	go run ./cmd/main.go migrate up      apply all database migrations
//	go run ./cmd/main.go migrate down 1  roll back the last migration
//	go run ./cmd/main.go migrate version show the current migration version
//	go run ./cmd/main.go help            list all commands
func main() {
	os.Exit(bootstrap.Run(os.Args[1:]))
}
