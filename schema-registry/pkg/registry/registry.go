package registry

import (
	"errors"
	"fmt"
	"sync"
)

// Schema describes a resource kind/version contract.
type Schema struct {
	Kind     string
	Version  string
	Required []string
	// Types defines the expected type for each field ("string", "int", "bool", "float64").
	// If a field is not in Types, its type is not validated.
	Types    map[string]string
	Defaults map[string]any
}

// Registry holds schemas and validates specs.
type Registry struct {
	mu      sync.RWMutex
	schemas map[string]Schema
}

// New creates a new schema registry.
func New() *Registry {
	return &Registry{schemas: make(map[string]Schema)}
}

// Register registers a schema; duplicates are rejected.
func (r *Registry) Register(s Schema) error {
	if s.Kind == "" || s.Version == "" {
		return errors.New("kind and version are required")
	}
	key := fmt.Sprintf("%s:%s", s.Kind, s.Version)

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.schemas[key]; exists {
		return fmt.Errorf("schema already registered for %s", key)
	}
	if s.Defaults == nil {
		s.Defaults = map[string]any{}
	}
	if s.Types == nil {
		s.Types = map[string]string{}
	}
	r.schemas[key] = s
	return nil
}

// CheckCompatibility ensures the new schema is backward compatible with the previous version.
// Rules (simple, conservative):
//   - Kind must match.
//   - Adding a new required field is breaking unless the field has a default.
//   - Removing required fields is allowed (non-breaking).
func (r *Registry) CheckCompatibility(kind, prevVersion, newVersion string) error {
	prevKey := fmt.Sprintf("%s:%s", kind, prevVersion)
	newKey := fmt.Sprintf("%s:%s", kind, newVersion)

	r.mu.RLock()
	defer r.mu.RUnlock()

	prev, ok := r.schemas[prevKey]
	if !ok {
		return fmt.Errorf("no schema registered for %s", prevKey)
	}
	next, ok := r.schemas[newKey]
	if !ok {
		return fmt.Errorf("no schema registered for %s", newKey)
	}
	if prev.Kind != next.Kind {
		return fmt.Errorf("kind mismatch: %s vs %s", prev.Kind, next.Kind)
	}

	prevReq := make(map[string]struct{}, len(prev.Required))
	for _, f := range prev.Required {
		prevReq[f] = struct{}{}
	}
	// Identify new required fields that were not previously required.
	for _, f := range next.Required {
		if _, wasRequired := prevReq[f]; wasRequired {
			continue
		}
		// New required field: must have a default to avoid breaking old specs.
		if _, hasDefault := next.Defaults[f]; !hasDefault {
			return fmt.Errorf("new required field %q lacks default and is breaking", f)
		}
	}

	// Check for type compatibility
	for field, prevType := range prev.Types {
		nextType, ok := next.Types[field]
		if !ok {
			// Field removed or type definition removed.
			// Removing type definition might be loosening, which is fine, or breaking if it implies "any".
			// Assuming removing explicit type check is non-breaking (backwards compatible).
			continue
		}
		if prevType != nextType {
			return fmt.Errorf("type mismatch for field %q: %s vs %s", field, prevType, nextType)
		}
	}

	return nil
}

// Validate merges defaults and enforces required fields.
func (r *Registry) Validate(kind, version string, spec map[string]any) (map[string]any, error) {
	key := fmt.Sprintf("%s:%s", kind, version)

	r.mu.RLock()
	schema, ok := r.schemas[key]
	r.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("no schema registered for %s", key)
	}
	if spec == nil {
		spec = map[string]any{}
	}

	// Start with defaults, then overlay spec.
	merged := make(map[string]any, len(schema.Defaults)+len(spec))
	for k, v := range schema.Defaults {
		merged[k] = deepCopy(v)
	}
	for k, v := range spec {
		merged[k] = deepCopy(v) // Also deep copy spec to be safe
	}

	// Check required fields
	for _, field := range schema.Required {
		if val, ok := merged[field]; !ok || val == nil {
			return nil, fmt.Errorf("missing required field %q", field)
		}
	}

	// Validate types
	for field, expectedType := range schema.Types {
		val, ok := merged[field]
		if !ok {
			continue
		}
		if err := validateType(field, val, expectedType); err != nil {
			return nil, err
		}
	}

	return merged, nil
}

func deepCopy(src any) any {
	switch v := src.(type) {
	case map[string]any:
		dst := make(map[string]any, len(v))
		for key, val := range v {
			dst[key] = deepCopy(val)
		}
		return dst
	case map[string]string: // Common for simple configs
		dst := make(map[string]string, len(v))
		for key, val := range v {
			dst[key] = val
		}
		return dst
	case []any:
		dst := make([]any, len(v))
		for i, val := range v {
			dst[i] = deepCopy(val)
		}
		return dst
	case []string:
		dst := make([]string, len(v))
		copy(dst, v)
		return dst
	// Add other slice/map types if necessary, but this covers standard JSON unmarshal types
	default:
		return v
	}
}

func validateType(field string, val any, expectedType string) error {
	switch expectedType {
	case "string":
		if _, ok := val.(string); !ok {
			return fmt.Errorf("field %q expected string, got %T", field, val)
		}
	case "int":
		// Accept various int types or float64 if it's a whole number (common in JSON unmarshaling)
		switch v := val.(type) {
		case int, int8, int16, int32, int64:
			return nil
		case float64:
			if v != float64(int(v)) {
				return fmt.Errorf("field %q expected int, got %T (float value %v)", field, val, val)
			}
		default:
			return fmt.Errorf("field %q expected int, got %T", field, val)
		}
	case "bool":
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("field %q expected bool, got %T", field, val)
		}
	case "float64":
		switch val.(type) {
		case float32, float64, int, int8, int16, int32, int64:
			return nil
		default:
			return fmt.Errorf("field %q expected float64, got %T", field, val)
		}
	default:
		// Unknown type, skip validation or return error? 
		// For now, let's treat unknown types as no-op or error? 
		// "Production ready" usually implies strictness. 
		return fmt.Errorf("unknown type definition %q for field %q", expectedType, field)
	}
	return nil
}
