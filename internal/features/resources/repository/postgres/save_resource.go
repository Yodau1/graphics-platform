package resources_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

// SaveResource сохраняет черновик и его связи с тегами
func (r *ResourcesRepository) SaveResource(
	ctx context.Context,
	resource domain.Resource,
	tagIDs []uuid.UUID,
) (domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		WITH saved_resource AS (
			INSERT INTO graphics.resources (
				id, version, author_id, category_id, title, description,
				status, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id, version, author_id, category_id, title, description,
			          status, created_at, updated_at
		),
		saved_tags AS (
			INSERT INTO graphics.resource_tags (resource_id, tag_id)
			SELECT DISTINCT r.id, t.tag_id
			FROM saved_resource AS r
			--unnest превращает массив UUID в строки для INSERT
			CROSS JOIN unnest($10::uuid[]) AS t(tag_id)
		)
		SELECT id, version, author_id, category_id, title, description,
		       status, created_at, updated_at
		FROM saved_resource;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		resource.ID,
		resource.Version,
		resource.AuthorID,
		resource.CategoryID,
		resource.Title,
		resource.Description,
		string(resource.Status),
		resource.CreatedAt,
		resource.UpdatedAt,
		tagIDs,
	)

	var model ResourceModel
	if err := model.Scan(row); err != nil {
		// Внешний ключ проверяет, что автор, категория и все теги существуют
		if errors.Is(err, core_postgres_pool.ErrViolatesForeignKey) {
			return domain.Resource{}, fmt.Errorf(
				"resource author, category or tag does not exist: %w",
				core_errors.ErrConflict,
			)
		}

		return domain.Resource{}, fmt.Errorf("scan saved resource: %w", err)
	}

	return modelToDomain(model), nil
}
