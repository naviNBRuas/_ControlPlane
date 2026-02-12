# Source Layout (placeholder)

Suggested structure:
- `core/` — controller framework, registration, reconcile loop.
- `queues/` — work queues, rate limiting, retries.
- `leader/` — leader election primitives.
- `adapters/` — integration hooks for state-reconciler and resource-controller.
- `runtime/` — entrypoints and config wiring.
- `templates/` — scaffolding assets for new operators.
