package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// GetPublishedResourceFiles возвращает метаданные действующих файлов
func (r *ResourcesRepository) GetPublishedResourceFiles(
	ctx context.Context,
	resourceID uuid.UUID,
	version int64,
) ([]domain.ResourceFile, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT f.file_id, f.resource_id, f.kind, f.original_name,
		       f.format, f.size_bytes, f.created_at
		FROM graphics.resource_publication_files AS f
		WHERE f.resource_id = $1 AND f.version = $2
		ORDER BY f.created_at ASC, f.file_id ASC;
	`

	rows, err := r.pool.Query(ctx, query, resourceID, version)
	if err != nil {
		return nil, fmt.Errorf("query published resource files: %w", err)
	}
	defer rows.Close()

	files := make([]domain.ResourceFile, 0)

	for rows.Next() {
		var model resourceFileModel

		if err := model.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan published resource file: %w", err)
		}

		files = append(files, resourceFileModelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate published resource files: %w", err)
	}

	return files, nil
}
