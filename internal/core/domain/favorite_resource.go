package domain

import "github.com/google/uuid"

type FavoriteResource struct {
	ID        uuid.UUID
	Title     string
	Available bool
}
