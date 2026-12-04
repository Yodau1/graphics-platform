package tags_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

func (h *TagsHTTPHandler) DeleteTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	// Читаем {id} из маршрута и проверяем формат UUID.
	tagID, err := core_http_request.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tag ID")
		return
	}

	if err := h.tagsService.DeleteTag(ctx, tagID); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete tag")
		return
	}

	// Успешное удаление возвращает 204 с пустым телом.
	responseHandler.NoContentResponse()
}
