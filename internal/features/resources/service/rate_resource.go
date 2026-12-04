package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// RateResource ставит или меняет оценку текущего пользователя
func (s *ResourcesService) RateResource(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
	score int16,
) error {
	if score < 1 || score > 5 {
		return fmt.Errorf("score must be between 1 and 5: %w", core_errors.ErrInvalidArgument)
	}

	if err := s.resourcesRepository.SaveResourceRating(ctx, user.ID, resourceID, score); err != nil {
		return fmt.Errorf("save resource rating in repository: %w", err)
	}

	return nil
}
