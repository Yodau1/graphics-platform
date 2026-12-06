package resources_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *ResourcesService) GetPlatformStatistics(
	ctx context.Context,
) (domain.PlatformStatistics, error) {
	statistics, err := s.resourcesRepository.GetPlatformStatistics(ctx)
	if err != nil {
		return domain.PlatformStatistics{}, fmt.Errorf("get platform statistics from repository: %w", err)
	}

	return statistics, nil
}
