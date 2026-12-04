package tags_transport_http

import (
	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
)

type TagDTOResponse struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Version int64     `json:"version"`
}

func tagDTOFromDomain(tag domain.Tag) TagDTOResponse {
	return TagDTOResponse{
		ID:      tag.ID,
		Name:    tag.Name,
		Version: tag.Version,
	}
}

func tagDTOsFromDomains(tags []domain.Tag) []TagDTOResponse {
	result := make([]TagDTOResponse, len(tags))

	for i, tag := range tags {
		result[i] = tagDTOFromDomain(tag)
	}

	return result
}
