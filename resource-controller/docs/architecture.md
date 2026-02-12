# Resource Controller Architecture

## Goals
- Manage lifecycle for abstract resources with safety rails and auditability.
- Provide idempotent create/update/delete flows with policy hooks.
- Support pluggable storage/state backends.

## High-level components
- **Resource Model**: Schemas, validation, and defaulting.
- **Controller Core**: Idempotent workflows with rollback/compensation.
- **Policies/Guards**: Integration with policy-engine for admits/mutations.
- **State Backend**: Pluggable persistence (e.g., in-memory, SQL, object store).
- **Events/Audit**: Emission of lifecycle events and audit trails.

## Integrations
- Consumes decisions from policy-engine.
- Drives state-reconciler/operator-runtime with resource state changes.
- Surfaces control-api endpoints.

## Non-goals (initial)
- Multi-tenant UI for resource authoring.
- Complex migration tooling (can be added later).

## Open questions
- Strategy for optimistic locking vs. leases.
- Storage abstraction boundaries and transaction semantics.
