package domain

// Resource уже содержит основные поля карточки.
// Новая структура собирает данные, которые нужны именно для её публичного показа
type PublishedResource struct {
	Resource      Resource
	AuthorName    string
	CategoryName  string
	Tags          []string
	Files         []ResourceFile
	RatingAverage *float64
	RatingCount   int64
}
