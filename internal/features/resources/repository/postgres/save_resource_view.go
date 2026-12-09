package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// SaveResourceView записывает открытие опубликованной карточки
func (r *ResourcesRepository) SaveResourceView(
	ctx context.Context,
	resourceID uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		INSERT INTO graphics.resource_views (id, resource_id)
		SELECT $1, id
		FROM graphics.resources AS r
		WHERE r.id = $2
		  AND r.published_version IS NOT NULL
		  AND EXISTS (
		      SELECT 1
		      FROM graphics.users AS u
		      WHERE u.id = r.author_id AND u.is_active
		  );
	`

	tag, err := r.pool.Exec(ctx, query, uuid.New(), resourceID)
	if err != nil {
		return fmt.Errorf("save resource view: %w", err)
	}

	// Ноль строк означает, что к моменту записи карточка уже недоступна
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("published resource not found: %w", core_errors.ErrNotFound)
	}

	return nil
}
