# Schema Registry

Lightweight, thread-safe schema registration, validation, and compatibility checks for control plane resource kinds.

## Features
- **Thread-safe**: Concurrent registration and validation support.
- **Schema Validation**: 
    - Required fields check.
    - Type validation (`string`, `int`, `bool`, `float64`).
    - Defaults injection (with deep copy safety).
- **Backward Compatibility**: 
    - Detects breaking changes (e.g., new required fields without defaults, type changes).

## Usage
```go
r := registry.New()

// Register a schema
err := r.Register(registry.Schema{
    Kind:    "Widget",
    Version: "v1",
    Required: []string{"name", "count"},
    Types: map[string]string{
        "name":  "string",
        "count": "int",
    },
    Defaults: map[string]any{
        "count": 1,
    },
})

// Validate a spec
validated, err := r.Validate("Widget", "v1", map[string]any{"name": "w1"})
// validated["count"] will be 1
```

## Testing
```
go test -race ./...
```

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/schema-registry
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/schema-registry"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.
