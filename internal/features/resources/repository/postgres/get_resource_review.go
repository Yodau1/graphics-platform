package resources_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

// Читает последнее решение по карточке
func (r *ResourcesRepository) GetResourceReview(
	ctx context.Context,
	resourceID uuid.UUID,
) (domain.ResourceReview, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT reviewed_version, decision, comment, created_at
		FROM graphics.moderation_reviews
		WHERE resource_id = $1
		ORDER BY reviewed_version DESC
		LIMIT 1;
	`

	row := r.pool.QueryRow(ctx, query, resourceID)

	var review domain.ResourceReview
	// Scan заполняет поля в том же порядке, что и колонки в SELECT.
	if err := row.Scan(
		&review.ReviewedVersion,
		&review.Decision,
		&review.Comment,
		&review.CreatedAt,
	); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.ResourceReview{}, fmt.Errorf(
				"resource review not found: %w",
				core_errors.ErrNotFound,
			)
		}

		return domain.ResourceReview{}, fmt.Errorf("scan resource review: %w", err)
	}

	return review, nil
}
