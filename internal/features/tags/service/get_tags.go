package tags_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *TagsService) GetTags(ctx context.Context) ([]domain.Tag, error) {
	tags, err := s.tagsRepository.GetTags(ctx)
	if err != nil {
		return nil, fmt.Errorf("get tags from repository: %w", err)
	}

	return tags, nil
}
