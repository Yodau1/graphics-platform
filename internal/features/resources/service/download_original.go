package resources_service

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

// DownloadOriginal открывает оригинал и сохраняет информацию о выдаче оригинала
func (s *ResourcesService) DownloadOriginal(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
	fileID uuid.UUID,
	publishedOnly bool,
) (domain.ResourceFile, io.ReadSeekCloser, error) {
	var file domain.ResourceFile
	var err error

	if publishedOnly {
		// В каталоге доступен только оригинал опубликованной карточки активного автора.
		file, err = s.resourcesRepository.GetPublishedOriginal(ctx, resourceID, fileID)
	} else {
		// GetResource проверяет, что запрос пришёл от владельца или администратора.
		if _, err := s.GetResource(ctx, user, resourceID); err != nil {
			return domain.ResourceFile{}, nil, fmt.Errorf("get resource for download: %w", err)
		}

		// GetResourceFile читает только действующий файл указанной карточки.
		file, err = s.resourcesRepository.GetResourceFile(ctx, resourceID, fileID)
	}
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("get resource file for download: %w", err)
	}

	// Закрытый поиск файла может вернуть обложку или превью. Выдаём только оригиналы.
	if file.Kind != domain.ResourceFileKindOriginal {
		return domain.ResourceFile{}, nil, core_errors.ErrNotFound
	}

	content, err := s.fileStorage.OpenFile(ctx, file.StorageKey)
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("open original: %w", err)
	}

	// Регистрируем выдачу после открытия файла и до отправки ответа.
	if err := s.resourcesRepository.SaveDownload(ctx, user.ID, file, publishedOnly); err != nil {
		_ = content.Close()
		return domain.ResourceFile{}, nil, fmt.Errorf("register original download: %w", err)
	}

	return file, content, nil
}
