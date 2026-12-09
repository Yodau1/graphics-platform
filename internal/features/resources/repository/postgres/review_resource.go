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

// Сохраняет решение модератора и возвращает обновлённую карточку.
func (r *ResourcesRepository) ReviewResource(
	ctx context.Context,
	resourceID uuid.UUID,
	moderatorID uuid.UUID,
	version int64,
	decision string,
	comment string,
) (domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		WITH reviewed_resource AS (
			UPDATE graphics.resources
			SET status = CASE $4::text
			        WHEN 'approved' THEN 'published'
			        WHEN 'rejected' THEN 'rejected'
			    END,
			    updated_at = CURRENT_TIMESTAMP,
			    published_at = CASE
			        WHEN $4::text = 'approved' THEN CURRENT_TIMESTAMP
			        ELSE published_at
			    END,
			    published_version = CASE
			        WHEN $4::text = 'approved' THEN version
			        ELSE published_version
			    END
			WHERE id = $1 AND version = $3 AND status = 'pending'
			RETURNING id, version, author_id, category_id, title, description,
			          status, created_at, updated_at, published_at
		),
		saved_review AS (
			INSERT INTO graphics.moderation_reviews (
				id, resource_id, moderator_id, reviewed_version, decision, comment
			)
			SELECT $6, id, $2, $3, $4, $5
			FROM reviewed_resource
			RETURNING resource_id
		),
		saved_publication AS (
			INSERT INTO graphics.resource_publications (
				resource_id, version, category_id, title, description, published_at
			)
			SELECT id, version, category_id, title, description, published_at
			FROM reviewed_resource
			WHERE $4::text = 'approved'
			ON CONFLICT (resource_id, version) DO UPDATE
			SET published_at = EXCLUDED.published_at
			RETURNING resource_id, version
		),
		saved_publication_tags AS (
			INSERT INTO graphics.resource_publication_tags (resource_id, version, tag_id)
			SELECT p.resource_id, p.version, t.tag_id
			FROM saved_publication AS p
			JOIN graphics.resource_tags AS t ON t.resource_id = p.resource_id
			ON CONFLICT (resource_id, version, tag_id) DO NOTHING
		),
		saved_publication_files AS (
			INSERT INTO graphics.resource_publication_files (
				resource_id, version, file_id, kind, storage_key,
				original_name, format, size_bytes, created_at
			)
			SELECT p.resource_id, p.version, f.id, f.kind, f.storage_key,
			       f.original_name, f.format, f.size_bytes, f.created_at
			FROM saved_publication AS p
			JOIN graphics.resource_files AS f ON f.resource_id = p.resource_id
			WHERE f.retired_at IS NULL
			ON CONFLICT (resource_id, version, file_id) DO NOTHING
		)
		SELECT r.id, r.version, r.author_id, r.category_id, r.title, r.description,
		       r.status, r.created_at, r.updated_at
		FROM reviewed_resource AS r
		JOIN saved_review AS s ON s.resource_id = r.id;
	`

	reviewID := uuid.New()

	row := r.pool.QueryRow(
		ctx,
		query,
		resourceID,
		moderatorID,
		version,
		decision,
		comment,
		reviewID,
	)

	var model ResourceModel
	if err := model.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Resource{}, fmt.Errorf("resource is no longer pending at the reviewed version: %w", core_errors.ErrConflict)
		}

		return domain.Resource{}, fmt.Errorf("scan reviewed resource: %w", err)
	}

	return modelToDomain(model), nil
}
