package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *ResourcesService) GetResourceRating(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
) (*int16, error) {
	score, err := s.resourcesRepository.GetResourceRating(ctx, user.ID, resourceID)
	if err != nil {
		return nil, fmt.Errorf("get resource rating from repository: %w", err)
	}

	return score, nil
}
