package users_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	"github.com/google/uuid"
)

// Включает роль автора для пользователя, чей ID передали через HTTP-слой
func (s *UsersService) BecomeAuthor(ctx context.Context, id uuid.UUID) (domain.User, error) {
	updatedUser, err := s.usersRepository.BecomeAuthor(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user role: %w", err)
	}

	return updatedUser, nil
}
