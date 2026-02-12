# Operator Runtime Contracts

## Public surface (planned)
- **Library API**: Register controllers with reconcile functions and informers.
- **Runtime Config**: Queue settings, leader election, metrics.
- **Scaffolding**: Templates for creating new operators.

## Compatibility and versioning
- Semantic versioning per `VERSION` file.
- Backward-compatible changes are additive; breaking changes bump major.

## Configuration surfaces
- Queue/backoff parameters.
- Leader election options.
- Metrics/tracing sinks.

## Testing expectations
- Deterministic reconcile loop tests with fake clocks/queues.
- Contract tests for controller registration and event delivery.
- Integration tests with example operators.
