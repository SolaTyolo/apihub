package storage

import "time"

// ConnectorRow maps the connectors table (GORM model).
type ConnectorRow struct {
	ID        string    `gorm:"column:id;primaryKey;size:255"`
	SpecJSON  string    `gorm:"column:spec_json;type:text;not null"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (ConnectorRow) TableName() string { return "connectors" }

// PipelineRow maps the pipelines table (composite primary key id + revision).
type PipelineRow struct {
	ID        string    `gorm:"column:id;primaryKey;size:255"`
	Revision  int64     `gorm:"column:revision;primaryKey"`
	SpecJSON  string    `gorm:"column:spec_json;type:text;not null"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (PipelineRow) TableName() string { return "pipelines" }
