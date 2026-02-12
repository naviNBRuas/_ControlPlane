# Control API Architecture

## Goals
- Provide a versioned, auditable control surface for governance across ControlPlane components.
- Strong AuthN/AuthZ, audit logging, and change workflows.
- Contract-first API definitions (OpenAPI/JSON Schema) with codegen for clients/servers.

## High-level components
- **API Schemas**: OpenAPI/JSON Schema definitions with strict versioning.
- **Server**: Reference implementation with middleware (authn/z, audit, rate limits).
- **Clients/SDKs**: Generated or hand-written clients for supported languages.
- **Change Workflows**: Review/apply/rollback with audit trails.
- **Adapters**: Bridges to policy-engine, resource-controller, and state-reconciler.

## Integrations
- Calls policy-engine for admits/mutations.
- Persists resource intents via resource-controller and triggers reconciliation.
- Surfaces operator-runtime hooks/events where needed.

## Non-goals (initial)
- Rich web UI (focus on API first).

## Open questions
- Long-running operations vs. async job model.
- Multi-tenant isolation strategy and rate limits.
