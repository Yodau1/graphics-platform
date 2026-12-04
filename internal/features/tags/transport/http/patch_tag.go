package tags_transport_http

import (
	"net/http"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
	core_http_types "github.com/Yodau1/graphics-platform/internal/core/transport/http/types"
)

type PatchTagRequest struct {
	Name core_http_types.Nullable[string] `json:"name" swaggertype:"string"`
}

func (r *PatchTagRequest) Validate() error {
	patch := tagPatchFromRequest(*r)
	return patch.Validate()
}

type PatchTagResponse TagDTOResponse

func (h *TagsHTTPHandler) PatchTag(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	tagID, err := core_http_request.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get tag ID")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)

	var request PatchTagRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate tag patch")
		return
	}

	tag, err := h.tagsService.PatchTag(ctx, tagID, tagPatchFromRequest(request))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch tag")
		return
	}

	response := PatchTagResponse(tagDTOFromDomain(tag))
	responseHandler.JSONResponse(response, http.StatusOK)
}

func tagPatchFromRequest(request PatchTagRequest) domain.TagPatch {
	return domain.NewTagPatch(request.Name.ToDomain())
}
