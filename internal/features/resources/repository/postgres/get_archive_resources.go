package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// GetArchivedResources читает архив. nil в authorID отключает фильтр по владельцу.
func (r *ResourcesRepository) GetArchivedResources(
	ctx context.Context,
	authorID *uuid.UUID,
) ([]domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, version, author_id, category_id, title, description,
		       status, created_at, updated_at
		FROM graphics.resources
		WHERE status = 'archived'
		  AND ($1::uuid IS NULL OR author_id = $1)
		ORDER BY updated_at DESC NULLS LAST, id DESC;
	`

	// Query передаёт authorID как параметр $1. Для nil PostgreSQL получает NULL.
	rows, err := r.pool.Query(ctx, query, authorID)
	if err != nil {
		return nil, fmt.Errorf("query archived resources: %w", err)
	}
	defer rows.Close()

	resources := make([]domain.Resource, 0)
	for rows.Next() {
		var model ResourceModel
		if err := model.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan archived resource: %w", err)
		}
		resources = append(resources, modelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate archived resources: %w", err)
	}

	return resources, nil
}
