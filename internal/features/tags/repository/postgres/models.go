package tags_postgres_repository

import (
	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

type TagModel struct {
	ID      uuid.UUID
	Name    string
	Version int64
}

func (m *TagModel) Scan(row core_postgres_pool.Row) error {
	// Порядок полей совпадает с SELECT id, name.
	return row.Scan(&m.ID, &m.Name, &m.Version)
}

func modelToDomain(model TagModel) domain.Tag {
	return domain.NewTag(model.ID, model.Name, model.Version)
}
