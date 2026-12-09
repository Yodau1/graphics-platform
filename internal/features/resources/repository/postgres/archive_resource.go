package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// ArchiveResource меняет статус при совпадении версии и исходного статуса
func (r *ResourcesRepository) ArchiveResource(ctx context.Context, resource domain.Resource) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		UPDATE graphics.resources
		SET status = 'archived',
			published_version = NULL,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND version = $2 AND status = $3;
	`

	tag, err := r.pool.Exec(ctx, query, resource.ID, resource.Version, string(resource.Status))
	if err != nil {
		return fmt.Errorf("archive resource: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("resource changed concurrently: %w", core_errors.ErrConflict)
	}

	return nil
}
