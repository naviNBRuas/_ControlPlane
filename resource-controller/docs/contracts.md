# Resource Controller Contracts

## Public surface (planned)
- **Library API**: Resource CRUD flows with policy hooks and audit emitters.
- **Service Mode**: Daemon exposing CRUD endpoints (directly or via control-api).
- **Storage SPI**: Interface for pluggable state backends.

## Compatibility and versioning
- Semantic versioning per `VERSION` file.
- Additive changes are backward compatible; breaking changes bump major.

## Configuration surfaces
- Storage backend selection and credentials.
- Policy hooks enablement.
- Event/audit sinks.

## Testing expectations
- Idempotency and rollback tests.
- Contract tests for storage SPI implementations.
- Policy hook tests for admit/mutate paths.
