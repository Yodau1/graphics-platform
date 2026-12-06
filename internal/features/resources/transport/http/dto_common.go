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
			url := fmt.Sprintf(
				"/api/v1/catalog/resources/%s/previews/%s",
				resource.Resource.ID,
				*resource.CoverFileID,
			)
			item.CoverURL = &url
		}

		result[i] = item
	}

	return result
}
