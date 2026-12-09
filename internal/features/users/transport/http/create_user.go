package users_transport_http

import (
	"errors"
	"net/http"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
	"github.com/go-playground/validator/v10"
)

type CreateUserRequest struct {
	Name     string `json:"name"     validate:"required,min=3,max=100"`
	Email    string `json:"email"    validate:"required,max=254,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type CreateUserResponse UserDTOResponse

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	r.Body = http.MaxBytesReader(rw, r.Body, 16*1024)

	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, registrationErrorMessage(err))
		return
	}

	userDomain, err := h.usersService.CreateUser(
		ctx,
		request.Name,
		request.Email,
		request.Password,
	)
	if err != nil {
		responseHandler.ErrorResponse(err, registrationErrorMessage(err))
		return
	}

	response := CreateUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JSONResponse(response, http.StatusCreated)
}

func registrationErrorMessage(err error) string {
	switch {
	case errors.Is(err, core_errors.ErrConflict):
		return "Аккаунт с таким email уже существует."
	case errors.Is(err, core_errors.ErrPasswordTooLong):
		return "Пароль слишком длинный. Сократите его."
	}

	var fields validator.ValidationErrors
	if errors.As(err, &fields) && len(fields) > 0 {
		switch fields[0].Field() {
		case "Name":
			return "Имя должно содержать от 3 до 100 символов."
		case "Email":
			return "Введите корректный адрес электронной почты."
		case "Password":
			return "Пароль должен содержать не менее 8 символов."
		}
	}

	return "Проверьте данные формы регистрации."
}
