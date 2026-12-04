package tags_postgres_repository

import core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"

type TagsRepository struct {
	pool core_postgres_pool.Pool
}

func NewTagsRepository(pool core_postgres_pool.Pool) *TagsRepository {
	return &TagsRepository{pool: pool}
}