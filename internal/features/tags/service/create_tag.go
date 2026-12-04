package tags_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *TagsService) CreateTag(ctx context.Context, name string) (domain.Tag, error) {
	tag := domain.CreateTag(name)
	if err := tag.Validate(); err != nil {
		return domain.Tag{}, fmt.Errorf("validate tag: %w", err)
	}

	savedTag, err := s.tagsRepository.SaveTag(ctx, tag)
	if err != nil {
		return domain.Tag{}, fmt.Errorf("save tag in repository: %w", err)
	}

	return savedTag, nil
}
