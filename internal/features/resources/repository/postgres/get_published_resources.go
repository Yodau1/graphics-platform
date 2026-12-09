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
		SELECT r.id, p.version, r.author_id, p.category_id,
		       p.title, p.description, 'published'::text, r.created_at, p.published_at,
		       (
		           SELECT f.file_id
		           FROM graphics.resource_publication_files AS f
		           WHERE f.resource_id = p.resource_id
		             AND f.version = p.version
		             AND f.kind = 'image'
		           ORDER BY f.created_at DESC, f.file_id DESC
		           LIMIT 1
		       )
		FROM graphics.resources AS r
		JOIN graphics.resource_publications AS p
		  ON p.resource_id = r.id AND p.version = r.published_version
		JOIN graphics.users AS u ON u.id = r.author_id AND u.is_active
		WHERE ($2::uuid IS NULL OR p.category_id = $2)
		  AND ($1 = '' OR strpos(lower(p.title), lower($1)) > 0)
		  AND ($3::uuid IS NULL OR EXISTS (
		      SELECT 1
		      FROM graphics.resource_publication_tags AS t
		      WHERE t.resource_id = p.resource_id
		        AND t.version = p.version
		        AND t.tag_id = $3
		  ))
		  AND ($4::text = '' OR EXISTS (
		      SELECT 1
		      FROM graphics.resource_publication_files AS f
		      WHERE f.resource_id = p.resource_id
		        AND f.version = p.version
		        AND f.kind = 'original'
		        AND f.format = $4
		  ))
		ORDER BY p.published_at DESC, r.id DESC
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
