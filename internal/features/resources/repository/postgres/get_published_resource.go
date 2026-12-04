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
		SELECT r.id, r.version, r.author_id, r.category_id, r.title,
		       r.description, r.status, r.created_at, r.updated_at,
		       u.name, c.name,
			   -- ARRAY собирает названия тегов в один массив
		       ARRAY(
		           SELECT t.name::text
		           FROM graphics.resource_tags AS rt
		           JOIN graphics.tags AS t ON t.id = rt.tag_id
		           WHERE rt.resource_id = r.id
		           ORDER BY t.name
		       ),
				rating.average_score,
				rating.rating_count
		FROM graphics.resources AS r
		JOIN graphics.users AS u ON u.id = r.author_id
		JOIN graphics.categories AS c ON c.id = r.category_id
		CROSS JOIN LATERAL (
		    SELECT AVG(rr.score)::double precision AS average_score,
		           COUNT(*) AS rating_count
		    FROM graphics.resource_ratings AS rr
		    WHERE rr.resource_id = r.id
		) AS rating
		WHERE r.id = $1 AND r.status = 'published';
	`

	row := r.pool.QueryRow(ctx, query, id)

	var model ResourceModel
	var published domain.PublishedResource
	err := row.Scan(
		&model.ID,
		&model.Version,
		&model.AuthorID,
		&model.CategoryID,
		&model.Title,
		&model.Description,
		&model.Status,
		&model.CreatedAt,
		&model.UpdatedAt,
		&published.AuthorName,
		&published.CategoryName,
		&published.Tags,
		&published.RatingAverage,
		&published.RatingCount,
	)
	if errors.Is(err, core_postgres_pool.ErrNoRows) {
		return domain.PublishedResource{}, fmt.Errorf("published resource not found: %w", core_errors.ErrNotFound)
	}
	if err != nil {
		return domain.PublishedResource{}, fmt.Errorf("scan published resource: %w", err)
	}

	published.Resource = modelToDomain(model)

	return published, nil
}
