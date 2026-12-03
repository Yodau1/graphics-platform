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
) ([]domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT r.id, r.version, r.author_id, r.category_id, r.title,
		       r.description, r.status, r.created_at, r.updated_at
		FROM graphics.favorites AS f
		JOIN graphics.resources AS r ON r.id = f.resource_id
		WHERE f.user_id = $1 AND r.status = 'published'
		ORDER BY f.created_at DESC, r.id DESC;
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query favorite resources: %w", err)
	}
	defer rows.Close()

	resources := make([]domain.Resource, 0)
	for rows.Next() {
		var resource ResourceModel

		if err := resource.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan favorite resources: %w", err)
		}
		resources = append(resources, modelToDomain(resource))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate favorite resources: %w", err)
	}

	return resources, nil
}
