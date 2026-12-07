package resources_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type GetPublishedResourceResponse PublishedResourceDTOResponse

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

	response := GetPublishedResourceResponse(publishedResourceDTOFromDomain(published))
	responseHandler.JSONResponse(response, http.StatusOK)
}
