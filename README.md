# ECO Media Command Center

A Go command center for tracking programming inventory, broadcast-asset readiness, production incidents, and release-window capacity. The deterministic domain package powers both the CLI demo and a read-only JSON HTTP API.

## What it provides

- Programming inventory by lifecycle status.
- Per-program readiness across required video, artwork, caption, and other assets.
- Open and critical production incident counts.
- Release-slot planned minutes, remaining minutes, and capacity utilization.
- Dataset validation for required fields, unique identifiers, and valid program references.

## Run locally

Requires Go 1.25 or newer.

```powershell
go run ./cmd/demo
go run ./cmd/server
```

The server listens on `:8080` by default; set `HTTP_ADDR` to override it.

```powershell
curl.exe http://localhost:8080/health
curl.exe http://localhost:8080/api/dashboard
```

The API currently serves an in-memory sample dataset. The `commandcenter.Analyze` function accepts caller-supplied datasets, making it straightforward to connect a catalog, asset-management system, or scheduling database.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Documentation

- [Architecture](docs/architecture.md)
- [Project dashboard](docs/index.html)
