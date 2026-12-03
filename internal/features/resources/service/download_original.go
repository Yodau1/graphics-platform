package resources_service

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// DownloadOriginal открывает оригинал и сохраняет информацию о выдаче оригинала
func (s *ResourcesService) DownloadOriginal(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
	fileID uuid.UUID,
) (domain.ResourceFile, io.ReadSeekCloser, error) {
	// Проверяем, что файл принадлежит карточке и доступен для скачивания
	file, err := s.resourcesRepository.GetPublishedOriginal(ctx, resourceID, fileID)
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("get published original: %w", err)
	}

	// OpenFile открывает файл по внутреннему ключу хранения
	content, err := s.fileStorage.OpenFile(ctx, file.StorageKey)
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("open published original: %w", err)
	}

	if err := s.resourcesRepository.SaveDownload(ctx, user.ID, file); err != nil {
		_ = content.Close()
		return domain.ResourceFile{}, nil, fmt.Errorf("register original download: %w", err)
	}

	// При успехе обработчик получит открытый файл и закроет его после передачи
	return file, content, nil
}
