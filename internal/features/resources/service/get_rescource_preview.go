package resources_service

import (
	"context"
	"fmt"
	"io"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	"github.com/google/uuid"
)

// Открываем файл для предросмотра
func (s *ResourcesService) GetResourcePreview(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
	fileID uuid.UUID,
) (domain.ResourceFile, io.ReadSeekCloser, error) {
	//Получаем карточку, если она существует и доступна пользователю
	resource, err := s.GetResource(ctx, user, resourceID)
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("get resource for preview: %w", err)
	}
	//Ищем нужный файл по ID карточки и ID файла
	file, err := s.resourcesRepository.GetResourceFile(ctx, resource.ID, fileID)
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("get resource file: %w", err)
	}

	//открываем только обложки и 3D-превью
	switch file.Kind {
	case domain.ResourceFileKindImage, domain.ResourceFileKindPreview3D:
		// Обложка и 3D-превью доступны тем, кто может открыть закрытую карточку
	case domain.ResourceFileKindOriginal:
		// Сам оригинал может открыть для проверки только администратор
		if user.Role != domain.UserRoleAdmin {
			return domain.ResourceFile{}, nil, core_errors.ErrNotFound
		}
	default:
		return domain.ResourceFile{}, nil, core_errors.ErrNotFound
	}

	//Открываем файл по ключу, который получили из БД
	content, err := s.fileStorage.OpenFile(ctx, file.StorageKey)
	if err != nil {
		return domain.ResourceFile{}, nil, fmt.Errorf("open resource preview: %w", err)
	}

	return file, content, nil

}
