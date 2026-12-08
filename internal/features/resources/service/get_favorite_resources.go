package resources_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (r *ResourcesService) GetFavoriteResources(
	ctx context.Context,
	user domain.User,
) ([]domain.FavoriteResource, error) {
	resources, err := r.resourcesRepository.GetFavoriteResources(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("get favorite resources from repository: %w", err)
	}

	return resources, nil
}
