package tags_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

func (r *TagsRepository) SaveTag(ctx context.Context, tag domain.Tag) (domain.Tag, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		INSERT INTO graphics.tags (id, name)
		VALUES ($1, $2)
		RETURNING id, name, version;
	`

	row := r.pool.QueryRow(ctx, query, tag.ID, tag.Name)

	var model TagModel
	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrViolatesUnique) {
			return domain.Tag{}, fmt.Errorf("tag name already exists: %w", core_errors.ErrConflict)
		}

		return domain.Tag{}, fmt.Errorf("scan saved tag: %w", err)
	}

	return modelToDomain(model), nil
}
