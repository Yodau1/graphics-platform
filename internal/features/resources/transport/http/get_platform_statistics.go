package resources_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type GetPlatformStatisticsResponse PlatformStatisticsDTOResponse

func (h *ResourcesHTTPHandler) GetPlatformStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	w.Header().Set("Cache-Control", "no-store")

	statistics, err := h.resourcesService.GetPlatformStatistics(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get platform statistics")
		return
	}

	response := GetPlatformStatisticsResponse(platformStatisticsDTOFromDomain(statistics))
	responseHandler.JSONResponse(response, http.StatusOK)
}
