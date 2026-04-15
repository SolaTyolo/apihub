package config

import (
	"fmt"
	"os"
	"strings"
)

// Database holds driver name and DSN for GORM.
type Database struct {
	Driver string // sqlite | postgres | mysql
	DSN    string
}

// BuildDatabase resolves HUB_DB_DRIVER and DSN from environment.
// Precedence: HUB_DB_DSN when set (except sqlite may use path-only DSN via HUB_SQLITE_PATH).
func BuildDatabase() (Database, error) {
	driver := strings.ToLower(strings.TrimSpace(getenv("HUB_DB_DRIVER", "sqlite")))
	switch driver {
	case "sqlite":
		dsn := strings.TrimSpace(os.Getenv("HUB_DB_DSN"))
		if dsn == "" {
			dsn = getenv("HUB_SQLITE_PATH", "./hub.db")
		}
		// Foreign keys for SQLite file DSNs
		if !strings.Contains(dsn, "_foreign_keys") {
			if strings.Contains(dsn, "?") {
				dsn = dsn + "&_foreign_keys=on&_busy_timeout=5000"
			} else {
				dsn = dsn + "?_foreign_keys=on&_busy_timeout=5000"
			}
		}
		return Database{Driver: "sqlite", DSN: dsn}, nil

	case "postgres", "postgresql":
		driver = "postgres"
		dsn := strings.TrimSpace(os.Getenv("HUB_DB_DSN"))
		if dsn == "" {
			dsn = fmt.Sprintf(
				"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
				getenv("HUB_POSTGRES_HOST", "127.0.0.1"),
				getenv("HUB_POSTGRES_PORT", "5432"),
				getenv("HUB_POSTGRES_USER", "hub"),
				getenv("HUB_POSTGRES_PASSWORD", "hub"),
				getenv("HUB_POSTGRES_DB", "hub"),
				getenv("HUB_POSTGRES_SSLMODE", "disable"),
			)
		}
		return Database{Driver: driver, DSN: dsn}, nil

	case "mysql":
		dsn := strings.TrimSpace(os.Getenv("HUB_DB_DSN"))
		if dsn == "" {
			dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=UTC",
				getenv("HUB_MYSQL_USER", "hub"),
				getenv("HUB_MYSQL_PASSWORD", "hub"),
				getenv("HUB_MYSQL_HOST", "127.0.0.1"),
				getenv("HUB_MYSQL_PORT", "3306"),
				getenv("HUB_MYSQL_DB", "hub"),
			)
		}
		return Database{Driver: "mysql", DSN: dsn}, nil

	default:
		return Database{}, fmt.Errorf("unsupported HUB_DB_DRIVER %q (use sqlite, postgres, mysql)", driver)
	}
}

func (d Database) Validate() error {
	if strings.TrimSpace(d.Driver) == "" {
		return fmt.Errorf("database driver is empty")
	}
	if strings.TrimSpace(d.DSN) == "" {
		return fmt.Errorf("database DSN is empty")
	}
	return nil
}
