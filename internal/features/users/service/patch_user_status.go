package users_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

func (s *UsersService) PatchUserStatus(
	ctx context.Context,
	adminID uuid.UUID,
	id uuid.UUID,
	isActive bool,
) (domain.User, error) {

	if adminID == id && !isActive {
		return domain.User{}, fmt.Errorf("cannot block your own account: %w", core_errors.ErrForbidden)
	}

	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user from repository: %w", err)
	}

	if user.IsActive == isActive {
		return user, nil
	}

	updatedUser, err := s.usersRepository.UpdateUserStatus(ctx, id, user.Version, isActive)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user status in repository: %w", err)
	}

	return updatedUser, nil
}
