# Resource Controller

Lifecycle management for abstract system resources. Ensures resources are created, updated, and retired safely.

## Scope
- CRUD workflows with validation and policy hooks.
- Idempotent controllers with rollback/compensation strategies.
- Pluggable storage/state backends.

## Integration
- Library for embedding in services or operators.
- Optional service/daemon mode with API surface.
- Eventing and audit trails for resource transitions.

## Versioning
- Semantic versioning with changelog.
- Compatibility guidance for resource schema changes.

## Deliverables
- Core controller framework and reference resource types.
- Docs, example manifests, and guardrail policies.
- Tests covering lifecycle, rollback, and auditing.

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/resource-controller
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/resource-controller"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.
