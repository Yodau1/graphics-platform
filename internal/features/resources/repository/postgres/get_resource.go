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

func (r *ResourcesRepository) GetResource(
	ctx context.Context,
	id uuid.UUID,
) (domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT r.id, r.version, r.author_id, r.category_id, r.title,
	       r.description, r.status, r.created_at, r.updated_at,
	       ARRAY(
	           SELECT rt.tag_id
	           FROM graphics.resource_tags AS rt
	           WHERE rt.resource_id = r.id
	           ORDER BY rt.tag_id
	       )
	FROM graphics.resources AS r
	WHERE r.id = $1;
`

	row := r.pool.QueryRow(ctx, query, id)

	var model ResourceModel
	var tagIDs []uuid.UUID

	if err := row.Scan(
		&model.ID,
		&model.Version,
		&model.AuthorID,
		&model.CategoryID,
		&model.Title,
		&model.Description,
		&model.Status,
		&model.CreatedAt,
		&model.UpdatedAt,
		&tagIDs,
	); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.Resource{}, fmt.Errorf("resource with id='%s': %w", id, core_errors.ErrNotFound)
		}

		return domain.Resource{}, fmt.Errorf("scan resource: %w", err)
	}

	resource := modelToDomain(model)
	resource.TagIDs = tagIDs

	return resource, nil
}
