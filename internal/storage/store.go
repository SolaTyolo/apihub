package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/SolaTyolo/apihub/pkg/dsl"
	"gorm.io/gorm"
)

// --- Connectors ---

func (s *Store) UpsertConnector(ctx context.Context, spec dsl.ConnectorSpec) (*dsl.ConnectorRecord, error) {
	now := time.Now().UTC()
	b, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	row := ConnectorRow{
		ID:        spec.ID,
		SpecJSON:  string(b),
		CreatedAt: now,
		UpdatedAt: now,
	}
	db := s.db.WithContext(ctx)
	var existing ConnectorRow
	findErr := db.Where("id = ?", spec.ID).First(&existing).Error
	if findErr != nil && !errors.Is(findErr, gorm.ErrRecordNotFound) {
		return nil, findErr
	}
	if errors.Is(findErr, gorm.ErrRecordNotFound) {
		if e := db.Create(&row).Error; e != nil {
			return nil, e
		}
	} else {
		existing.SpecJSON = string(b)
		existing.UpdatedAt = now
		if e := db.Save(&existing).Error; e != nil {
			return nil, e
		}
	}
	return s.GetConnector(ctx, spec.ID)
}

func (s *Store) GetConnector(ctx context.Context, id string) (*dsl.ConnectorRecord, error) {
	var row ConnectorRow
	err := s.db.WithContext(ctx).Where("id = ?", id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return rowToConnectorRecord(row)
}

func (s *Store) ListConnectors(ctx context.Context) ([]dsl.ConnectorRecord, error) {
	var rows []ConnectorRow
	if err := s.db.WithContext(ctx).Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]dsl.ConnectorRecord, 0, len(rows))
	for _, row := range rows {
		rec, err := rowToConnectorRecord(row)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, nil
}

func (s *Store) DeleteConnector(ctx context.Context, id string) error {
	res := s.db.WithContext(ctx).Where("id = ?", id).Delete(&ConnectorRow{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Pipelines ---

func (s *Store) CreatePipelineRevision(ctx context.Context, spec dsl.PipelineSpec) (*dsl.PipelineRecord, error) {
	var next int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var max sql.NullInt64
		if err := tx.Raw("SELECT MAX(revision) FROM pipelines WHERE id = ?", spec.ID).Scan(&max).Error; err != nil {
			return err
		}
		next = 1
		if max.Valid && max.Int64 > 0 {
			next = max.Int64 + 1
		}
		b, err := json.Marshal(spec)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		row := PipelineRow{
			ID:        spec.ID,
			Revision:  next,
			SpecJSON:  string(b),
			CreatedAt: now,
		}
		return tx.Create(&row).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetPipeline(ctx, spec.ID, next)
}

func (s *Store) GetPipeline(ctx context.Context, id string, revision int64) (*dsl.PipelineRecord, error) {
	q := s.db.WithContext(ctx).Where("id = ?", id)
	if revision != 0 {
		q = q.Where("revision = ?", revision)
	} else {
		q = q.Order("revision DESC")
	}
	var row PipelineRow
	err := q.First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return rowToPipelineRecord(row)
}

func (s *Store) ListPipelineHeads(ctx context.Context) ([]dsl.PipelineRecord, error) {
	var rows []PipelineRow
	// Subquery works across sqlite / postgres / mysql via GORM Raw.
	err := s.db.WithContext(ctx).Raw(`
SELECT p.id, p.revision, p.spec_json, p.created_at
FROM pipelines p
INNER JOIN (
  SELECT id, MAX(revision) AS rev FROM pipelines GROUP BY id
) m ON p.id = m.id AND p.revision = m.rev
ORDER BY p.id`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]dsl.PipelineRecord, 0, len(rows))
	for _, row := range rows {
		rec, err := rowToPipelineRecord(row)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, nil
}

func (s *Store) ListPipelineRevisions(ctx context.Context, id string) ([]dsl.PipelineRecord, error) {
	var rows []PipelineRow
	if err := s.db.WithContext(ctx).Where("id = ?", id).Order("revision DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]dsl.PipelineRecord, 0, len(rows))
	for _, row := range rows {
		rec, err := rowToPipelineRecord(row)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, nil
}

func rowToConnectorRecord(row ConnectorRow) (*dsl.ConnectorRecord, error) {
	var spec dsl.ConnectorSpec
	if err := json.Unmarshal([]byte(row.SpecJSON), &spec); err != nil {
		return nil, err
	}
	return &dsl.ConnectorRecord{
		ID:        row.ID,
		Spec:      spec,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func rowToPipelineRecord(row PipelineRow) (*dsl.PipelineRecord, error) {
	var spec dsl.PipelineSpec
	if err := json.Unmarshal([]byte(row.SpecJSON), &spec); err != nil {
		return nil, err
	}
	return &dsl.PipelineRecord{
		ID:        row.ID,
		Revision:  row.Revision,
		Spec:      spec,
		CreatedAt: row.CreatedAt,
	}, nil
}
