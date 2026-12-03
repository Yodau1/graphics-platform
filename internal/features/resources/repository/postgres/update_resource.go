package resources_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

// UpdateResource сохраняет изменения, если версия карточки ещё актуальна.
func (r *ResourcesRepository) UpdateResource(
	ctx context.Context,
	resource domain.Resource,
	expectedStatus domain.ResourceStatus,
) (domain.Resource, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	WITH updated_resource AS (
		UPDATE graphics.resources
		SET category_id = $1,
		    title = $2,
		    description = $3,
		    status = $4,
		    updated_at = $5,
		    version = version + 1
		WHERE id = $6 AND version = $7 AND status = $8
		RETURNING id, version, author_id, category_id, title, description,
		          status, created_at, updated_at
	),
	desired_tags AS (
		SELECT tag_id
		FROM unnest($9::uuid[]) AS t(tag_id)
	),
	deleted_tags AS (
		DELETE FROM graphics.resource_tags AS rt
		USING updated_resource AS r
		WHERE rt.resource_id = r.id
		  AND NOT EXISTS (
		      SELECT 1
		      FROM desired_tags AS t
		      WHERE t.tag_id = rt.tag_id
		  )
	),
	added_tags AS (
		INSERT INTO graphics.resource_tags (resource_id, tag_id)
		SELECT r.id, t.tag_id
		FROM updated_resource AS r
		CROSS JOIN desired_tags AS t
		ON CONFLICT (resource_id, tag_id) DO NOTHING
	)
	SELECT id, version, author_id, category_id, title, description,
	       status, created_at, updated_at
	FROM updated_resource;
`

	row := r.pool.QueryRow(
		ctx,
		query,
		resource.CategoryID,
		resource.Title,
		resource.Description,
		string(resource.Status),
		resource.UpdatedAt,
		resource.ID,
		resource.Version,
		string(expectedStatus), // $8 — статус, который сервис прочитал до правки.
		resource.TagIDs,
	)

	var model ResourceModel
	if err := model.Scan(row); err != nil {
		switch {
		case errors.Is(err, core_postgres_pool.ErrNoRows):
			return domain.Resource{}, fmt.Errorf("resource changed concurrently: %w", core_errors.ErrConflict)
		case errors.Is(err, core_postgres_pool.ErrViolatesForeignKey):
			return domain.Resource{}, fmt.Errorf("resource category or tag does not exist: %w", core_errors.ErrConflict)
		default:
			return domain.Resource{}, fmt.Errorf("scan updated resource: %w", err)
		}
	}

	updatedResource := modelToDomain(model)
	updatedResource.TagIDs = resource.TagIDs

	return updatedResource, nil
}
