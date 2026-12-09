package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// GetDownloadHistory возвращает выдачи файлов конкретному пользователю
func (r *ResourcesRepository) GetDownloadHistory(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.DownloadHistoryEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT d.id, r.id, COALESCE(p.title, ''), d.original_name, d.issued_at,
		       (p.resource_id IS NOT NULL AND u.is_active) AS available
		FROM graphics.downloads AS d
		JOIN graphics.resource_files AS f ON f.id = d.file_id
		JOIN graphics.resources AS r ON r.id = f.resource_id
		JOIN graphics.users AS u ON u.id = r.author_id
		LEFT JOIN graphics.resource_publications AS p
		  ON p.resource_id = r.id AND p.version = r.published_version
		WHERE d.user_id = $1
		ORDER BY d.issued_at DESC, d.id DESC;
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("query download history: %w", err)
	}
	defer rows.Close()

	history := make([]domain.DownloadHistoryEntry, 0)
	for rows.Next() {
		var model downloadHistoryModel
		if err := model.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan download history entry: %w", err)
		}

		history = append(history, downloadHistoryModelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate download history: %w", err)
	}

	return history, nil
}
