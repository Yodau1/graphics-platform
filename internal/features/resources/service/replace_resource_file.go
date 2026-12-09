package resources_service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

func (s *ResourcesService) ReplaceResourceFile(
	ctx context.Context,
	user domain.User,
	resourceID uuid.UUID,
	fileID uuid.UUID,
	originalName string,
	data []byte,
) (domain.ResourceFile, error) {
	if user.Role != domain.UserRoleAuthor {
		return domain.ResourceFile{}, fmt.Errorf("author role required: %w", core_errors.ErrForbidden)
	}

	// Читает владельца, статус и текущую версию карточки из БД
	resource, err := s.resourcesRepository.GetResource(ctx, resourceID)
	if err != nil {
		return domain.ResourceFile{}, fmt.Errorf("get resource from repository: %w", err)
	}
	if resource.AuthorID != user.ID {
		return domain.ResourceFile{}, core_errors.ErrNotFound
	}
	if err := resource.ValidateContentEdit(); err != nil {
		return domain.ResourceFile{}, err
	}

	oldFile, err := s.resourcesRepository.GetResourceFile(ctx, resourceID, fileID)
	if err != nil {
		return domain.ResourceFile{}, fmt.Errorf("get resource file from repository: %w", err)
	}

	// Проверяем новое содержимое по назначению уже прикреплённого файла
	originalName, format, err := validateResourceFile(ctx, oldFile.Kind, originalName, data)
	if err != nil {
		return domain.ResourceFile{}, err
	}

	// Сравниваем байты только тогда, когда имя, формат и размер уже совпали.
	if oldFile.OriginalName == originalName &&
		oldFile.Format == format &&
		oldFile.SizeBytes == int64(len(data)) {
		same, err := s.sameResourceFileContent(ctx, oldFile.StorageKey, data)
		if err != nil {
			return domain.ResourceFile{}, err
		}
		if same {
			return oldFile, nil // Такой же файл не создаёт новую редакцию.
		}
	}

	// Генерирует свободный ключ хранения для новых байтов.
	newFile := domain.CreateResourceFile(resourceID, oldFile.Kind, originalName, format, int64(len(data)))

	// Пишет содержимое под новым ключом. Старый файл в этот момент доступен.
	if err := s.fileStorage.SaveFile(ctx, newFile.StorageKey, data); err != nil {
		return domain.ResourceFile{}, fmt.Errorf("save replacement file: %w", err)
	}

	// Переключает ключ в БД и увеличивает версию карточки.
	if err := s.resourcesRepository.ReplaceResourceFile(ctx, resource, oldFile, newFile); err != nil {
		if errors.Is(err, core_errors.ErrConflict) {
			if cleanupErr := s.fileStorage.DeleteFile(newFile.StorageKey); cleanupErr != nil {
				log.Printf("delete unused replacement file for resource file %s: %v", fileID, cleanupErr)
			}
		}

		return domain.ResourceFile{}, fmt.Errorf("replace resource file in repository: %w", err)
	}

	// Старый ключ может всё ещё использоваться одобренной редакцией
	referenced, err := s.resourcesRepository.IsResourceFileInPublication(ctx, oldFile.StorageKey)
	if err != nil {
		// Если проверка не удалась, безопаснее сохранить прежний файл
		log.Printf("check publication references for resource file %s: %v", oldFile.ID, err)
	} else if !referenced {
		if err := s.fileStorage.DeleteFile(oldFile.StorageKey); err != nil {
			log.Printf("delete old content for resource file %s: %v", oldFile.ID, err)
		}
	}

	newFile.ID = oldFile.ID
	newFile.CreatedAt = oldFile.CreatedAt

	return newFile, nil
}

// sameResourceFileContent сравнивает новую загрузку с текущим файлом.
func (s *ResourcesService) sameResourceFileContent(ctx context.Context, key string, data []byte) (bool, error) {
	content, err := s.fileStorage.OpenFile(ctx, key)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil // Если байты отсутствуют на диске, замена может восстановить файл
	}
	if err != nil {
		return false, fmt.Errorf("open current resource file: %w", err)
	}
	defer content.Close() // Закрываем текущий файл перед возвратом из функции

	// LimitReader ограничивает чтение. Лишний байт позволит заметить более длинный файл
	current, err := io.ReadAll(io.LimitReader(content, int64(len(data))+1))
	if err != nil {
		return false, fmt.Errorf("read current resource file: %w", err)
	}

	return bytes.Equal(current, data), nil // Equal проверяет точное совпадение байтов
}
