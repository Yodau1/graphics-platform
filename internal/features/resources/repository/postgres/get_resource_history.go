package resources_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (r *ResourcesRepository) GetResourceHistory(
	ctx context.Context,
	resource domain.Resource,
) ([]domain.ResourceHistory, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		WITH history AS (
			SELECT mr.id,
			       mr.decision AS action,
			       mr.moderator_id AS actor_id,
			       mr.reviewed_version,
			       mr.comment,
			       mr.created_at
			FROM graphics.moderation_reviews AS mr
			WHERE mr.resource_id = $1

			UNION ALL

			SELECT e.id,
			       e.action,
			       e.actor_id,
			       NULL::bigint,
			       COALESCE(e.details->>'reason', ''),
			       e.created_at
			FROM graphics.resource_events AS e
			WHERE e.resource_id = $1 AND e.action = 'hidden'
		)
		SELECT h.id, h.action, h.actor_id, u.name,
		       h.reviewed_version, h.comment, h.created_at
		FROM history AS h
		JOIN graphics.users AS u ON u.id = h.actor_id
		ORDER BY h.created_at DESC, h.id DESC;
	`

	rows, err := r.pool.Query(ctx, query, resource.ID)
	if err != nil {
		return nil, fmt.Errorf("query resource history: %w", err)
	}
	defer rows.Close()

	history := make([]domain.ResourceHistory, 0)
	for rows.Next() {
		var model resourceHistoryModel

		if err := model.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan resource history: %w", err)
		}

		history = append(history, resourceHistoryModelToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate resource history: %w", err)
	}

	return history, nil

}
