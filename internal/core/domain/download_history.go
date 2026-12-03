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
}

func NewDownloadHistoryEntry(
	id uuid.UUID,
	resourceID uuid.UUID,
	resourceTitle string,
	originalName string,
	issuedAt time.Time,
) DownloadHistoryEntry {
	return DownloadHistoryEntry{
		ID:            id,
		ResourceID:    resourceID,
		ResourceTitle: resourceTitle,
		OriginalName:  originalName,
		IssuedAt:      issuedAt,
	}
}
