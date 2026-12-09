package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// SaveResourceRating сохраняет оценку опубликованной карточки
func (r *ResourcesRepository) SaveResourceRating(
	ctx context.Context,
	userID uuid.UUID,
	resourceID uuid.UUID,
	score int16,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		INSERT INTO graphics.resource_ratings (resource_id, user_id, score)
		SELECT id, $2, $3
		FROM graphics.resources AS r
		WHERE r.id = $1
		  AND r.published_version IS NOT NULL
		  AND EXISTS (
		      SELECT 1
		      FROM graphics.users AS u
		      WHERE u.id = r.author_id AND u.is_active
		  )
		ON CONFLICT (resource_id, user_id)
		-- EXCLUDED.score — значение из новой попытки вставки
		DO UPDATE SET score = EXCLUDED.score;
	`

	tag, err := r.pool.Exec(ctx, query, resourceID, userID, score)
	if err != nil {
		return fmt.Errorf("save resource rating: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("published resource not found: %w", core_errors.ErrNotFound)
	}

	return nil
}
