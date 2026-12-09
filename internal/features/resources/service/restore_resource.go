package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

func (s *ResourcesService) RestoreResource(ctx context.Context, user domain.User, id uuid.UUID) error {
	if user.Role != domain.UserRoleAuthor {
		return fmt.Errorf("author role required: %w", core_errors.ErrForbidden)
	}

	resource, err := s.resourcesRepository.GetResource(ctx, id)
	if err != nil {
		return fmt.Errorf("get resource for restore: %w", err)
	}

	if resource.AuthorID != user.ID {
		return core_errors.ErrNotFound
	}

	if resource.Status != domain.ResourceStatusArchived {
		return fmt.Errorf("only archived resources can be restored: %w", core_errors.ErrConflict)
	}

	if err := s.resourcesRepository.RestoreResource(ctx, resource); err != nil {
		return fmt.Errorf("restore resource in repository: %w", err)
	}

	return nil
}
