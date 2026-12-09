package resources_transport_http

//задаём JSON карточки и переносим значения из доменной модели

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

type ResourceDTOResponse struct {
	ID          uuid.UUID             `json:"id"`
	Version     int64                 `json:"version"`
	AuthorID    uuid.UUID             `json:"author_id"`
	CategoryID  uuid.UUID             `json:"category_id"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Status      domain.ResourceStatus `json:"status"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   *time.Time            `json:"updated_at"`
}

func resourceDTOFromDomain(resource domain.Resource) ResourceDTOResponse {
	return ResourceDTOResponse{
		ID:          resource.ID,
		Version:     resource.Version,
		AuthorID:    resource.AuthorID,
		CategoryID:  resource.CategoryID,
		Title:       resource.Title,
		Description: resource.Description,
		Status:      resource.Status,
		CreatedAt:   resource.CreatedAt,
		UpdatedAt:   resource.UpdatedAt,
	}
}

func resourceDTOsFromDomains(resources []domain.Resource) []ResourceDTOResponse {
	result := make([]ResourceDTOResponse, len(resources))

	for i, resource := range resources {
		result[i] = resourceDTOFromDomain(resource)
	}

	return result
}

type PlatformStatisticsDTOResponse struct {
	ResourcesTotal     int64 `json:"resources_total"`
	ResourcesPublished int64 `json:"resources_published"`
	Views              int64 `json:"views"`
	Downloads          int64 `json:"downloads"`
	Favorites          int64 `json:"favorites"`
}

func platformStatisticsDTOFromDomain(
	statistics domain.PlatformStatistics,
) PlatformStatisticsDTOResponse {
	return PlatformStatisticsDTOResponse{
		ResourcesTotal:     statistics.ResourcesTotal,
		ResourcesPublished: statistics.ResourcesPublished,
		Views:              statistics.Views,
		Downloads:          statistics.Downloads,
		Favorites:          statistics.Favorites,
	}
}

type ResourceHistoryDTOResponse struct {
	ID              uuid.UUID `json:"id"`
	Action          string    `json:"action"`
	ActorID         uuid.UUID `json:"actor_id"`
	ActorName       string    `json:"actor_name"`
	ReviewedVersion *int64    `json:"reviewed_version"`
	Comment         string    `json:"comment"`
	CreatedAt       time.Time `json:"created_at"`
}

func resourceHistoryDTOsFromDomains(
	history []domain.ResourceHistory,
) []ResourceHistoryDTOResponse {
	result := make([]ResourceHistoryDTOResponse, len(history))

	for i, entry := range history {
		result[i] = ResourceHistoryDTOResponse{
			ID:              entry.ID,
			Action:          entry.Action,
			ActorID:         entry.ActorID,
			ActorName:       entry.ActorName,
			ReviewedVersion: entry.ReviewedVersion,
			Comment:         entry.Comment,
			CreatedAt:       entry.CreatedAt,
		}
	}

	return result
}

type CatalogResourceDTOResponse struct {
	ResourceDTOResponse
	CoverURL *string `json:"cover_url"`
}

func catalogResourceDTOsFromDomains(resources []domain.CatalogResource) []CatalogResourceDTOResponse {
	result := make([]CatalogResourceDTOResponse, len(resources))

	for i, resource := range resources {
		item := CatalogResourceDTOResponse{
			ResourceDTOResponse: resourceDTOFromDomain(resource.Resource),
		}

		if resource.CoverFileID != nil {
			// Используем тот же маршрут, по которому публичная карточка открывает превью.
			url := publishedPreviewURL(resource.Resource.ID, *resource.CoverFileID)
			item.CoverURL = &url
		}

		result[i] = item
	}

	return result
}

// ResourceFileDTOResponse описывает метаданные, доступные клиенту.
type ResourceFileDTOResponse struct {
	ID           uuid.UUID               `json:"id"`
	ResourceID   uuid.UUID               `json:"resource_id"`
	Kind         domain.ResourceFileKind `json:"kind"`
	OriginalName string                  `json:"original_name"`
	Format       string                  `json:"format"`
	SizeBytes    int64                   `json:"size_bytes"`
	CreatedAt    time.Time               `json:"created_at"`
}

func resourceFileDTOFromDomain(file domain.ResourceFile) ResourceFileDTOResponse {
	return ResourceFileDTOResponse{
		ID:           file.ID,
		ResourceID:   file.ResourceID,
		Kind:         file.Kind,
		OriginalName: file.OriginalName,
		Format:       file.Format,
		SizeBytes:    file.SizeBytes,
		CreatedAt:    file.CreatedAt,
	}
}

func resourceFileDTOsFromDomains(files []domain.ResourceFile) []ResourceFileDTOResponse {
	result := make([]ResourceFileDTOResponse, len(files))
	for i, file := range files {
		result[i] = resourceFileDTOFromDomain(file)
	}

	return result
}

type ResourceWithTagsDTOResponse struct {
	ResourceDTOResponse
	TagIDs []uuid.UUID `json:"tag_ids"`
}

type ResourceDetailsDTOResponse struct {
	ResourceWithTagsDTOResponse
	PublishedVersion *int64 `json:"published_version"`
}

func resourceWithTagsDTOFromDomain(resource domain.Resource) ResourceWithTagsDTOResponse {
	return ResourceWithTagsDTOResponse{
		ResourceDTOResponse: resourceDTOFromDomain(resource),
		TagIDs:              resource.TagIDs,
	}
}

