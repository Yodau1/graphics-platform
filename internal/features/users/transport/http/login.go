package users_transport_http

import (
	"net/http"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
	core_http_session "github.com/Yodau1/graphics-platform/internal/core/transport/http/session"
)

// структура для входящего http запроса
type LoginRequest struct {
	Email    string `json:"email" validate:"required,max=254"`
	Password string `json:"password" validate:"required"`
}

func (h *UsersHTTPHandler) Login(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	r.Body = http.MaxBytesReader(rw, r.Body, 16*1024)

	var request LoginRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	token, expiresAt, err := h.usersService.Login(ctx, request.Email, request.Password)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to sign in")
		return
	}

	//Запрещаем кэширование ответа, т.к он содержит токен доступа
	rw.Header().Set("Cache-Control", "no-store")

	// NewCookie собирает cookie, а SetCookie добавляет заголовок Set-Cookie в ответ.
	http.SetCookie(rw, core_http_session.NewCookie(token, expiresAt, h.sessionCookieSecure))

	// NoContentResponse отправляет 204 без тела. Заголовок Set-Cookie уже установлен.
	responseHandler.NoContentResponse()

}
