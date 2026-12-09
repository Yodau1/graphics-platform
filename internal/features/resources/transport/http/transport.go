package resources_transport_http

import (
	"context"
	"io"
	"net/http"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_server "github.com/Yodau1/graphics-platform/internal/core/transport/http/server"
)

type ResourcesService interface {
	CreateResource(
		ctx context.Context,
		user domain.User,
		categoryID uuid.UUID,
		title string,
		description string,
		tagIDs []uuid.UUID,
	) (domain.Resource, error)
	GetResource(
		ctx context.Context,
		user domain.User,
		id uuid.UUID,
	) (domain.Resource, error)
	GetResources(
		ctx context.Context,
		user domain.User,
	) ([]domain.Resource, error)
	PatchResource(
		ctx context.Context,
		user domain.User,
		id uuid.UUID,
		patch domain.ResourcePatch,
	) (domain.Resource, error)
	DeleteResource(
		ctx context.Context,
		user domain.User,
		id uuid.UUID,
	) error
	UploadResourceFile(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
		kind domain.ResourceFileKind,
		originalName string,
		data []byte,
	) (domain.ResourceFile, error)
	GetResourceFiles(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) ([]domain.ResourceFile, error)
	DeleteResourceFile(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
		fileID uuid.UUID,
	) error
	ReplaceResourceFile(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
		fileID uuid.UUID,
		originalName string,
		data []byte,
	) (domain.ResourceFile, error)
	SubmitResource(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) (domain.Resource, error)
	GetPendingResources(
		ctx context.Context,
	) ([]domain.Resource, error)
	ReviewResource(
		ctx context.Context,
		moderator domain.User,
		resourceID uuid.UUID,
		version int64,
		decision string,
		comment string,
	) (domain.Resource, error)
	GetPublishedResources(
		ctx context.Context,
		search string,
		categoryID *uuid.UUID,
		tagID *uuid.UUID,
		format string,
		limit int,
		offset int,
	) ([]domain.CatalogResource, error)
	GetPublishedResource(
		ctx context.Context,
		id uuid.UUID,
		countView bool,
	) (domain.PublishedResource, error)
	GetPublishedPreview(
		ctx context.Context,
		resourceID uuid.UUID,
		fileID uuid.UUID,
	) (domain.ResourceFile, io.ReadSeekCloser, error)
	HideResource(
		ctx context.Context,
		moderator domain.User,
		resourceID uuid.UUID,
		version int64,
		reason string,
	) (domain.Resource, error)
	//Закрытый предпросмотр карточки
	GetResourcePreview(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
		fileID uuid.UUID,
	) (domain.ResourceFile, io.ReadSeekCloser, error)
	GetResourceReview(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) (domain.ResourceReview, error)
	GetArchivedResources(
		ctx context.Context,
		user domain.User,
	) ([]domain.Resource, error)
	GetFavoriteResources(
		ctx context.Context,
		user domain.User,
	) ([]domain.FavoriteResource, error)
	GetDownloadHistory(
		ctx context.Context,
		user domain.User,
	) ([]domain.DownloadHistoryEntry, error)
	DownloadOriginal(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
		fileID uuid.UUID,
		publishedOnly bool,
	) (domain.ResourceFile, io.ReadSeekCloser, error)
	AddFavoriteResource(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) (domain.Resource, error)
	DeleteFavoriteResource(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) error
	RateResource(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
		score int16,
	) error
	GetResourceStatistics(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) (domain.ResourceStatistics, error)
	GetPlatformStatistics(
		ctx context.Context,
	) (domain.PlatformStatistics, error)
	GetResourceHistory(
		ctx context.Context,
		resourceID uuid.UUID,
	) ([]domain.ResourceHistory, error)
	GetResourceRating(
		ctx context.Context,
		user domain.User,
		resourceID uuid.UUID,
	) (*int16, error)
	RestoreResource(
		ctx context.Context,
		user domain.User,
		id uuid.UUID,
	) error
}

type SessionAuthenticator interface {
	Authenticate(ctx context.Context, token string) (domain.User, error)
}

type ResourcesHTTPHandler struct {
	resourcesService     ResourcesService
	requireAuthenticated core_http_middleware.Middleware
}

func NewResourcesHTTPHandler(
	resourcesService ResourcesService,
	requireAuthenticated core_http_middleware.Middleware,
) *ResourcesHTTPHandler {
	return &ResourcesHTTPHandler{
		resourcesService:     resourcesService,
		requireAuthenticated: requireAuthenticated,
	}
}

