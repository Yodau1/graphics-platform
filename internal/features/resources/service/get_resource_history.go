package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *ResourcesService) GetResourceHistory(
	ctx context.Context,
	resourceID uuid.UUID,
) ([]domain.ResourceHistory, error) {
	resource, err := s.resourcesRepository.GetResource(ctx, resourceID)
	if err != nil {
		return nil, fmt.Errorf("get resource for history: %w", err)
	}

	history, err := s.resourcesRepository.GetResourceHistory(ctx, resource)
	if err != nil {
		return nil, fmt.Errorf("get resource history from repository: %w", err)
	}

	return history, nil
}
