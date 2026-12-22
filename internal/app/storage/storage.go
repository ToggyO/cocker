package storage

import (
	"context"

	"github.com/ToggyO/cocker/internal/domain"
)

// ContainerRepository stores and retrieves persistent container records.
//
// The interface hides the storage implementation from the domain and
// application layers.
type ContainerRepository interface {
	// Create persists a new container record.
	Create(ctx context.Context, record domain.ContainerRecord) error
	// Get returns the record identified by id.
	Get(ctx context.Context, id domain.ContainerID) (domain.ContainerRecord, error)
	// List returns all persisted container records.
	List(ctx context.Context) ([]domain.ContainerRecord, error)
	// Update replaces an existing container record.
	Update(ctx context.Context, record domain.ContainerRecord) error
	// Delete removes the record identified by id.
	Delete(ctx context.Context, id domain.ContainerID) error
}
