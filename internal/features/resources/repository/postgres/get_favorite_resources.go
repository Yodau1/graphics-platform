package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	"github.com/google/uuid"
)

func (r *ResourcesRepository) GetFavoriteResources(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.FavoriteResource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT r.id,
		       COALESCE(p.title, ''),
		       (p.resource_id IS NOT NULL AND u.is_active) AS available
		FROM graphics.favorites AS f
		JOIN graphics.resources AS r ON r.id = f.resource_id
		JOIN graphics.users AS u ON u.id = r.author_id
		LEFT JOIN graphics.resource_publications AS p
		  ON p.resource_id = r.id AND p.version = r.published_version
		WHERE f.user_id = $1
		ORDER BY f.created_at DESC, r.id DESC;
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query favorite resources: %w", err)
	}
	defer rows.Close()

	resources := make([]domain.FavoriteResource, 0)
	for rows.Next() {
		var model favoriteResourceModel
		if err := model.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan favorite resources: %w", err)
		}

		resources = append(resources, favoriteResourceModelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate favorite resources: %w", err)
	}

	return resources, nil
}
