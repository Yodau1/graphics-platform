package tags_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type CreateTagRequest struct {
	Name string `json:"name" validate:"required"`
}

type CreateTagResponse TagDTOResponse

func (h *TagsHTTPHandler) CreateTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	var request CreateTagRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode tag request")
		return
	}

	tag, err := h.tagsService.CreateTag(ctx, request.Name)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create tag")
		return
	}

	response := CreateTagResponse(tagDTOFromDomain(tag))
	responseHandler.JSONResponse(response, http.StatusCreated)
}
