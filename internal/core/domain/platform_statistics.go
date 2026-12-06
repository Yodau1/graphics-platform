package domain

// PlatformStatistics содержит общие счётчики по карточкам платформы.
type PlatformStatistics struct {
	ResourcesTotal     int64
	ResourcesPublished int64
	Views              int64
	Downloads          int64
	Favorites          int64
}
