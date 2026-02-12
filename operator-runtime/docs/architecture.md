# Operator Runtime Architecture

## Goals
- Provide a pluggable runtime for domain-specific controllers/operators.
- Offer controller loop primitives (queues, rate limits, leases) and scaffolding.
- Integrate cleanly with state-reconciler and resource-controller.

## High-level components
- **Controller Framework**: Registration, event handlers, reconcile hooks.
- **Work Queues**: Rate limiting, retries, deduplication, sharding options.
- **Leader Election**: Optional coordination for HA controllers.
- **Extensions**: Metrics, tracing, health checks.
- **Scaffolding**: Templates for new operators.

## Integrations
- Consumes reconciliation primitives from state-reconciler.
- Uses resource-controller for CRUD flows.
- Consults policy-engine for admits/guards where applicable.

## Non-goals (initial)
- Full UI for operator management.
- Distributed control plane sharding beyond basic leader election (can evolve later).

## Open questions
- Pluggable transport for watches/events.
- Packaging: library only vs. CLI scaffolder.
