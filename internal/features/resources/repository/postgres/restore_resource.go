package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

func (r *ResourcesRepository) RestoreResource(ctx context.Context, resource domain.Resource) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
		UPDATE graphics.resources
		SET status = 'draft',
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		  AND author_id = $2
		  AND version = $3
		  AND status = 'archived';
	`

	tag, err := r.pool.Exec(ctx, query, resource.ID, resource.AuthorID, resource.Version)
	if err != nil {
		return fmt.Errorf("restore resource: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("resource changed concurrently: %w", core_errors.ErrConflict)
	}

	return nil
}
