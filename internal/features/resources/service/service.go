package resources_service

import (
	"context"
	"io"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

type ResourcesRepository interface {
	SaveResource(
		ctx context.Context,
		resource domain.Resource,
		tagIDs []uuid.UUID,
	) (domain.Resource, error)
	GetResource(
		ctx context.Context,
		id uuid.UUID,
	) (domain.Resource, error)
	GetResources(
		ctx context.Context,
		authorID uuid.UUID,
	) ([]domain.Resource, error)
	UpdateResource(
		ctx context.Context,
		resource domain.Resource,
		expectedStatus domain.ResourceStatus,
	) (domain.Resource, error)
	SaveResourceFile(
		ctx context.Context,
		resource domain.Resource,
		file domain.ResourceFile,
	) error
	GetResourceFiles(
		ctx context.Context,
		resourceID uuid.UUID,
	) ([]domain.ResourceFile, error)
	DeleteResourceFile(
		ctx context.Context,
		resource domain.Resource,
		fileID uuid.UUID,
	) error
	GetResourceFile(
		ctx context.Context,
		resourceID uuid.UUID,
		fileID uuid.UUID,
	) (domain.ResourceFile, error)
	ReplaceResourceFile(
		ctx context.Context,
		resource domain.Resource,
		oldFile domain.ResourceFile,
		newFile domain.ResourceFile,
	) error
	SubmitResource(
		ctx context.Context,
		resource domain.Resource,
	) (domain.Resource, error)
	GetPendingResources(
		ctx context.Context,
	) ([]domain.Resource, error)
	ReviewResource(
		ctx context.Context,
		resourceID uuid.UUID,
		moderatorID uuid.UUID,
		version int64,
		decision string,
		comment string,
	) (domain.Resource, error)
	GetPublishedResources(
		ctx context.Context,
		search string,
		categoryID *uuid.UUID,
		tagID *uuid.UUID,
		format string,
		limit int,
		offset int,
	) ([]domain.CatalogResource, error)
	GetPublishedResource(
		ctx context.Context,
		id uuid.UUID,
	) (domain.PublishedResource, error)
	GetPublishedPreview(
		ctx context.Context,
		resourceID uuid.UUID,
		fileID uuid.UUID,
	) (domain.ResourceFile, error)
	GetPublishedResourceFiles(
		ctx context.Context,
		resourceID uuid.UUID,
		version int64,
	) ([]domain.ResourceFile, error)
	HideResource(
		ctx context.Context,
		resourceID uuid.UUID,
		moderatorID uuid.UUID,
		version int64,
		reason string,
	) (domain.Resource, error)
	GetResourceReview(
		ctx context.Context,
		resourceID uuid.UUID,
	) (domain.ResourceReview, error)
	ArchiveResource(
		ctx context.Context,
		resource domain.Resource,
	) error
	GetArchivedResources(
		ctx context.Context,
		authorID *uuid.UUID,
	) ([]domain.Resource, error)
	GetFavoriteResources(
		ctx context.Context,
		userID uuid.UUID,
	) ([]domain.FavoriteResource, error)
	GetDownloadHistory(
		ctx context.Context,
		userID uuid.UUID,
	) ([]domain.DownloadHistoryEntry, error)
	GetPublishedOriginal(
		ctx context.Context,
		resourceID uuid.UUID,
		fileID uuid.UUID,
	) (domain.ResourceFile, error)
	SaveDownload(
		ctx context.Context,
		userID uuid.UUID,
		file domain.ResourceFile,
		publishedOnly bool,
	) error
	AddFavoriteResource(
		ctx context.Context,
		userID uuid.UUID,
		resourceID uuid.UUID,
	) (domain.Resource, error)
	DeleteFavoriteResource(
		ctx context.Context,
		userID uuid.UUID,
		resourceID uuid.UUID,
	) error
	SaveResourceView(
		ctx context.Context,
		resourceID uuid.UUID,
	) error
	SaveResourceRating(
		ctx context.Context,
		userID uuid.UUID,
		resourceID uuid.UUID,
		score int16,
	) error
	GetResourceStatistics(
		ctx context.Context,
		resourceID uuid.UUID,
		authorID uuid.UUID,
	) (domain.ResourceStatistics, error)
	GetPlatformStatistics(
		ctx context.Context,
	) (domain.PlatformStatistics, error)
	GetResourceHistory(
		ctx context.Context,
		resource domain.Resource,
	) ([]domain.ResourceHistory, error)
	GetResourceRating(
		ctx context.Context,
		userID uuid.UUID,
		resourceID uuid.UUID,
	) (*int16, error)
	RestoreResource(
		ctx context.Context,
		resource domain.Resource,
	) error
	IsResourceFileInPublication(
		ctx context.Context,
		storageKey string,
	) (bool, error)
}

type ResourceFileStorage interface {
	SaveFile(ctx context.Context, key string, data []byte) error
	DeleteFile(key string) error
	OpenFile(
		ctx context.Context,
		key string,
	) (io.ReadSeekCloser, error)
}

type ResourcesService struct {
	resourcesRepository ResourcesRepository
	fileStorage         ResourceFileStorage
}

func NewResourcesService(
	resourcesRepository ResourcesRepository,
	fileStorage ResourceFileStorage,
) *ResourcesService {
	return &ResourcesService{
		resourcesRepository: resourcesRepository,
		fileStorage:         fileStorage,
	}
}
