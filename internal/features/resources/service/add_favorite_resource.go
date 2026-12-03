package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *ResourcesService) AddFavoriteResource(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
) (domain.Resource, error) {
	resource, err := s.resourcesRepository.AddFavoriteResource(ctx, user.ID, resourceID)
	if err != nil {
		return domain.Resource{}, fmt.Errorf("add favorite resource in repository: %w", err)
	}

	return resource, nil
}
