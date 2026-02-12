# Event Bus

In-memory publish/subscribe bus with configurable delivery semantics for control plane events.

## Features
- Topic-based fan-out with buffered channels.
- Best-effort (drop on full) or retry/backoff delivery.
- Timestamped events with metadata support.

## Usage
```go
bus := bus.NewWithOptions(bus.Options{Buffer: 8, BestEffort: false, Retries: 3})
sub := bus.Subscribe("widgets")
_ = bus.Publish(context.Background(), bus.Event{Topic: "widgets", Payload: "hello"})
<-sub.C
sub.Cancel()
```

## Testing
```
go test ./...
```

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/event-bus
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/event-bus"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.
