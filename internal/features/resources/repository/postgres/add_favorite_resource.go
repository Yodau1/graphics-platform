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
		    SELECT r.id, p.version, r.author_id, p.category_id, p.title,
		           p.description, 'published'::text AS status,
		           r.created_at, p.published_at AS updated_at
		    FROM graphics.resources AS r
		    JOIN graphics.resource_publications AS p
		      ON p.resource_id = r.id AND p.version = r.published_version
		    JOIN graphics.users AS u ON u.id = r.author_id AND u.is_active
		    WHERE r.id = $2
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
