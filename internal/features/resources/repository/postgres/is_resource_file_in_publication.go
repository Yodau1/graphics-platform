package resources_postgres_repository

import (
	"context"
	"fmt"
)

func (r *ResourcesRepository) IsResourceFileInPublication(
	ctx context.Context,
	storageKey string,
) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM graphics.resource_publication_files
			WHERE storage_key = $1
		);
	`

	var referenced bool
	if err := r.pool.QueryRow(ctx, query, storageKey).Scan(&referenced); err != nil {
		return false, fmt.Errorf("check resource file in publication: %w", err)
	}

	return referenced, nil
}
