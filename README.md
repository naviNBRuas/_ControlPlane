# _ControlPlane

Foundational control-plane building blocks for APIs, policy, reconciliation, runtime operations, and observability.

## Overview

`_ControlPlane` groups standalone control-plane packages that can be consumed independently or assembled into a larger platform.

## Packages

- [`config-secrets`](./config-secrets/)
- [`control-api`](./control-api/)
- [`control-cli`](./control-cli/)
- [`event-bus`](./event-bus/)
- [`observability`](./observability/)
- [`operator-runtime`](./operator-runtime/)
- [`policy-engine`](./policy-engine/)
- [`resource-controller`](./resource-controller/)
- [`schema-registry`](./schema-registry/)
- [`state-reconciler`](./state-reconciler/)

## Installation

### Option A: consume the whole repository

```bash
git submodule add https://github.com/navinBRuas/_ControlPlane.git vendor/controlplane
```

### Option B: install a single package (Go)

```bash
go get github.com/navinBRuas/_ControlPlane/control-api
go get github.com/navinBRuas/_ControlPlane/policy-engine
```

## Usage

1. Import only the package you need.
2. Follow the package `README.md` for configuration and examples.
3. Keep cross-package coupling explicit and versioned.

## Development

- Test from package boundaries (`go test ./...` in the target package).
- Preserve package-level semantic versioning and API contracts.
- Update docs when interfaces change.

## Governance & docs

- [GOVERNANCE.md](./GOVERNANCE.md)
- [SECURITY.md](./SECURITY.md)
- [SUPPORT.md](./SUPPORT.md)
- [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md)

## Version

`0.1.0`

## License

See [LICENSE](./LICENSE).
