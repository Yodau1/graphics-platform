package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	"github.com/google/uuid"
)

// Поиск нескольких опубликованных ресурсов по названию, фильтрам и с пагинацией
func (r *ResourcesRepository) GetPublishedResources(
	ctx context.Context,
	search string,
	categoryID *uuid.UUID,
	tagID *uuid.UUID,
	format string,
	limit int,
	offset int,
) ([]domain.CatalogResource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT r.id, r.version, r.author_id, r.category_id,
       r.title, r.description, r.status, r.created_at, r.updated_at,
       (
           SELECT f.id
           FROM graphics.resource_files AS f
           WHERE f.resource_id = r.id
             AND f.kind = 'image'
             AND f.retired_at IS NULL
           ORDER BY f.created_at DESC, f.id DESC
           LIMIT 1
       )
	FROM graphics.resources AS r
	JOIN graphics.users AS u ON u.id = r.author_id AND u.is_active
		WHERE r.status = 'published'
		  AND ($2::uuid IS NULL OR r.category_id = $2)
		  AND ($1 = '' OR strpos(lower(r.title), lower($1)) > 0)
		  AND ($3::uuid IS NULL OR EXISTS (
		      SELECT 1
		      FROM graphics.resource_tags AS rt
		      WHERE rt.resource_id = r.id
		        AND rt.tag_id = $3
		  ))
		  AND ($4::text = '' OR EXISTS (
		      SELECT 1
		      FROM graphics.resource_files AS f
		      WHERE f.resource_id = r.id
		        AND f.kind = 'original'
		        AND f.retired_at IS NULL
		        AND f.format = $4
		  ))
		ORDER BY r.published_at DESC NULLS LAST, r.id DESC
		LIMIT $5 OFFSET $6;
`

	rows, err := r.pool.Query(ctx, query, search, categoryID, tagID, format, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query published resources: %w", err)
	}
	defer rows.Close()

	resources := make([]domain.CatalogResource, 0)
	for rows.Next() {
		var model catalogResourceModel
		if err := model.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan published resource: %w", err)
		}

		resources = append(resources, catalogResourceModelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate published resources: %w", err)
	}

	return resources, nil

}
