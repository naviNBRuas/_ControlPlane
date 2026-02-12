package storage

import (
	"context"
	"sync"

	"controlplane/resource-controller/pkg/resource"
)

// MemoryStore is an in-memory store for testing/demo purposes.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]map[string]*resource.Resource // kind -> name -> resource
}

// NewMemoryStore constructs an empty memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]map[string]*resource.Resource)}
}

func (m *MemoryStore) Get(ctx context.Context, kind, name string) (*resource.Resource, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.data[kind] == nil {
		return nil, ErrNotFound
	}
	r, ok := m.data[kind][name]
	if !ok {
		return nil, ErrNotFound
	}
	return r.Clone()
}

func (m *MemoryStore) Create(ctx context.Context, r *resource.Resource) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data[r.Kind] == nil {
		m.data[r.Kind] = make(map[string]*resource.Resource)
	}
	if _, exists := m.data[r.Kind][r.Name]; exists {
		return ErrConflict
	}
	clone, err := r.Clone()
	if err != nil {
		return err
	}
	m.data[r.Kind][r.Name] = clone
	return nil
}

func (m *MemoryStore) Update(ctx context.Context, r *resource.Resource) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data[r.Kind] == nil {
		return ErrNotFound
	}
	existing, ok := m.data[r.Kind][r.Name]
	if !ok {
		return ErrNotFound
	}
	if existing.Generation != r.Generation {
		return ErrConflict
	}
	clone, err := r.Clone()
	if err != nil {
		return err
	}
	clone.Generation++
	m.data[r.Kind][r.Name] = clone
	return nil
}

func (m *MemoryStore) Delete(ctx context.Context, kind, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data[kind] == nil {
		return ErrNotFound
	}
	if _, ok := m.data[kind][name]; !ok {
		return ErrNotFound
	}
	delete(m.data[kind], name)
	return nil
}

func (m *MemoryStore) List(ctx context.Context, kind string) ([]*resource.Resource, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.data[kind] == nil {
		return nil, nil
	}
	var out []*resource.Resource
	for _, r := range m.data[kind] {
		clone, err := r.Clone()
		if err != nil {
			return nil, err
		}
		out = append(out, clone)
	}
	return out, nil
}
