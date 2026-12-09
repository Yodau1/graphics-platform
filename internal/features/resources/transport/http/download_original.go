package resources_transport_http

import (
	"io"
	"mime"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_request "github.com/Yodau1/graphics-platform/internal/core/transport/http/request"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

func (h *ResourcesHTTPHandler) DownloadOriginal(w http.ResponseWriter, r *http.Request) {
	h.downloadOriginal(w, r, true)
}

func (h *ResourcesHTTPHandler) DownloadPrivateOriginal(w http.ResponseWriter, r *http.Request) {
	h.downloadOriginal(w, r, false)
}

// DownloadOriginal отдаёт оригинал авторизованному пользователю
func (h *ResourcesHTTPHandler) downloadOriginal(w http.ResponseWriter, r *http.Request, publishedOnly bool) {
	// В Go маршрут GET также совпадает с HEAD. HEAD запрашивает только
	// заголовки, поэтому завершаем его до регистрации выдачи.
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	user, ok := core_http_middleware.AuthenticatedUserFromContext(ctx)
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

	// Сервис проверяет доступность, открывает файл и записывает начало выдачи.
	file, content, err := h.resourcesService.DownloadOriginal(ctx, user, resourceID, fileID, publishedOnly)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to download original")
		return
	}
	defer content.Close()

	// FormatMediaType оформляет имя для HTTP-заголовка, включая пробелы
	// и кириллицу. attachment предлагает браузеру скачать файл
	disposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": file.OriginalName,
	})

	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Type", "application/octet-stream")

	// FormatInt преобразует размер файла в строку для Content-Length
	w.Header().Set("Content-Length", strconv.FormatInt(file.SizeBytes, 10))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	w.WriteHeader(http.StatusOK)

	// Copy передаёт файл частями, поэтому не нужно загружать его целиком в память
	if _, err := io.Copy(w, content); err != nil {
		log.Error("write original download", zap.Error(err))
	}
}
