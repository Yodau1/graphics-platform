package resources_transport_http

import (
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type GetResourceStatisticsResponse struct {
	Views         int64    `json:"views"`
	Downloads     int64    `json:"downloads"`
	Favorites     int64    `json:"favorites"`
	RatingAverage *float64 `json:"rating_average"`
	RatingCount   int64    `json:"rating_count"`
}

func (h *ResourcesHTTPHandler) GetResourceStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	w.Header().Set("Cache-Control", "no-store")

	user, ok := core_http_middleware.AuthenticatedUserFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "authenticated user required")
		return
	}

	resourceID, err := core_http_request.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resourceID path value")
		return
	}

	statistics, err := h.resourcesService.GetResourceStatistics(ctx, user, resourceID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resource statistics")
		return
	}

	responseHandler.JSONResponse(GetResourceStatisticsResponse{
		Views:         statistics.Views,
		Downloads:     statistics.Downloads,
		Favorites:     statistics.Favorites,
		RatingAverage: statistics.RatingAverage,
		RatingCount:   statistics.RatingCount,
	}, http.StatusOK)
}