type ResourceReviewDTOResponse struct {
	ReviewedVersion int64     `json:"reviewed_version"`
	Decision        string    `json:"decision"`
	Comment         string    `json:"comment"`
	CreatedAt       time.Time `json:"created_at"`
}

func resourceReviewDTOFromDomain(review domain.ResourceReview) ResourceReviewDTOResponse {
	return ResourceReviewDTOResponse{
		ReviewedVersion: review.ReviewedVersion,
		Decision:        review.Decision,
		Comment:         review.Comment,
		CreatedAt:       review.CreatedAt,
	}
}

type ResourceStatisticsDTOResponse struct {
	Views         int64    `json:"views"`
	Downloads     int64    `json:"downloads"`
	Favorites     int64    `json:"favorites"`
	RatingAverage *float64 `json:"rating_average"`
	RatingCount   int64    `json:"rating_count"`
}

func resourceStatisticsDTOFromDomain(statistics domain.ResourceStatistics) ResourceStatisticsDTOResponse {
	return ResourceStatisticsDTOResponse{
		Views:         statistics.Views,
		Downloads:     statistics.Downloads,
		Favorites:     statistics.Favorites,
		RatingAverage: statistics.RatingAverage,
		RatingCount:   statistics.RatingCount,
	}
}

type DownloadHistoryEntryDTO struct {
	ID            uuid.UUID `json:"id"`
	ResourceID    uuid.UUID `json:"resource_id"`
	ResourceTitle string    `json:"resource_title"`
	OriginalName  string    `json:"original_name"`
	IssuedAt      time.Time `json:"issued_at"`
	Available     bool      `json:"available"`
}

func downloadHistoryDTOsFromDomains(history []domain.DownloadHistoryEntry) []DownloadHistoryEntryDTO {
	result := make([]DownloadHistoryEntryDTO, len(history))
	for i, entry := range history {
		result[i] = DownloadHistoryEntryDTO{
			ID:           entry.ID,
			ResourceID:   entry.ResourceID,
			OriginalName: entry.OriginalName,
			IssuedAt:     entry.IssuedAt,
			Available:    entry.Available,
		}

		// Показываем текущий заголовок только для карточки, доступной в каталоге
		if entry.Available {
			result[i].ResourceTitle = entry.ResourceTitle
		}
	}

	return result
}

// PublishedPreviewDTO содержит данные, нужные интерфейсу для открытия файла.
type PublishedPreviewDTO struct {
	ID     uuid.UUID               `json:"id"`
	Kind   domain.ResourceFileKind `json:"kind"`
	Format string                  `json:"format"`
	URL    string                  `json:"url"`
}

type PublishedOriginalDTO struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	Format       string    `json:"format"`
	SizeBytes    int64     `json:"size_bytes"`
}

type PublishedResourceDTOResponse struct {
	ResourceDTOResponse
	AuthorName    string                 `json:"author_name"`
	CategoryName  string                 `json:"category_name"`
	Tags          []string               `json:"tags"`
	Originals     []PublishedOriginalDTO `json:"originals"`
	Previews      []PublishedPreviewDTO  `json:"previews"`
	RatingAverage *float64               `json:"rating_average"`
	RatingCount   int64                  `json:"rating_count"`
}

func publishedResourceDTOFromDomain(published domain.PublishedResource) PublishedResourceDTOResponse {
	response := PublishedResourceDTOResponse{
		ResourceDTOResponse: resourceDTOFromDomain(published.Resource),
		AuthorName:          published.AuthorName,
		CategoryName:        published.CategoryName,
		Tags:                published.Tags,
		Originals:           make([]PublishedOriginalDTO, 0),
		Previews:            make([]PublishedPreviewDTO, 0),
		RatingAverage:       published.RatingAverage,
		RatingCount:         published.RatingCount,
	}

	for _, file := range published.Files {
		switch file.Kind {
		case domain.ResourceFileKindOriginal:
			response.Originals = append(response.Originals, PublishedOriginalDTO{
				ID:           file.ID,
				OriginalName: file.OriginalName,
				Format:       file.Format,
				SizeBytes:    file.SizeBytes,
			})
		case domain.ResourceFileKindImage, domain.ResourceFileKindPreview3D:
			response.Previews = append(response.Previews, PublishedPreviewDTO{
				ID:     file.ID,
				Kind:   file.Kind,
				Format: file.Format,
				URL:    publishedPreviewURL(published.Resource.ID, file.ID),
			})
		}
	}

	return response
}

func publishedPreviewURL(resourceID, fileID uuid.UUID) string {
	return fmt.Sprintf("/api/v1/catalog/resources/%s/previews/%s", resourceID, fileID)
}

type ResourceRatingDTOResponse struct {
	Score int16 `json:"score"`
}

type FavoriteResourceDTOResponse struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Available bool      `json:"available"`
}

func favoriteResourceDTOsFromDomains(resources []domain.FavoriteResource) []FavoriteResourceDTOResponse {
	result := make([]FavoriteResourceDTOResponse, len(resources))
	for i, resource := range resources {
		result[i] = FavoriteResourceDTOResponse{
			ID:        resource.ID,
			Available: resource.Available,
		}

		// Отдаём название только для карточки, доступной в каталоге
		if resource.Available {
			result[i].Title = resource.Title
		}
	}

	return result
}

type CurrentResourceRatingDTOResponse struct {
	Score *int16 `json:"score"`
}
