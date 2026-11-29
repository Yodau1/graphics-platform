package resources_transport_http

import (
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

func (h *ResourcesHTTPHandler) GetResourcePreview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	//Проверяем авторизацию пользователя, которого уже определила middleware по session_token
	//AuthenticatedUserFromContext — это передача результата проверки из middleware в обработчик
	user, ok := core_http_middleware.AuthenticatedUserFromContext(ctx)
	//ok - указывает на то, удалось ли из контекста достать значение типа domain.User
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "authenticated user required")
		return
	}
	resourceID, err := core_http_request.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resourceID path value")
		return
	}
	fileID, err := core_http_request.GetUUIDPathValue(r, "fileId")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get fileID path value")
		return
	}

	file, content, err := h.resourcesService.GetResourcePreview(ctx, user, resourceID, fileID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get resource preview'")
		return
	}

	serveResourcePreview(w, r, responseHandler, file, content)

}
