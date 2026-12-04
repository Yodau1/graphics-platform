package resources_transport_http

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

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

type GetPublishedResourceResponse struct {
	ResourceDTOResponse
	AuthorName    string                 `json:"author_name"`
	CategoryName  string                 `json:"category_name"`
	Tags          []string               `json:"tags"`
	Originals     []PublishedOriginalDTO `json:"originals"`
	Previews      []PublishedPreviewDTO  `json:"previews"`
	RatingAverage *float64               `json:"rating_average"`
	RatingCount   int64                  `json:"rating_count"`
}

// GetPublishedResource открывает публичную карточку со ссылками на её превью.
func (h *ResourcesHTTPHandler) GetPublishedResource(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	resourceID, err := core_http_request.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resourceID path value")
		return
	}

	// GetPublishedResource получает карточку и метаданные её превью.
	// ServeMux направляет HEAD в тот же обработчик. Просмотр считаем только для GET
	countView := r.Method == http.MethodGet
	published, err := h.resourcesService.GetPublishedResource(ctx, resourceID, countView)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get published resource")
		return
	}

	response := GetPublishedResourceResponse{
		ResourceDTOResponse: resourceDTOFromDomain(published.Resource),
		AuthorName:          published.AuthorName,
		CategoryName:        published.CategoryName,
		Tags:                published.Tags,
		Originals:           make([]PublishedOriginalDTO, 0),
		Previews:            make([]PublishedPreviewDTO, 0),
		RatingAverage:       published.RatingAverage,
		RatingCount:         published.RatingCount,
	}

	// Из одного списка файлов собираем два массива для клиента.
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
				// URL ведёт в существующий обработчик публичного превью.
				URL: fmt.Sprintf("/api/v1/catalog/resources/%s/previews/%s", resourceID, file.ID),
			})
		}
	}

	responseHandler.JSONResponse(response, http.StatusOK)
}
