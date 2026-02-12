# Observability

HTTP observability primitives for the control plane. Provides request/trace correlation, metrics hooks, redaction-aware access logging, and pluggable ID generation.

## Features
- Request/trace IDs injected into context and response headers.
- Structured log line assembly with optional user-agent/remote address and redaction controls.
- Metrics hook interface for RPS/latency/status aggregation.
- Minimal dependencies to remain embeddable in downstream services.

## Usage
```go
handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
mw := httpmiddleware.New(handler, httpmiddleware.Options{IncludeUserAgent: true})
http.ListenAndServe(":8080", mw)
```

## Testing
```
go test ./...
```

## Notes
- Trace ID extraction prefers W3C `traceparent`, then `X-Trace-Id`, and finally falls back to request ID.
- Redaction map keys are lowercase header names (e.g., `user-agent`).

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/observability
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/observability"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.
