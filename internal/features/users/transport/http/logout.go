package users_transport_http

import (
	"net/http"
	"time"

	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
	core_http_session "github.com/Yodau1/graphics-platform/internal/core/transport/http/session"
)

// Logout отзывает сессию, указанную в cookie.
func (h *UsersHTTPHandler) Logout(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	// Cookie читает токен сессии из входящего запроса
	cookie, err := r.Cookie(core_http_session.CookieName)
	if err == nil && cookie.Value != "" {
		// Logout хеширует токен и удаляет запись сессии в postgres
		if err := h.usersService.Logout(ctx, cookie.Value); err != nil {
			responseHandler.ErrorResponse(err, "failed to sign out")
			return
		}
	}

	// Unix(0, 0) возвращает дату в прошлом. Используем те же имя и Path, что при входе
	expiredCookie := core_http_session.NewCookie("", time.Unix(0, 0), h.sessionCookieSecure)

	// Отрицательный MaxAge удаляет cookie
	expiredCookie.MaxAge = -1

	http.SetCookie(rw, expiredCookie)
	responseHandler.NoContentResponse()
}
