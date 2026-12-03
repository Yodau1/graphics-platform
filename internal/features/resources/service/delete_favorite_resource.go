package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *ResourcesService) DeleteFavoriteResource(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
) error {
	if err := s.resourcesRepository.DeleteFavoriteResource(ctx, user.ID, resourceID); err != nil {
		return fmt.Errorf("delete favorite resource from repository: %w", err)
	}

	return nil
}
