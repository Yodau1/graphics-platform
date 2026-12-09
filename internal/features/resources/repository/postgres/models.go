package resources_postgres_repository

import (
	"time"

	"github.com/google/uuid"

	"github.com/Yodau1/graphics-platform/internal/core/domain"
	core_postgres_pool "github.com/Yodau1/graphics-platform/internal/core/repository/postgres/pool"
)

type ResourceModel struct {
	ID          uuid.UUID
	Version     int64
	AuthorID    uuid.UUID
	CategoryID  uuid.UUID
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}

func (m *ResourceModel) Scan(row core_postgres_pool.Row, dest ...any) error {
	destinations := []any{
		&m.ID,
		&m.Version,
		&m.AuthorID,
		&m.CategoryID,
		&m.Title,
		&m.Description,
		&m.Status,
		&m.CreatedAt,
		&m.UpdatedAt,
	}

	return row.Scan(append(destinations, dest...)...)
}

func modelToDomain(model ResourceModel) domain.Resource {
	return domain.NewResource(
		model.ID,
		model.Version,
		model.AuthorID,
		model.CategoryID,
		model.Title,
		model.Description,
		domain.ResourceStatus(model.Status),
		model.CreatedAt,
		model.UpdatedAt,
	)
}

type resourceHistoryModel struct {
	ID              uuid.UUID
	Action          string
	ActorID         uuid.UUID
	ActorName       string
	ReviewedVersion *int64
	Comment         string
	CreatedAt       time.Time
}

func (m *resourceHistoryModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.ID,
		&m.Action,
		&m.ActorID,
		&m.ActorName,
		&m.ReviewedVersion,
		&m.Comment,
		&m.CreatedAt,
	)
}

func resourceHistoryModelToDomain(model resourceHistoryModel) domain.ResourceHistory {
	return domain.NewResourceHistory(
		model.ID,
		model.Action,
		model.ActorID,
		model.ActorName,
		model.ReviewedVersion,
		model.Comment,
		model.CreatedAt,
	)
}

type catalogResourceModel struct {
	ResourceModel
	CoverFileID *uuid.UUID
}

func (m *catalogResourceModel) Scan(row core_postgres_pool.Row) error {
	return m.ResourceModel.Scan(row, &m.CoverFileID)
}

func catalogResourceModelToDomain(model catalogResourceModel) domain.CatalogResource {
	return domain.NewCatalogResource(modelToDomain(model.ResourceModel), model.CoverFileID)
}

type resourceFileModel struct {
	ID           uuid.UUID
	ResourceID   uuid.UUID
	Kind         string
	StorageKey   string
	OriginalName string
	Format       string
	SizeBytes    int64
	CreatedAt    time.Time
}

func (m *resourceFileModel) Scan(row core_postgres_pool.Row, extra ...any) error {
	destinations := []any{
		&m.ID,
		&m.ResourceID,
		&m.Kind,
		&m.OriginalName,
		&m.Format,
		&m.SizeBytes,
		&m.CreatedAt,
	}

	return row.Scan(append(destinations, extra...)...)
}

// Чтение ключа, который необходим для открытия файла
func (m *resourceFileModel) ScanStored(row core_postgres_pool.Row) error {
	return m.Scan(row, &m.StorageKey)
}

func resourceFileModelToDomain(model resourceFileModel) domain.ResourceFile {
	return domain.NewResourceFile(
		model.ID,
		model.ResourceID,
		domain.ResourceFileKind(model.Kind),
		model.StorageKey,
		model.OriginalName,
		model.Format,
		model.SizeBytes,
		model.CreatedAt,
	)
}

type publishedResourceModel struct {
	ResourceModel
	AuthorName    string
	CategoryName  string
	Tags          []string
	RatingAverage *float64
	RatingCount   int64
}

func (m *publishedResourceModel) Scan(row core_postgres_pool.Row) error {
	return m.ResourceModel.Scan(
		row,
		&m.AuthorName,
		&m.CategoryName,
		&m.Tags,
		&m.RatingAverage,
		&m.RatingCount,
	)
}

func publishedResourceModelToDomain(model publishedResourceModel) domain.PublishedResource {
	return domain.PublishedResource{
		Resource:      modelToDomain(model.ResourceModel),
		AuthorName:    model.AuthorName,
		CategoryName:  model.CategoryName,
		Tags:          model.Tags,
		RatingAverage: model.RatingAverage,
		RatingCount:   model.RatingCount,
	}
}

type downloadHistoryModel struct {
	ID            uuid.UUID
	ResourceID    uuid.UUID
	ResourceTitle string
	OriginalName  string
	IssuedAt      time.Time
	Available     bool
}

func (m *downloadHistoryModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.ID,
		&m.ResourceID,
		&m.ResourceTitle,
		&m.OriginalName,
		&m.IssuedAt,
		&m.Available,
	)
}

func downloadHistoryModelToDomain(model downloadHistoryModel) domain.DownloadHistoryEntry {
	return domain.NewDownloadHistoryEntry(
		model.ID,
		model.ResourceID,
		model.ResourceTitle,
		model.OriginalName,
		model.IssuedAt,
		model.Available,
	)
}

type resourceReviewModel struct {
	ReviewedVersion int64
	Decision        string
	Comment         string
	CreatedAt       time.Time
}

func (m *resourceReviewModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.ReviewedVersion,
		&m.Decision,
		&m.Comment,
		&m.CreatedAt,
	)
}

func resourceReviewModelToDomain(model resourceReviewModel) domain.ResourceReview {
	return domain.ResourceReview{
		ReviewedVersion: model.ReviewedVersion,
		Decision:        model.Decision,
		Comment:         model.Comment,
		CreatedAt:       model.CreatedAt,
	}
}

type resourceStatisticsModel struct {
	Views         int64
	Downloads     int64
	Favorites     int64
	RatingAverage *float64
	RatingCount   int64
}

func (m *resourceStatisticsModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.Views,
		&m.Downloads,
		&m.Favorites,
		&m.RatingAverage,
		&m.RatingCount,
	)
}

func resourceStatisticsModelToDomain(model resourceStatisticsModel) domain.ResourceStatistics {
	return domain.ResourceStatistics{
		Views:         model.Views,
		Downloads:     model.Downloads,
		Favorites:     model.Favorites,
		RatingAverage: model.RatingAverage,
		RatingCount:   model.RatingCount,
	}
}

type platformStatisticsModel struct {
	ResourcesTotal     int64
	ResourcesPublished int64
	Views              int64
	Downloads          int64
	Favorites          int64
}

func (m *platformStatisticsModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.ResourcesTotal,
		&m.ResourcesPublished,
		&m.Views,
		&m.Downloads,
		&m.Favorites,
	)
}

func platformStatisticsModelToDomain(model platformStatisticsModel) domain.PlatformStatistics {
	return domain.PlatformStatistics{
		ResourcesTotal:     model.ResourcesTotal,
		ResourcesPublished: model.ResourcesPublished,
		Views:              model.Views,
		Downloads:          model.Downloads,
		Favorites:          model.Favorites,
	}
}

type favoriteResourceModel struct {
	ID        uuid.UUID
	Title     string
	Available bool
}

func (m *favoriteResourceModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(&m.ID, &m.Title, &m.Available)
}

func favoriteResourceModelToDomain(model favoriteResourceModel) domain.FavoriteResource {
	return domain.FavoriteResource{
		ID:        model.ID,
		Title:     model.Title,
		Available: model.Available,
	}
}

type resourceRatingModel struct {
	Score *int16
}

func (m *resourceRatingModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(&m.Score)
}
