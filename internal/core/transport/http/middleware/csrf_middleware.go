package core_http_middleware

import (
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

func ProtectCrossOriginRequests() Middleware {
	//Создаем объект защиты
	protection := http.NewCrossOriginProtection()

	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log := core_logger.FromContext(r.Context())
		//Связываем responseHandler с w текущего запроса, чтобы дать подходящий ответ при отказе после проверки
		responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

		responseHandler.ErrorResponse(core_errors.ErrForbidden, "cross-origin request rejected")
	}))

	// Handler оборачивает следующий обработчик и вызывает его только после успешной проверки
	return protection.Handler
}
