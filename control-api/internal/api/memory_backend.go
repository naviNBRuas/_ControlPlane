package api

import (
	"context"
	"fmt"
	"sync"
)

// MemoryBackend is a thread-safe in-memory implementation of ResourceBackend.
type MemoryBackend struct {
	mu   sync.RWMutex
	data map[string]map[string]map[string]any // kind -> name -> resource
}

// NewMemoryBackend creates a new MemoryBackend.
func NewMemoryBackend() *MemoryBackend {
	return &MemoryBackend{
		data: make(map[string]map[string]map[string]any),
	}
}

// Get retrieves a resource by kind and name.
func (m *MemoryBackend) Get(_ context.Context, kind, name string) (map[string]any, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.data[kind] == nil {
		return nil, fmt.Errorf("resource not found")
	}
	r, ok := m.data[kind][name]
	if !ok {
		return nil, fmt.Errorf("resource not found")
	}
	// Return a copy to avoid race conditions if the caller modifies it
	return copyMap(r), nil
}

// Create stores a new resource.
func (m *MemoryBackend) Create(_ context.Context, kind string, spec map[string]any) (map[string]any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.data[kind] == nil {
		m.data[kind] = make(map[string]map[string]any)
	}
	name, ok := spec["name"].(string)
	if !ok {
		return nil, fmt.Errorf("name is required in spec")
	}
	if _, exists := m.data[kind][name]; exists {
		return nil, fmt.Errorf("resource conflict")
	}

	// Create internal representation
	res := map[string]any{
		"kind":       kind,
		"name":       name,
		"spec":       spec["spec"],
		"generation": 1,
	}
	m.data[kind][name] = res

	return copyMap(res), nil
}

// Update modifies an existing resource.
func (m *MemoryBackend) Update(_ context.Context, kind, name string, spec map[string]any) (map[string]any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.data[kind] == nil {
		return nil, fmt.Errorf("resource not found")
	}
	r, ok := m.data[kind][name]
	if !ok {
		return nil, fmt.Errorf("resource not found")
	}

	// Update fields
	r["spec"] = spec
	r["generation"] = r["generation"].(int) + 1
	m.data[kind][name] = r

	return copyMap(r), nil
}

// Delete removes a resource.
func (m *MemoryBackend) Delete(_ context.Context, kind, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.data[kind] == nil {
		return fmt.Errorf("resource not found")
	}
	if _, ok := m.data[kind][name]; !ok {
		return fmt.Errorf("resource not found")
	}
	delete(m.data[kind], name)
	return nil
}

// List returns all resources of a kind.
func (m *MemoryBackend) List(_ context.Context, kind string) ([]map[string]any, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out []map[string]any
	if m.data[kind] == nil {
		return out, nil
	}
	for _, r := range m.data[kind] {
		out = append(out, copyMap(r))
	}
	return out, nil
}

func copyMap(m map[string]any) map[string]any {
	out := make(map[string]any)
	for k, v := range m {
		if subMap, ok := v.(map[string]any); ok {
			out[k] = copyMap(subMap)
		} else {
			out[k] = v
		}
	}
	return out
}
