package tags_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type GetTagsResponse []TagDTOResponse

func (h *TagsHTTPHandler) GetTags(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	tags, err := h.tagsService.GetTags(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tags")
		return
	}

	response := GetTagsResponse(tagDTOsFromDomains(tags))
	responseHandler.JSONResponse(response, http.StatusOK)
}
