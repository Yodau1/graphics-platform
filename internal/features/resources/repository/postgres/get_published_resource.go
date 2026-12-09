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

// GetPublishedResource читает карточку и данные для её публичной страницы
func (r *ResourcesRepository) GetPublishedResource(
	ctx context.Context,
	id uuid.UUID,
) (domain.PublishedResource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT r.id, p.version, r.author_id, p.category_id, p.title,
		       p.description, 'published'::text, r.created_at, p.published_at,
		       u.name, c.name,
		       ARRAY(
		           SELECT t.name::text
		           FROM graphics.resource_publication_tags AS pt
		           JOIN graphics.tags AS t ON t.id = pt.tag_id
		           WHERE pt.resource_id = p.resource_id AND pt.version = p.version
		           ORDER BY t.name
		       ),
		       rating.average_score,
		       rating.rating_count
		FROM graphics.resources AS r
		JOIN graphics.resource_publications AS p
		  ON p.resource_id = r.id AND p.version = r.published_version
		JOIN graphics.users AS u ON u.id = r.author_id AND u.is_active
		JOIN graphics.categories AS c ON c.id = p.category_id
		CROSS JOIN LATERAL (
		    SELECT AVG(rr.score)::double precision AS average_score,
		           COUNT(*) AS rating_count
		    FROM graphics.resource_ratings AS rr
		    WHERE rr.resource_id = r.id
		) AS rating
		WHERE r.id = $1;
	`

	row := r.pool.QueryRow(ctx, query, id)

	var model publishedResourceModel
	err := model.Scan(row)
	if errors.Is(err, core_postgres_pool.ErrNoRows) {
		return domain.PublishedResource{}, fmt.Errorf("published resource not found: %w", core_errors.ErrNotFound)
	}
	if err != nil {
		return domain.PublishedResource{}, fmt.Errorf("scan published resource: %w", err)
	}

	return publishedResourceModelToDomain(model), nil
}
