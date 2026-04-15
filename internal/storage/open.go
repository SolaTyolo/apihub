package storage

import (
	"context"
	"fmt"

	"github.com/SolaTyolo/apihub/internal/config"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Store is the database-backed persistence layer (GORM).
type Store struct {
	db *gorm.DB
}

// Open connects using the configured driver and runs AutoMigrate.
func Open(ctx context.Context, dbCfg config.Database) (*Store, error) {
	if err := dbCfg.Validate(); err != nil {
		return nil, err
	}
	var dialector gorm.Dialector
	switch dbCfg.Driver {
	case "sqlite":
		dialector = sqlite.Open(dbCfg.DSN)
	case "postgres":
		dialector = postgres.Open(dbCfg.DSN)
	case "mysql":
		dialector = mysql.Open(dbCfg.DSN)
	default:
		return nil, fmt.Errorf("storage: unknown driver %q", dbCfg.Driver)
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if err := db.AutoMigrate(&ConnectorRow{}, &PipelineRow{}); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close releases the underlying pool.
func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// DB exposes the handle for tests (optional).
func (s *Store) DB() *gorm.DB {
	return s.db
}
