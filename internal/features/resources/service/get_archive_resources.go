package resources_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// GetArchivedResources возвращает собственный архив пользователя или весь архив администратору
func (s *ResourcesService) GetArchivedResources(
	ctx context.Context,
	user domain.User,
) ([]domain.Resource, error) {
	// Берём ID из проверенной сессии. Только администратор получает архив без фильтра
	authorID := &user.ID
	if user.Role == domain.UserRoleAdmin {
		authorID = nil
	}

	resources, err := s.resourcesRepository.GetArchivedResources(ctx, authorID)
	if err != nil {
		return nil, fmt.Errorf("get archived resources from repository: %w", err)
	}

	return resources, nil
}
