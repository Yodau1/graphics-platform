package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// Возвращает последнее решение владельцу карточки или администратору
func (s *ResourcesService) GetResourceReview(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
) (domain.ResourceReview, error) {
	resource, err := s.GetResource(ctx, user, resourceID)
	if err != nil {
		return domain.ResourceReview{}, fmt.Errorf("get resource for review: %w", err)
	}

	review, err := s.resourcesRepository.GetResourceReview(ctx, resource.ID)
	if err != nil {
		return domain.ResourceReview{}, fmt.Errorf("get resource review from repository: %w", err)
	}

	return review, nil
}
