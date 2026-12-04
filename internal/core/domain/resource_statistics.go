package domain

type ResourceStatistics struct {
	Views         int64
	Downloads     int64
	Favorites     int64
	RatingAverage *float64
	RatingCount   int64
}
