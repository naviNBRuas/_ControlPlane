package storage

import (
	"context"
	"errors"

	"controlplane/resource-controller/pkg/resource"
)

// ErrNotFound indicates the requested resource does not exist.
var ErrNotFound = errors.New("resource not found")

// ErrConflict indicates a concurrent modification conflict.
var ErrConflict = errors.New("resource conflict")

// Store abstracts storage for resources.
type Store interface {
	// Get retrieves a resource by kind and name.
	Get(ctx context.Context, kind, name string) (*resource.Resource, error)

	// Create persists a new resource. Returns ErrConflict if name already exists.
	Create(ctx context.Context, r *resource.Resource) error

	// Update replaces an existing resource. Returns ErrConflict on generation mismatch, ErrNotFound if absent.
	Update(ctx context.Context, r *resource.Resource) error

	// Delete removes a resource. Returns ErrNotFound if absent.
	Delete(ctx context.Context, kind, name string) error

	// List returns all resources of a given kind.
	List(ctx context.Context, kind string) ([]*resource.Resource, error)
}
