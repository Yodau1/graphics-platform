package domain

import (
	"time"

	"github.com/google/uuid"
)

type DownloadHistoryEntry struct {
	ID            uuid.UUID
	ResourceID    uuid.UUID
	ResourceTitle string
	OriginalName  string
	IssuedAt      time.Time
	Available     bool
}

func NewDownloadHistoryEntry(
	id uuid.UUID,
	resourceID uuid.UUID,
	resourceTitle string,
	originalName string,
	issuedAt time.Time,
	available bool,
) DownloadHistoryEntry {
	return DownloadHistoryEntry{
		ID:            id,
		ResourceID:    resourceID,
		ResourceTitle: resourceTitle,
		OriginalName:  originalName,
		IssuedAt:      issuedAt,
		Available:     available,
	}
}
