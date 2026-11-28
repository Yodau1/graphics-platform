package users_transport_http

import (
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

// DTO для ответа
type BecomeAuthorResponse UserDTOResponse

func (h *UsersHTTPHandler) BecomeAuthor(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	user, ok := core_http_middleware.AuthenticatedUserFromContext(ctx)
	if !ok {
		// ErrorResponse отправит 401, если в контексте нет пользователя.
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "authenticated user required")
		return
	}

	userDomain, err := h.usersService.BecomeAuthor(ctx, user.ID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to become an author")
		return
	}

	response := BecomeAuthorResponse(userDTOFromDomain(userDomain))
	responseHandler.JSONResponse(response, http.StatusOK)

}