func (h *ResourcesHTTPHandler) Routes() []core_http_server.Route {
	// Оба маршрута работают с закрытыми карточками и требуют сессию
	auth := []core_http_middleware.Middleware{h.requireAuthenticated}

	adminMiddleware := []core_http_middleware.Middleware{
		//Определяем пользователя и кладем его в контекст запроса
		h.requireAuthenticated,
		//Проверяем роль админа у пользователя
		core_http_middleware.RequireAdmin(),
	}

	return []core_http_server.Route{
		{
			Method:     http.MethodPost,
			Path:       "/resources",
			Handler:    h.CreateResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/{id}",
			Handler:    h.GetResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources",
			Handler:    h.GetResources,
			Middleware: auth,
		},
		{
			Method:     http.MethodPatch,
			Path:       "/resources/{id}",
			Handler:    h.PatchResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodDelete,
			Path:       "/resources/{id}",
			Handler:    h.DeleteResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodPost,
			Path:       "/resources/{id}/files",
			Handler:    h.UploadResourceFile,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/{id}/files",
			Handler:    h.GetResourceFiles,
			Middleware: auth,
		},
		{
			Method:     http.MethodDelete,
			Path:       "/resources/{id}/files/{fileId}",
			Handler:    h.DeleteResourceFile,
			Middleware: auth,
		},
		{
			Method:     http.MethodPut,
			Path:       "/resources/{id}/files/{fileId}",
			Handler:    h.ReplaceResourceFile,
			Middleware: auth,
		},
		{
			Method:     http.MethodPost,
			Path:       "/resources/{id}/submit",
			Handler:    h.SubmitResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/moderation/resources",
			Handler:    h.GetPendingResources,
			Middleware: adminMiddleware,
		},
		{
			Method:     http.MethodPost,
			Path:       "/moderation/resources/{id}/review",
			Handler:    h.ReviewResource,
			Middleware: adminMiddleware,
		},
		{
			Method:  http.MethodGet,
			Path:    "/catalog/resources",
			Handler: h.GetPublishedResources,
		},
		{
			Method:  http.MethodGet,
			Path:    "/catalog/resources/{id}",
			Handler: h.GetPublishedResource,
		},
		{
			Method:  http.MethodGet,
			Path:    "/catalog/resources/{id}/previews/{fileId}",
			Handler: h.GetPublishedPreview,
		},
		{
			Method:     http.MethodPost,
			Path:       "/moderation/resources/{id}/hide",
			Handler:    h.HideResource,
			Middleware: adminMiddleware,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/{id}/previews/{fileId}",
			Handler:    h.GetResourcePreview,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/{id}/review",
			Handler:    h.GetResourceReview,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/archive",
			Handler:    h.GetArchivedResources,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/users/me/favorites",
			Handler:    h.GetFavoriteResources,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/users/me/downloads",
			Handler:    h.GetDownloadHistory,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/catalog/resources/{id}/files/{fileId}/download",
			Handler:    h.DownloadOriginal,
			Middleware: auth,
		},
		{
			Method:     http.MethodPost,
			Path:       "/users/me/favorites/{id}",
			Handler:    h.AddFavoriteResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodDelete,
			Path:       "/users/me/favorites/{id}",
			Handler:    h.DeleteFavoriteResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodPost,
			Path:       "/catalog/resources/{id}/rating",
			Handler:    h.RateResource,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/{id}/statistics",
			Handler:    h.GetResourceStatistics,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/admin/statistics",
			Handler:    h.GetPlatformStatistics,
			Middleware: adminMiddleware,
		},
		{
			Method:     http.MethodGet,
			Path:       "/admin/resources/{id}/history",
			Handler:    h.GetResourceHistory,
			Middleware: adminMiddleware,
		},
		{
			Method:     http.MethodGet,
			Path:       "/resources/{id}/files/{fileId}/download",
			Handler:    h.DownloadPrivateOriginal,
			Middleware: auth,
		},
		{
			Method:     http.MethodGet,
			Path:       "/catalog/resources/{id}/rating",
			Handler:    h.GetResourceRating,
			Middleware: auth,
		},
		{
			Method:     http.MethodPost,
			Path:       "/resources/{id}/restore",
			Handler:    h.RestoreResource,
			Middleware: auth,
		},
	}
}
