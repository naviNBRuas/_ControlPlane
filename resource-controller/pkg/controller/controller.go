package controller

import (
	"context"
	"errors"
	"fmt"
	"time"

	"controlplane/resource-controller/pkg/resource"
	"controlplane/resource-controller/pkg/storage"
)

// ResourceController manages CRUD for resources with validation and policy hooks.
type ResourceController struct {
	store      storage.Store
	validators map[string]Validator
	hooks      []Hook
}

// Validator validates resource spec before create/update.
type Validator func(r *resource.Resource) error

// Hook provides extension points (e.g., audit, policy check).
type Hook interface {
	// OnCreate is invoked before persisting a new resource.
	OnCreate(ctx context.Context, r *resource.Resource) error
	// OnUpdate is invoked before updating an existing resource.
	OnUpdate(ctx context.Context, old, new *resource.Resource) error
	// OnDelete is invoked before deleting a resource.
	OnDelete(ctx context.Context, r *resource.Resource) error
}

// NewResourceController constructs a controller.
func NewResourceController(store storage.Store) *ResourceController {
	return &ResourceController{
		store:      store,
		validators: make(map[string]Validator),
	}
}

// RegisterValidator registers a validator for a resource kind.
func (rc *ResourceController) RegisterValidator(kind string, v Validator) {
	rc.validators[kind] = v
}

// AddHook registers a hook invoked on lifecycle events.
func (rc *ResourceController) AddHook(h Hook) {
	rc.hooks = append(rc.hooks, h)
}

// Create validates and persists a new resource.
func (rc *ResourceController) Create(ctx context.Context, r *resource.Resource) error {
	if err := r.Validate(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}

	if v, ok := rc.validators[r.Kind]; ok {
		if err := v(r); err != nil {
			return fmt.Errorf("kind validator: %w", err)
		}
	}

	for _, h := range rc.hooks {
		if err := h.OnCreate(ctx, r); err != nil {
			return fmt.Errorf("hook oncreate: %w", err)
		}
	}

	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now
	r.Generation = 1

	if err := rc.store.Create(ctx, r); err != nil {
		return fmt.Errorf("store create: %w", err)
	}

	return nil
}

// Get retrieves a resource.
func (rc *ResourceController) Get(ctx context.Context, kind, name string) (*resource.Resource, error) {
	return rc.store.Get(ctx, kind, name)
}

// Update validates and updates an existing resource.
func (rc *ResourceController) Update(ctx context.Context, r *resource.Resource) error {
	if err := r.Validate(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}

	old, err := rc.store.Get(ctx, r.Kind, r.Name)
	if err != nil {
		return fmt.Errorf("fetch existing: %w", err)
	}

	// Enforce optimistic concurrency: if caller provided a generation and it differs, conflict.
	if r.Generation != 0 && r.Generation != old.Generation {
		return storage.ErrConflict
	}
	// Preserve server-managed fields.
	r.Generation = old.Generation
	r.CreatedAt = old.CreatedAt

	if v, ok := rc.validators[r.Kind]; ok {
		if err := v(r); err != nil {
			return fmt.Errorf("kind validator: %w", err)
		}
	}

	for _, h := range rc.hooks {
		if err := h.OnUpdate(ctx, old, r); err != nil {
			return fmt.Errorf("hook onupdate: %w", err)
		}
	}

	r.UpdatedAt = time.Now()

	if err := rc.store.Update(ctx, r); err != nil {
		return fmt.Errorf("store update: %w", err)
	}

	return nil
}

// Delete removes a resource.
func (rc *ResourceController) Delete(ctx context.Context, kind, name string) error {
	existing, err := rc.store.Get(ctx, kind, name)
	if err != nil {
		return fmt.Errorf("fetch existing: %w", err)
	}

	for _, h := range rc.hooks {
		if err := h.OnDelete(ctx, existing); err != nil {
			return fmt.Errorf("hook ondelete: %w", err)
		}
	}

	if err := rc.store.Delete(ctx, kind, name); err != nil {
		return fmt.Errorf("store delete: %w", err)
	}

	return nil
}

// List retrieves all resources of a kind.
func (rc *ResourceController) List(ctx context.Context, kind string) ([]*resource.Resource, error) {
	return rc.store.List(ctx, kind)
}

// ErrValidation is returned when validation fails.
var ErrValidation = errors.New("validation error")
