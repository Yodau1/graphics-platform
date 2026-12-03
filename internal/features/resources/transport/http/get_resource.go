package resources_transport_http

import (
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
	"github.com/google/uuid"
)

type GetResourceResponse struct {
	ResourceDTOResponse
	TagIDs []uuid.UUID `json:"tag_ids"`
}

func (h *ResourcesHTTPHandler) GetResource(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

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

	resource, err := h.resourcesService.GetResource(ctx, user, resourceID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resource")
		return
	}

	response := GetResourceResponse{
		ResourceDTOResponse: resourceDTOFromDomain(resource),
		TagIDs:              resource.TagIDs,
	}
	responseHandler.JSONResponse(response, http.StatusOK)
}
