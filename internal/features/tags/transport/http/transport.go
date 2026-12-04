package tags_transport_http

import (
	"context"
	"net/http"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_http_middleware "github.com/Yodau1/graphics-platform/internal/core/transport/http/middleware"
	core_http_server "github.com/Yodau1/graphics-platform/internal/core/transport/http/server"
	"github.com/google/uuid"
)

type TagsService interface {
	GetTags(
		ctx context.Context,
	) ([]domain.Tag, error)
	CreateTag(
		ctx context.Context,
		name string,
	) (domain.Tag, error)
	PatchTag(
		ctx context.Context,
		id uuid.UUID,
		patch domain.TagPatch,
	) (domain.Tag, error)
	DeleteTag(
		ctx context.Context,
		id uuid.UUID,
	) error
}

type TagsHTTPHandler struct {
	tagsService          TagsService
	requireAuthenticated core_http_middleware.Middleware
}

func NewTagsHTTPHandler(
	tagsService TagsService,
	requireAuthenticated core_http_middleware.Middleware,
) *TagsHTTPHandler {
	return &TagsHTTPHandler{
		tagsService:          tagsService,
		requireAuthenticated: requireAuthenticated,
	}
}

func (h *TagsHTTPHandler) Routes() []core_http_server.Route {
	adminMiddleware := []core_http_middleware.Middleware{
		h.requireAuthenticated,
		core_http_middleware.RequireAdmin(),
	}

	return []core_http_server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/tags",
			Handler: h.GetTags,
		},
		{
			Method:     http.MethodPost,
			Path:       "/tags",
			Handler:    h.CreateTag,
			Middleware: adminMiddleware,
		},
		{
			Method:     http.MethodPatch,
			Path:       "/tags/{id}",
			Handler:    h.PatchTag,
			Middleware: adminMiddleware,
		},
		{
			Method:     http.MethodDelete,
			Path:       "/tags/{id}",
			Handler:    h.DeleteTag,
			Middleware: adminMiddleware,
		},
	}
}
