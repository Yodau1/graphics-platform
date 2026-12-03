package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (r *ResourcesRepository) DeleteFavoriteResource(
	ctx context.Context,
	userID uuid.UUID,
	resourceID uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		DELETE FROM graphics.favorites
		WHERE user_id = $1 AND resource_id = $2;
	`

	if _, err := r.pool.Exec(ctx, query, userID, resourceID); err != nil {
		return fmt.Errorf("delete favorite resource: %w", err)
	}

	return nil
}
