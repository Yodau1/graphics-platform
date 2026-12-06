package domain

import (
	"time"

	"github.com/google/uuid"
)

type ResourceHistory struct {
	ID              uuid.UUID
	Action          string
	ActorID         uuid.UUID
	ActorName       string
	ReviewedVersion *int64
	Comment         string
	CreatedAt       time.Time
}

func NewResourceHistory(
	id uuid.UUID,
	action string,
	actorID uuid.UUID,
	actorName string,
	reviewedVersion *int64,
	comment string,
	createdAt time.Time,
) ResourceHistory {
	return ResourceHistory{
		ID:              id,
		Action:          action,
		ActorID:         actorID,
		ActorName:       actorName,
		ReviewedVersion: reviewedVersion,
		Comment:         comment,
		CreatedAt:       createdAt,
	}
}
