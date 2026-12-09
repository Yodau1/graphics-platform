package resources_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

func (r *ResourcesRepository) GetResourceRating(
	ctx context.Context,
	userID uuid.UUID,
	resourceID uuid.UUID,
) (*int16, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
		SELECT rating.score
		FROM graphics.resources AS r
		JOIN graphics.users AS u ON u.id = r.author_id AND u.is_active
		LEFT JOIN graphics.resource_ratings AS rating
			ON rating.resource_id = r.id AND rating.user_id = $2
		WHERE r.id = $1 AND r.published_version IS NOT NULL;
	`

	row := r.pool.QueryRow(ctx, query, resourceID, userID)

	var model resourceRatingModel
	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return nil, core_errors.ErrNotFound
		}

		return nil, fmt.Errorf("scan resource rating: %w", err)
	}

	return model.Score, nil
}
