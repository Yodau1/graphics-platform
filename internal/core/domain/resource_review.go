package domain

import "time"

type ResourceReview struct {
	ReviewedVersion int64
	Decision        string
	Comment         string
	CreatedAt       time.Time
}
