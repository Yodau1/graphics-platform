package tags_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

func (r *TagsRepository) GetTag(ctx context.Context, id uuid.UUID) (domain.Tag, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, name, version
		FROM graphics.tags
		WHERE id = $1;
	`

	row := r.pool.QueryRow(ctx, query, id)

	var model TagModel
	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Tag{}, fmt.Errorf("tag not found: %w", core_errors.ErrNotFound)
		}

		return domain.Tag{}, fmt.Errorf("scan tag: %w", err)
	}

	return modelToDomain(model), nil
}
