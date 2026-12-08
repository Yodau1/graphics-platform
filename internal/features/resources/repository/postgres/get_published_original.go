package resources_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

// GetPublishedOriginal читает из PostgreSQL метаданные и ключ хранения оригинала карточки
func (r *ResourcesRepository) GetPublishedOriginal(
	ctx context.Context,
	resourceID uuid.UUID,
	fileID uuid.UUID,
) (domain.ResourceFile, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT f.id, f.resource_id, f.kind, f.original_name,
		       f.format, f.size_bytes, f.created_at, f.storage_key
		FROM graphics.resource_files AS f
		JOIN graphics.resources AS r ON r.id = f.resource_id
		JOIN graphics.users AS u ON u.id = r.author_id AND u.is_active
		WHERE f.resource_id = $1
		  AND f.id = $2
		  AND r.status = 'published'
		  AND f.retired_at IS NULL
		  AND f.kind = 'original';
	`

	row := r.pool.QueryRow(ctx, query, resourceID, fileID)

	var model resourceFileModel

	if err := model.ScanStored(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.ResourceFile{}, fmt.Errorf("published original not found: %w", core_errors.ErrNotFound)
		}

		return domain.ResourceFile{}, fmt.Errorf("scan published original: %w", err)
	}

	return resourceFileModelToDomain(model), nil
}
