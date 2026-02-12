# State Reconciler Contracts

## Public surface (planned)
- **Library API**: Reconciler harness interfaces (observer, diff, actuator) with lifecycle hooks.
- **Service Mode**: Daemon/controller with configuration for queues and backoff.
- **Resource Contracts**: Schema and validation hooks.

## Compatibility and versioning
- Semantic versioning per `VERSION` file.
- Backward-compatible changes keep interfaces additive; breaking changes bump major.

## Configuration surfaces
- Queue parameters (concurrency, backoff, jitter).
- Observers and actuators (modules, endpoints, credentials).
- Metrics/audit sinks.

## Testing expectations
- Deterministic reconciliation loops with fake clocks.
- Convergence tests for representative resources.
- Fault-injection tests for actuator failures and retries.
