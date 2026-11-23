// Package database opens the MySQL session (upper/db) used by the repositories.
// All connections use UTC so DATETIME columns and CURRENT_TIMESTAMP are always UTC.
package database

import (
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/OshanDAS/collina-api/pkg/config"
	gomysql "github.com/go-sql-driver/mysql"
	"github.com/upper/db/v4"
	"github.com/upper/db/v4/adapter/mysql"
)

// DBConfiguration is loaded from config/database.yaml. The password comes from env only.
type DBConfiguration struct {
	Host               string        `yaml:"host" env:"COLLINA_DB_HOST"`
	Port               int           `yaml:"port" env:"COLLINA_DB_PORT"`
	Database           string        `yaml:"database" env:"COLLINA_DB_NAME"`
	User               string        `yaml:"user" env:"COLLINA_DB_USER"`
	Password           string        `yaml:"-" env:"COLLINA_DB_PASSWORD"`
	MaxIdleConnections int           `yaml:"max_idle_connections" env:"COLLINA_DB_MAX_IDLE"`
	MaxOpenConnections int           `yaml:"max_open_connections" env:"COLLINA_DB_MAX_OPEN"`
	ConnMaxLifetime    time.Duration `yaml:"conn_max_lifetime" env:"COLLINA_DB_CONN_MAX_LIFETIME"`
}

// ConnectionSet holds the open sessions. Only Write exists today; a read replica can be added later.
type ConnectionSet struct {
	Write db.Session
}

var (
	DBConf      DBConfiguration
	Connections ConnectionSet
)

func loadConfig() {
	config.DefaultConfigurator.Load("database", &DBConf, func(c interface{}) {
		conf := c.(*DBConfiguration)
		if conf.Host == "" || conf.Database == "" || conf.User == "" {
			panic("config: database host, database and user are required")
		}
	})
}

func options() map[string]string {
	return map[string]string{
		"charset":   "utf8mb4",
		"collation": "utf8mb4_0900_ai_ci",
		"parseTime": "true",
		"loc":       "UTC",
		"time_zone": "'+00:00'",
	}
}

func address() string {
	return net.JoinHostPort(DBConf.Host, strconv.Itoa(DBConf.Port))
}

// Init opens the write session and checks it with a ping.
func Init() error {
	loadConfig()

	sess, err := mysql.Open(mysql.ConnectionURL{
		User:     DBConf.User,
		Password: DBConf.Password,
		Host:     address(),
		Database: DBConf.Database,
		Options:  options(),
	})
	if err != nil {
		return fmt.Errorf("open mysql %s/%s: %w", address(), DBConf.Database, err)
	}
	sess.SetMaxIdleConns(DBConf.MaxIdleConnections)
	sess.SetMaxOpenConns(DBConf.MaxOpenConnections)
	sess.SetConnMaxLifetime(DBConf.ConnMaxLifetime)
	// upper/db logs every query at debug level by default; keep it quiet unless asked.
	db.LC().SetLevel(db.LogLevelError)

	if err := sess.Ping(); err != nil {
		sess.Close()
		return fmt.Errorf("ping mysql %s/%s: %w", address(), DBConf.Database, err)
	}
	Connections.Write = sess
	return nil
}

// OpenForMigrations opens a plain *sql.DB with multi-statement support for golang-migrate.
func OpenForMigrations() (*sql.DB, error) {
	loadConfig()
	cfg := gomysql.NewConfig()
	cfg.User = DBConf.User
	cfg.Passwd = DBConf.Password
	cfg.Net = "tcp"
	cfg.Addr = address()
	cfg.DBName = DBConf.Database
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = true
	cfg.Params = map[string]string{"charset": "utf8mb4", "time_zone": "'+00:00'"}

	sqlDB, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping mysql %s/%s: %w", address(), DBConf.Database, err)
	}
	return sqlDB, nil
}

// Close closes a session; safe to call with nil.
func Close(sess db.Session) {
	if sess != nil {
		_ = sess.Close()
	}
}

// Ping checks the write session (used by the health check).
func Ping() error {
	if Connections.Write == nil {
		return fmt.Errorf("database not initialised")
	}
	return Connections.Write.Ping()
}
