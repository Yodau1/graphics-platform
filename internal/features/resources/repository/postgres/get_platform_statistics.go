package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (r *ResourcesRepository) GetPlatformStatistics(
	ctx context.Context,
) (domain.PlatformStatistics, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE r.published_version IS NOT NULL),
			(SELECT COUNT(*) FROM graphics.resource_views),
			(SELECT COUNT(*) FROM graphics.downloads),
			(SELECT COUNT(*) FROM graphics.favorites)
		FROM graphics.resources AS r;
	`

	row := r.pool.QueryRow(ctx, query)

	var model platformStatisticsModel
	if err := model.Scan(row); err != nil {
		return domain.PlatformStatistics{}, fmt.Errorf("scan platform statistics: %w", err)
	}

	return platformStatisticsModelToDomain(model), nil
}
