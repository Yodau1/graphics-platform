package resources_service

import (
	"context"
	"fmt"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

// GetDownloadHistory возвращает историю пользователя из текущей сессии
func (s *ResourcesService) GetDownloadHistory(
	ctx context.Context,
	user domain.User,
) ([]domain.DownloadHistoryEntry, error) {
	history, err := s.resourcesRepository.GetDownloadHistory(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("get download history from repository: %w", err)
	}

	return history, nil
}
