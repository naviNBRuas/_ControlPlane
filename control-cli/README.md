# Control CLI (`controlctl`)

Lightweight CLI for interacting with the control API.

## Commands
- `health` — check `/health` with optional bearer auth.
- `apply [kind]` — POST a resource manifest from file/stdin.
- `get [kind] [name]` — GET a single resource or list.
- `delete [kind] [name]` — DELETE a resource.

## Global Flags
- `--base-url` (default `http://localhost:8080`)
- `--bearer` bearer token for Authorization header
- `--timeout` per-command timeout (default 10s)
- `--config` config file (default is `$HOME/.controlctl.yaml`)

## Configuration
You can configure defaults using a YAML file at `$HOME/.controlctl.yaml`:

```yaml
base-url: "http://api.example.com"
bearer: "my-secret-token"
timeout: "30s"
```

## Usage
```bash
controlctl health
controlctl apply Widget --file widget.json
controlctl get Widget w1
controlctl delete Widget w1
```

## Testing

### Unit Tests
```bash
go test ./...
```

## Standalone Installation

```bash
go get github.com/navinBRuas/_ControlPlane/control-cli
```

## Usage

```go
import "github.com/navinBRuas/_ControlPlane/control-cli"
```

## Configuration
See the Configuration section above for CLI settings.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
Apache-2.0. See repo root `LICENSE`.

