package resources_transport_http

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	core_logger "github.com/Yodau1/graphics-platform/internal/core/logger"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_response "github.com/Yodau1/graphics-platform/internal/core/transport/http/response"
)

type DownloadHistoryEntryDTO struct {
	ID            uuid.UUID `json:"id"`
	ResourceID    uuid.UUID `json:"resource_id"`
	ResourceTitle string    `json:"resource_title"`
	OriginalName  string    `json:"original_name"`
	IssuedAt      time.Time `json:"issued_at"`
}

type DownloadHistoryResponse []DownloadHistoryEntryDTO

// GetDownloadHistory возвращает историю скачиваний текущего пользователя
func (h *ResourcesHTTPHandler) GetDownloadHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	w.Header().Set("Cache-Control", "no-store")

	user, ok := core_http_middleware.AuthenticatedUserFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUnauthorized, "authenticated user required")
		return
	}

	history, err := h.resourcesService.GetDownloadHistory(ctx, user)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get download history")
		return
	}

	response := make(DownloadHistoryResponse, len(history))
	for i, entry := range history {
		response[i] = DownloadHistoryEntryDTO{
			ID:            entry.ID,
			ResourceID:    entry.ResourceID,
			ResourceTitle: entry.ResourceTitle,
			OriginalName:  entry.OriginalName,
			IssuedAt:      entry.IssuedAt,
		}
	}

	responseHandler.JSONResponse(response, http.StatusOK)
}
