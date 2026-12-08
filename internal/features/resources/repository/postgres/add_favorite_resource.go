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

// AddFavoriteResource добавляет опубликованную карточку и возвращает её данные.
func (r *ResourcesRepository) AddFavoriteResource(
	ctx context.Context,
	userID uuid.UUID,
	resourceID uuid.UUID,
) (domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		WITH published_resource AS (
			SELECT id, version, author_id, category_id, title,
			       description, status, created_at, updated_at
			FROM graphics.resources AS r
			WHERE r.id = $2
			  AND r.status = 'published'
			  AND EXISTS (
			      SELECT 1
			      FROM graphics.users AS u
			      WHERE u.id = r.author_id AND u.is_active
			  )
		),
		added_favorite AS (
			INSERT INTO graphics.favorites (user_id, resource_id)
			SELECT $1, id
			FROM published_resource
			ON CONFLICT (user_id, resource_id) DO NOTHING
		)
		SELECT id, version, author_id, category_id, title,
		       description, status, created_at, updated_at
		FROM published_resource;
	`

	row := r.pool.QueryRow(ctx, query, userID, resourceID)

	var model ResourceModel
	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Resource{}, fmt.Errorf("published resource not found: %w", core_errors.ErrNotFound)
		}

		return domain.Resource{}, fmt.Errorf("add favorite resource: %w", err)
	}

	return modelToDomain(model), nil
}
