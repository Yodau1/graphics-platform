package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// GetResourceStatistics возвращает счётчики карточки в кабинете автора
func (s *ResourcesService) GetResourceStatistics(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
) (domain.ResourceStatistics, error) {
	if user.Role != domain.UserRoleAuthor {
		return domain.ResourceStatistics{}, fmt.Errorf("author role required: %w", core_errors.ErrForbidden)
	}

	statistics, err := s.resourcesRepository.GetResourceStatistics(ctx, resourceID, user.ID)
	if err != nil {
		return domain.ResourceStatistics{}, fmt.Errorf("get resource statistics from repository: %w", err)
	}

	return statistics, nil
}
