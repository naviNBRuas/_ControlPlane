# Operator Runtime

Pluggable runtime for domain-specific controllers/operators built atop ControlPlane primitives.

## Scope
- Controller/event loop primitives with work queues.
- Reconciler scaffolding, leader election, and sharding options.
- Extension points for custom resources, metrics, and tracing.

## Integration
- Library form factor with optional binary distribution.
- Works with state-reconciler and resource-controller as building blocks.
- Reference operator examples and scaffolding templates.

## Versioning
- Semantic versioning with per-release changelog.
- Stability guarantees for public interfaces and extension points.

## Deliverables
- Runtime library and templates.
- Example operators demonstrating reconciliation patterns.
- E2E and soak tests for controller behavior.

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/operator-runtime
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/operator-runtime"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.
