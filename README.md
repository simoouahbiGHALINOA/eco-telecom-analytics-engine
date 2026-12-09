# ECO Telecom Analytics Engine

A deterministic Go analytics engine for network utilization, service-level agreement (SLA) performance, incident rates, and per-site traffic trends.

## Metrics

- Current utilization is calculated from the latest measurement for each site, weighted by site capacity.
- SLA availability is weighted by the duration of each observed SLA window; compliance compares each window with its configured target.
- Incident rate is the observed incident count per 1,000 subscribers. Open incidents are reported separately.
- Network trends include ordered measurement points and first-to-latest utilization change in percentage points.
- Invalid measurements, windows, duplicate IDs, and unknown site references are rejected.

## Run locally

Requires Go 1.25 or newer.

```powershell
go run ./cmd/demo
go run ./cmd/server
```

The server listens on `:8080` by default; set `HTTP_ADDR` to override it.

```powershell
curl.exe http://localhost:8080/health
curl.exe http://localhost:8080/api/analytics
```

The server currently analyzes an in-memory sample dataset. Integrations can feed measured network and service data into `analyticsengine.Analyze`.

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
