# Architecture

## Overview

The service is a small, dependency-free Go application with a pure domain core. `internal/commandcenter.Analyze` validates a `Dataset` and derives an immutable dashboard snapshot. It does not mutate inventory or perform network calls.

```text
Dataset (programs, assets, incidents, release slots)
                       |
              validation + analysis
                       |
     inventory | readiness | incidents | capacity
            /                           \
    cmd/demo                     cmd/server
                                /health
                                /api/dashboard
```

## Domain rules

- Program, asset, incident, and release-slot IDs must be present and unique within their entity.
- Assets and incidents must reference an existing program; lifecycle and severity values are validated.
- A program is asset-ready only when it has at least one required asset and all required assets are marked `ready`.
- Open incidents are counted separately from resolved incidents; only open critical incidents contribute to the critical count.
- Scheduled and released programs consume capacity when their start time falls inside a matching channel's release slot. A negative remaining-capacity value intentionally exposes overbooking.

## HTTP interface

The read-only server provides `GET /health` and `GET /api/dashboard`. Invalid input produces HTTP 422; unsupported methods produce HTTP 405. The current server executable wires a sample dataset; integrations can supply a validated data source around the same analysis function.

## Delivery

CI checks formatting, vet, tests, and builds on Go 1.25. The Pages workflow publishes the static project dashboard in `docs/`; it is documentation and does not host the Go API.
