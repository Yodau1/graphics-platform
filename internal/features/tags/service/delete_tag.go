package tags_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s *TagsService) DeleteTag(ctx context.Context, id uuid.UUID) error {
	if err := s.tagsRepository.DeleteTag(ctx, id); err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}

	return nil
}
