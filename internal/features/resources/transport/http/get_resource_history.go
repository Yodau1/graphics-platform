package resources_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type GetResourceHistoryResponse []ResourceHistoryDTOResponse

func (h *ResourcesHTTPHandler) GetResourceHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	// История содержит комментарии модераторов и доступна только администратору.
	w.Header().Set("Cache-Control", "no-store")

	resourceID, err := core_http_request.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resource ID")
		return
	}

	history, err := h.resourcesService.GetResourceHistory(ctx, resourceID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resource history")
		return
	}

	response := GetResourceHistoryResponse(resourceHistoryDTOsFromDomains(history))
	responseHandler.JSONResponse(response, http.StatusOK)
}
