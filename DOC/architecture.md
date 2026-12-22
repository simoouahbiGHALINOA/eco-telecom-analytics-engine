# Architecture

## Overview

The Go package `internal/analyticsengine` validates time-stamped site measurements, SLA windows, and incident records, then derives a dashboard snapshot without external dependencies or mutation.

```text
Dataset (sites, measurements, SLA windows, incidents)
                           |
                   validation + analysis
                           |
        utilization | SLA | incident rates | trends
                 /                         \
          cmd/demo                   cmd/server
                                   /health
                                   /api/analytics
```

## Metric definitions

- **Utilization:** latest measured Mbps per site divided by that site's capacity; aggregate usage and capacity are summed across sites.
- **SLA availability:** one minus total downtime divided by total observed window duration. Compliance is the share of windows that meet their individual target.
- **Incident rate:** incident records per 1,000 subscribers across the dataset; unresolved incidents are also counted.
- **Trend:** measurements are ordered by timestamp per site and express first-to-latest change in utilization percentage points. Direction is `rising`, `falling`, or `stable`.

The analytics are descriptive for the supplied observation periods; they do not infer missing telemetry, normalize overlapping SLA windows, or forecast future demand.

## HTTP interface

The read-only server provides `GET /health` and `GET /api/analytics`. Invalid data returns HTTP 422 and unsupported methods return HTTP 405. The executable currently uses sample input; production adapters should provide timestamped measurements and clearly scoped SLA intervals.

## Delivery

CI checks formatting, vet, tests, and builds using Go 1.25. The Pages workflow publishes this static documentation dashboard from `docs/`; the Go HTTP API runs separately.
