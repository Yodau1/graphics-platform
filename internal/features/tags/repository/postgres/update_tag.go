package tags_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

func (r *TagsRepository) UpdateTag(ctx context.Context, tag domain.Tag) (domain.Tag, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		UPDATE graphics.tags
		SET name = $1,
		    version = version + 1
		WHERE id = $2 AND version = $3
		RETURNING id, name, version;
	`

	row := r.pool.QueryRow(ctx, query, tag.Name, tag.ID, tag.Version)

	var model TagModel
	if err := model.Scan(row); err != nil {
		switch {
		case errors.Is(err, core_postgres_pool.ErrNoRows):
			return domain.Tag{}, fmt.Errorf("tag changed concurrently: %w", core_errors.ErrConflict)
		case errors.Is(err, core_postgres_pool.ErrViolatesUnique):
			return domain.Tag{}, fmt.Errorf("tag name already exists: %w", core_errors.ErrConflict)
		default:
			return domain.Tag{}, fmt.Errorf("scan updated tag: %w", err)
		}
	}

	return modelToDomain(model), nil
}
