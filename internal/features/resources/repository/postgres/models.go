package resources_postgres_repository

import (
	"time"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

type ResourceModel struct {
	ID          uuid.UUID
	Version     int64
	AuthorID    uuid.UUID
	CategoryID  uuid.UUID
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

func (m *ResourceModel) Scan(row core_postgres_pool.Row, dest ...any) error {
	destinations := []any{
		&m.ID,
		&m.Version,
		&m.AuthorID,
		&m.CategoryID,
		&m.Title,
		&m.Description,
		&m.Status,
		&m.CreatedAt,
		&m.UpdatedAt,
	}

	return row.Scan(append(destinations, dest...)...)
}

func modelToDomain(model ResourceModel) domain.Resource {
	return domain.NewResource(
		model.ID,
		model.Version,
		model.AuthorID,
		model.CategoryID,
		model.Title,
		model.Description,
		domain.ResourceStatus(model.Status),
		model.CreatedAt,
		model.UpdatedAt,
	)
}

type resourceHistoryModel struct {
	ID              uuid.UUID
	Action          string
	ActorID         uuid.UUID
	ActorName       string
	ReviewedVersion *int64
	Comment         string
	CreatedAt       time.Time
}

func (m *resourceHistoryModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.ID,
		&m.Action,
		&m.ActorID,
		&m.ActorName,
		&m.ReviewedVersion,
		&m.Comment,
		&m.CreatedAt,
	)
}

func resourceHistoryModelToDomain(model resourceHistoryModel) domain.ResourceHistory {
	return domain.NewResourceHistory(
		model.ID,
		model.Action,
		model.ActorID,
		model.ActorName,
		model.ReviewedVersion,
		model.Comment,
		model.CreatedAt,
	)
}

type catalogResourceModel struct {
	ResourceModel
	CoverFileID *uuid.UUID
}

func (m *catalogResourceModel) Scan(row core_postgres_pool.Row) error {
	return m.ResourceModel.Scan(row, &m.CoverFileID)
}

func catalogResourceModelToDomain(model catalogResourceModel) domain.CatalogResource {
	return domain.NewCatalogResource(modelToDomain(model.ResourceModel), model.CoverFileID)
}
