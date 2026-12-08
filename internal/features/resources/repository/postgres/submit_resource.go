package resources_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

// Отправка черновика карточки на модерацию
func (r *ResourcesRepository) SubmitResource(ctx context.Context, resource domain.Resource) (domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		UPDATE graphics.resources AS r
		SET status = 'pending',
    		updated_at = CURRENT_TIMESTAMP
		WHERE r.id = $1
  		AND r.author_id = $2
  		AND r.version = $3
  		AND r.status = 'draft'
		-- У этой редакции ещё не должно быть решения модератора
		AND NOT EXISTS (
			SELECT 1
			FROM graphics.moderation_reviews AS mr
			WHERE mr.resource_id = r.id
				AND mr.reviewed_version = r.version
		)
  		AND EXISTS (
		    SELECT 1
		    FROM graphics.resource_files AS f
		    WHERE f.resource_id = r.id
		      AND f.retired_at IS NULL
		    GROUP BY f.resource_id
		    HAVING bool_or(f.kind = 'original')
		       AND bool_or(f.kind = 'image')
		       AND (
		           NOT bool_or(f.kind = 'original' AND f.format = 'glb')
		           OR bool_or(f.kind = 'preview_3d' AND f.format = 'glb')
		       )
		)
	RETURNING id, version, author_id, category_id, title, description,
          	status, created_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query, resource.ID, resource.AuthorID, resource.Version)

	var model ResourceModel

	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Resource{}, fmt.Errorf("submission requires a current draft with all required files: %w", core_errors.ErrConflict)
		}
		return domain.Resource{}, fmt.Errorf("scan submitted resource: %w", err)
	}

	return modelToDomain(model), nil
}
