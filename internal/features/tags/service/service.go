package tags_service

import (
	"context"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

type TagsRepository interface {
	GetTags(
		ctx context.Context,
	) ([]domain.Tag, error)
	SaveTag(
		ctx context.Context,
		tag domain.Tag,
	) (domain.Tag, error)
	GetTag(
		ctx context.Context,
		id uuid.UUID,
	) (domain.Tag, error)
	UpdateTag(
		ctx context.Context,
		tag domain.Tag,
	) (domain.Tag, error)
	DeleteTag(
		ctx context.Context,
		id uuid.UUID,
	) error
}

type TagsService struct {
	tagsRepository TagsRepository
}

func NewTagsService(tagsRepository TagsRepository) *TagsService {
	return &TagsService{tagsRepository: tagsRepository}
}
