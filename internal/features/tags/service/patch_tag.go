package tags_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

func (s *TagsService) PatchTag(
	ctx context.Context,
	id uuid.UUID,
	patch domain.TagPatch,
) (domain.Tag, error) {
	tag, err := s.tagsRepository.GetTag(ctx, id)
	if err != nil {
		return domain.Tag{}, fmt.Errorf("get tag from repository: %w", err)
	}

	previousName := tag.Name
	if err := tag.ApplyPatch(patch); err != nil {
		return domain.Tag{}, fmt.Errorf("apply tag patch: %w", err)
	}

	if tag.Name == previousName {
		return tag, nil
	}

	updatedTag, err := s.tagsRepository.UpdateTag(ctx, tag)
	if err != nil {
		return domain.Tag{}, fmt.Errorf("update tag in repository: %w", err)
	}

	return updatedTag, nil
}
