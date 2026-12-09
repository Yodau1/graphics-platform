package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

// GetUserPasswordHash читает хеш пароля и версию активного пользователя
func (r *UsersRepository) GetUserPasswordHash(
	ctx context.Context,
	id uuid.UUID,
) (string, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
		SELECT password_hash, version
		FROM graphics.users
		WHERE id = $1 AND is_active;
	`

	var model userPasswordModel
	if err := model.Scan(r.pool.QueryRow(ctx, query, id)); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return "", 0, core_errors.ErrUnauthorized
		}

		return "", 0, fmt.Errorf("scan user password: %w", err)
	}

	return model.Hash, model.Version, nil
}

// UpdateUserPassword сохраняет новый хеш, если версия записи ещё актуальна
func (r *UsersRepository) UpdateUserPassword(
	ctx context.Context,
	id uuid.UUID,
	version int64,
	passwordHash string,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
		UPDATE graphics.users
		SET password_hash = $1,
		    version = version + 1
		WHERE id = $2 AND version = $3 AND is_active;
	`

	tag, err := r.pool.Exec(ctx, query, passwordHash, id, version)
	if err != nil {
		return fmt.Errorf("update user password: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user changed concurrently: %w", core_errors.ErrConflict)
	}

	return nil
}
