# Config & Secrets Loader

YAML configuration loader with secret resolution, environment defaults, file substitution, and layered merge support.

## Features
- `${SECRET:KEY}` resolution via pluggable providers (env by default).
- `${ENV:KEY|default}` environment lookup with fallback.
- `${FILE:relative/or/absolute}` substitution reading file contents.
- `LoadFiles` performs a **deep merge** of multiple YAMLs (later overrides earlier). Arrays are replaced, maps are merged.

## Usage
```go
loader := configloader.Loader{}
var cfg struct { Name, Password string }
err := loader.Load(context.Background(), []byte("name: w\npassword: ${SECRET:DB_PASSWORD}"), &cfg)
```

## Testing
```
go test ./...
```

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/config-secrets
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/config-secrets"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.
