package resource

import (
	"encoding/json"
	"errors"
	"time"
)

// Resource represents a controlled entity with metadata and spec/status.
type Resource struct {
	Kind       string         `json:"kind"`
	Name       string         `json:"name"`
	Generation int            `json:"generation"`
	Spec       map[string]any `json:"spec"`
	Status     map[string]any `json:"status,omitempty"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
}

// Validate checks that the resource has minimal required fields.
func (r *Resource) Validate() error {
	if r.Kind == "" {
		return errors.New("resource missing kind")
	}
	if r.Name == "" {
		return errors.New("resource missing name")
	}
	return nil
}

// Clone creates a deep copy of the resource.
func (r *Resource) Clone() (*Resource, error) {
	data, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	var clone Resource
	if err := json.Unmarshal(data, &clone); err != nil {
		return nil, err
	}
	return &clone, nil
}
