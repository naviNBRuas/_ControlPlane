# Control API Contracts

## Public surface (planned)
- **Schemas**: OpenAPI + JSON Schema for all resources and operations.
- **Auth**: Pluggable authn (OIDC, mTLS), authz via policy-engine.
- **Audit**: Structured audit events for every mutating call.

## Compatibility and versioning
- Semantic versioning per `VERSION` file.
- API versioning via path/header; deprecation windows documented.
- Backward-compatible changes are additive; breaking changes bump major and increment API version.

## Configuration surfaces
- Auth providers and keys/certs.
- Audit sinks.
- Rate limits and request quotas.

## Testing expectations
- Contract tests against schemas.
- Authn/z enforcement tests.
- Backward compatibility tests across API versions.
