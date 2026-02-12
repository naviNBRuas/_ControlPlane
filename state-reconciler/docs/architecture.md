# State Reconciler Architecture

## Goals
- Drive systems toward declared desired state with idempotent reconciliation.
- Provide reconciliation loop primitives (observe, diff, act) with backoff and convergence guarantees.
- Support pluggable resource schemas and actuators.

## High-level components
- **State Model**: Desired vs. actual representations with diff strategies.
- **Reconcilers**: Domain-specific logic implementing observe/diff/act.
- **Scheduler/Queues**: Work queue with rate limiting, backoff, jitter, and deduplication.
- **Observers**: Inputs from control-api/operator-runtime; watches and event streams.
- **Actuators**: Apply changes with retries and safety rails.
- **Metrics/Audit**: Emissions for observability and governance.

## Integrations
- Consumes desired state from control-api and policies from policy-engine.
- Emits events to resource-controller/operator-runtime.

## Non-goals (initial)
- UI for reconciliation status.
- Cross-cluster sharding story (can be added later).

## Open questions
- Conflict resolution strategy when multiple writers exist.
- Pluggable diffing algorithms for complex resources.
