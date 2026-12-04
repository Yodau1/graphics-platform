package tags_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

func (r *TagsRepository) DeleteTag(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `DELETE FROM graphics.tags WHERE id = $1;`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrViolatesForeignKey) {
			return fmt.Errorf("tag is used by resources: %w", core_errors.ErrConflict)
		}

		return fmt.Errorf("delete tag query: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("tag with id='%s': %w", id, core_errors.ErrNotFound)
	}

	return nil
}
