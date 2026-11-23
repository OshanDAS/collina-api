package internal

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/OshanDAS/collina-api/db/migrations"
	"github.com/OshanDAS/collina-api/pkg/database"
	"github.com/OshanDAS/collina-api/pkg/logger"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// runMigrate applies or rolls back the SQL files embedded from db/migrations.
func runMigrate(args []string) int {
	initCore()
	l := logger.Base()

	if len(args) == 0 {
		fmt.Fprint(os.Stderr, "missing migrate action (up | down [n] | version | force <version>)\n")
		return 2
	}

	m, err := newMigrator()
	if err != nil {
		l.Error("Failed to prepare migrations", logger.SetError(err))
		return 1
	}
	defer m.Close()

	switch args[0] {
	case "up":
		err = m.Up()
	case "down":
		steps := 1
		if len(args) > 1 {
			if steps, err = strconv.Atoi(args[1]); err != nil || steps < 1 {
				fmt.Fprint(os.Stderr, "down expects a positive number of steps\n")
				return 2
			}
		}
		err = m.Steps(-steps)
	case "force":
		if len(args) < 2 {
			fmt.Fprint(os.Stderr, "force expects a version number\n")
			return 2
		}
		v, convErr := strconv.Atoi(args[1])
		if convErr != nil {
			fmt.Fprint(os.Stderr, "force expects a version number\n")
			return 2
		}
		err = m.Force(v)
	case "version":
		// handled below
	default:
		fmt.Fprintf(os.Stderr, "unknown migrate action %q\n", args[0])
		return 2
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		l.Error("Migration failed", logger.SetError(err))
		return 1
	}

	version, dirty, verr := m.Version()
	switch {
	case errors.Is(verr, migrate.ErrNilVersion):
		l.Info("Migrations: database is empty (no version)")
	case verr != nil:
		l.Error("Could not read migration version", logger.SetError(verr))
		return 1
	default:
		l.Info("Migrations done", logger.SetInt64("version", int64(version)), logger.SetBool("dirty", dirty))
	}
	return 0
}

func newMigrator() (*migrate.Migrate, error) {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return nil, err
	}
	sqlDB, err := database.OpenForMigrations()
	if err != nil {
		return nil, err
	}
	driver, err := migratemysql.WithInstance(sqlDB, &migratemysql.Config{})
	if err != nil {
		return nil, err
	}
	return migrate.NewWithInstance("iofs", src, "mysql", driver)
}
