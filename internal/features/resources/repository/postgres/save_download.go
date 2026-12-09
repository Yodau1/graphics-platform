package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// SaveDownload записывает выдачу в историю после того, как сервис успешно открыл файл
func (r *ResourcesRepository) SaveDownload(
	ctx context.Context,
	userID uuid.UUID,
	file domain.ResourceFile,
	publishedOnly bool,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO graphics.downloads (id, user_id, file_id, original_name)
	SELECT $1, $2, f.id, f.original_name
	FROM graphics.resource_files AS f
	JOIN graphics.resources AS r ON r.id = f.resource_id
	JOIN graphics.users AS author ON author.id = r.author_id
	JOIN graphics.users AS requester ON requester.id = $2 AND requester.is_active
	WHERE f.id = $3
	  AND f.resource_id = $4
	  AND f.storage_key = $5
	  AND f.kind = 'original'
	  AND f.retired_at IS NULL
	  AND (
	      ($6 AND r.status = 'published' AND author.is_active)
	      OR
	      (NOT $6 AND (r.author_id = requester.id OR requester.role = 'admin'))
	  );
	`

	tag, err := r.pool.Exec(
		ctx,
		query,
		uuid.New(),
		userID,
		file.ID,
		file.ResourceID,
		file.StorageKey,
		publishedOnly,
	)
	if err != nil {
		return fmt.Errorf("save download: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("original is no longer available: %w", core_errors.ErrNotFound)
	}

	return nil
}
