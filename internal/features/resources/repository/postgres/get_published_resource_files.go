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
) ([]domain.ResourceFile, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT f.id, f.resource_id, f.kind, f.original_name,
		       f.format, f.size_bytes, f.created_at
		FROM graphics.resource_files AS f
		JOIN graphics.resources AS r ON r.id = f.resource_id
		WHERE r.id = $1
		  AND r.status = 'published'
		  AND f.retired_at IS NULL
		ORDER BY f.created_at ASC, f.id ASC;
	`

	rows, err := r.pool.Query(ctx, query, resourceID)
	if err != nil {
		return nil, fmt.Errorf("query published resource files: %w", err)
	}
	defer rows.Close()

	files := make([]domain.ResourceFile, 0)

	for rows.Next() {
		var (
			file domain.ResourceFile
			kind string
		)

		if err := rows.Scan(
			&file.ID,
			&file.ResourceID,
			&kind,
			&file.OriginalName,
			&file.Format,
			&file.SizeBytes,
			&file.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan published resource file: %w", err)
		}

		file.Kind = domain.ResourceFileKind(kind)
		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate published resource files: %w", err)
	}

	return files, nil
}
