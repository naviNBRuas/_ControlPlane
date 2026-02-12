# Policy Engine Architecture

## Goals
- Deterministic, side-effect-free policy evaluation inspired by OPA but custom-built for ControlPlane.
- Clear separation between parsing, planning, evaluation, and data providers.
- Embeddable library plus optional service/runtime.

## High-level components
- **Language/Parser**: Accepts policy definitions, produces an IR/AST with validation and helpful diagnostics.
- **Planner**: Produces an execution plan from IR, performing optimizations (e.g., partial eval) where possible.
- **Evaluator**: Executes plans deterministically; supports built-ins and custom functions.
- **Data Layer**: Pluggable data sources (in-memory, file, HTTP, gRPC) with caching and TTL policies.
- **Policy Bundles**: Versioned bundles with signatures/metadata for provenance and integrity.
- **Runtime Modes**: Library embedding, CLI, and network service/sidecar.

## Integrations
- Input adapters for Control API requests, resource-controller events, and operator-runtime signals.
- Output channels for allow/deny, reasons, and audit records.

## Non-goals (initial)
- Multi-tenant policy authoring UI.
- Full OPA/Rego compatibility; we tailor the language to ControlPlane needs.

## Open questions
- Target policy language syntax and compatibility stance.
- Signing/encryption of bundles and key management.
- Performance SLOs and profiling strategy.
