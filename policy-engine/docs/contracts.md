# Policy Engine Contracts

## Public surface (planned)
- **Library API**: Evaluate(policy_bundle, input, data_providers) -> decision {allow/deny, reasons, meta}
- **Service API**: gRPC/HTTP endpoints for policy evaluation and bundle management.
- **Bundle format**: Versioned, signed, and schema-validated.

## Compatibility and versioning
- Semantic versioning per `VERSION` file.
- Backwards-compatible changes add optional fields; breaking changes bump major version.
- Bundles must declare minimum engine version.

## Configuration surfaces
- Data providers (type, endpoints, credentials, cache TTLs).
- Built-in functions enablement.
- Logging/audit sinks.

## Testing expectations
- Conformance tests for language features and built-ins.
- Golden tests for evaluation outputs.
- Contract tests for bundle format and service endpoints.
