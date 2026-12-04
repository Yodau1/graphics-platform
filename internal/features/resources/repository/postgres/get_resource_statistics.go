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

// GetResourceStatistics возвращает статистику карточки указанного автора
func (r *ResourcesRepository) GetResourceStatistics(
	ctx context.Context,
	resourceID uuid.UUID,
	authorID uuid.UUID,
) (domain.ResourceStatistics, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT
			(SELECT COUNT(*)
			 FROM graphics.resource_views AS v
			 WHERE v.resource_id = r.id),
			(SELECT COUNT(*)
			 FROM graphics.downloads AS d
			 JOIN graphics.resource_files AS f ON f.id = d.file_id
			 WHERE f.resource_id = r.id),
			(SELECT COUNT(*)
			 FROM graphics.favorites AS fav
			 WHERE fav.resource_id = r.id),
			rating.average_score,
			rating.rating_count
		FROM graphics.resources AS r
		CROSS JOIN LATERAL (
			SELECT AVG(rr.score)::double precision AS average_score,
			       COUNT(*) AS rating_count
			FROM graphics.resource_ratings AS rr
			WHERE rr.resource_id = r.id
		) AS rating
		WHERE r.id = $1 AND r.author_id = $2;
	`

	row := r.pool.QueryRow(ctx, query, resourceID, authorID)

	var statistics domain.ResourceStatistics
	if err := row.Scan(
		&statistics.Views,
		&statistics.Downloads,
		&statistics.Favorites,
		&statistics.RatingAverage,
		&statistics.RatingCount,
	); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.ResourceStatistics{}, fmt.Errorf("resource not found: %w", core_errors.ErrNotFound)
		}

		return domain.ResourceStatistics{}, fmt.Errorf("scan resource statistics: %w", err)
	}

	return statistics, nil
}
