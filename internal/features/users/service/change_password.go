package users_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

func (s *UsersService) ChangePassword(
	ctx context.Context,
	userID uuid.UUID,
	currentPassword string,
	newPassword string,
) error {
	currentHash, version, err := s.usersRepository.GetUserPasswordHash(ctx, userID)
	if err != nil {
		return fmt.Errorf("get current password from repository: %w", err)
	}

	// CompareHashAndPassword проверяет введённый пароль по сохранённому хешу
	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(currentPassword)); err != nil {
		// errors.Is отличает неверный пароль от ошибки чтения самого хеша
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return fmt.Errorf("current password is incorrect: %w", core_errors.ErrInvalidArgument)
		}

		return fmt.Errorf("compare current password hash: %w", err)
	}

	// Используем те же ограничения и хеширование, что и при регистрации
	newHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	if err := s.usersRepository.UpdateUserPassword(ctx, userID, version, newHash); err != nil {
		return fmt.Errorf("save new password in repository: %w", err)
	}

	return nil
}
