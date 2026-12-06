package domain

import "github.com/google/uuid"

type CatalogResource struct {
	Resource    Resource
	CoverFileID *uuid.UUID
}

func NewCatalogResource(resource Resource, coverFileID *uuid.UUID) CatalogResource {
	return CatalogResource{
		Resource:    resource,
		CoverFileID: coverFileID,
	}
}
