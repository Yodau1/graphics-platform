package resources_transport_http

import (
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type GetArchivedResourcesResponse []ResourceDTOResponse

// GetArchivedResources возвращает архив в том же JSON-формате, что список ресурсов.
func (h *ResourcesHTTPHandler) GetArchivedResources(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	rw.Header().Set("Cache-Control", "no-store")

	// Читаем пользователя, которого middleware уже определила по cookie.
	user, ok := core_http_middleware.AuthenticatedUserFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "authenticated user required")
		return
	}

	resources, err := h.resourcesService.GetArchivedResources(ctx, user)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get archived resources")
		return
	}

	response := GetArchivedResourcesResponse(resourceDTOsFromDomains(resources))
	responseHandler.JSONResponse(response, http.StatusOK)
}
