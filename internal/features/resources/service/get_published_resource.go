package resources_service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// GetPublishedResource собирает карточку и метаданные её действующих файлов
func (s *ResourcesService) GetPublishedResource(
	ctx context.Context,
	id uuid.UUID,
	countView bool,
) (domain.PublishedResource, error) {
	published, err := s.resourcesRepository.GetPublishedResource(ctx, id)
	if err != nil {
		return domain.PublishedResource{}, fmt.Errorf("get published resource from repository: %w", err)
	}

	files, err := s.resourcesRepository.GetPublishedResourceFiles(ctx, published.Resource.ID, published.Resource.Version)
	if err != nil {
		return domain.PublishedResource{}, fmt.Errorf("get published resource files: %w", err)
	}

	published.Files = files

	// Считаем просмотр после успешной загрузки карточки и её файлов
	if countView {
		if err := s.resourcesRepository.SaveResourceView(ctx, published.Resource.ID); err != nil {
			return domain.PublishedResource{}, fmt.Errorf("record resource view: %w", err)
		}
	}

	return published, nil
}
