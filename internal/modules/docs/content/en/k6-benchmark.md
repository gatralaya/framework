---
title: k6 benchmark
description: How to run k6 benchmarks for Gatra Framework and the local baseline results per endpoint.
section: Guides
order: 8
---

## Purpose

This page documents how to measure Gatra Framework's baseline performance with
[k6](https://k6.io/) across public endpoints. These are **not** production SLO
numbers; results are strongly influenced by the machine, data, configuration,
and network.

## Prerequisites

- The Gatra Framework binary is built (`go build -o /tmp/gatra-bench ./cmd/gatra`).
- `k6` is installed (`k6 version`).
- Run the server on a separate port/database so local data is not disturbed.

## Run the server for benchmarking

Example of running the binary locally (production mode, temporary database):

```bash
mkdir -p /tmp/gatra-bench-data
PORT=13100 APP_ENV=production BASE_URL=http://127.0.0.1:13100 \
  DATABASE_URL=/tmp/gatra-bench-data/app.db SESSION_SECRET=bench-secret \
  /tmp/gatra-bench
```

Verify that it is healthy:

```bash
curl -i http://127.0.0.1:13100/health
```

## k6 script

The repository includes smoke/load scripts: `scripts/k6/smoke.js`.

Because response types differ (JSON vs HTML, and redirects), meaningful
benchmarks should be **separated per endpoint** (not mixed), so latency and
throughput values do not obscure one another.

Measured targets:

| Endpoint | Response type | Status | Body size (example) |
|---|---|---:|---:|
| `GET /health` | JSON (`application/json`) | 200 | 15 B |
| `GET /` | HTML landing page (`text/html; charset=utf-8`) | 200 | 37.8 KB |
| `GET /docs` | Redirect to the default docs page | 302 | 41 B |
| `GET /docs/id/introduction` | SSR docs HTML (`text/html; charset=utf-8`) | 200 | 12.2 KB |
| `GET /api/docs/id/introduction` | Docs JSON API (`application/json`) | 200 | 6.6 KB |

Run one endpoint per run. The default script tests `/health`, uses 20 VUs for
15 seconds, and does not pause between requests:

```bash
BASE_URL=http://127.0.0.1:13100 TARGET=/health k6 run scripts/k6/smoke.js
```

Replace `TARGET` with `/`, `/docs`, `/docs/id/introduction`, or
`/api/docs/id/introduction` to test other endpoints. `VUS` and `DURATION` can be
overridden through the environment, for example `VUS=50 DURATION=30s`. The
script uses no `sleep`, so it does not throttle request rate on the client side.

## Local baseline per endpoint without client-side pauses

The benchmark was run locally on 2026-12-06 (Linux, Intel Core i5-12600H,
16 CPUs, `k6 v1.6.1`, Go 1.27.1 binary built with `go build ./cmd/gatra`,
`APP_ENV=production`, temporary SQLite database). These measurements are
historical; at the time of the runs, the locale-less URLs
`/docs/introduction` and `/api/docs/introduction` were used. Those URLs remain
supported compatibility endpoints and redirect to or serve the current default
locale. Configuration per run:
**20 constant VUs, 15 seconds, no pause**, one endpoint per run. k6 and the
server ran on the same machine.

| Endpoint | Req | Req/s | Failed | Avg | p95 | Max |
|---|---:|---:|---:|---:|---:|---:|
| `GET /health` | 658,862 | 43,920 | 0.00% | 0.39ms | 0.92ms | 5.86ms |
| `GET /` | 164,372 | 9,934 | 0.00% | 1.87ms | 3.54ms | 1.54s |
| `GET /docs` | 550,585 | 36,704 | 0.00% | 0.47ms | 1.09ms | 8.10ms |
| `GET /docs/id/introduction` (historical: `/docs/introduction`) | 290,350 | 17,608 | 0.00% | 1.01ms | 2.20ms | 1.49s |
| `GET /api/docs/id/introduction` (historical: `/api/docs/introduction`) | 454,106 | 30,271 | 0.00% | 0.56ms | 1.41ms | 10.59ms |

## Analysis and interpretation

### Throughput differences across endpoints

- `/health` reached **43,920 req/s** with p95 **0.92 ms**. This endpoint only
  returns small JSON, making it the lightest path in the test.
- `/docs` reached **36,704 req/s** with p95 **1.09 ms**, but this measures only
  the 302 redirect response. The redirect is not followed by the script, so this
  is not the target docs page's throughput.
- `/api/docs/id/introduction` reached **30,271 req/s** with p95 **1.41 ms** in
  the historical run through `/api/docs/introduction`.
  The JSON response is larger than `/health`, and throughput is lower, but it
  remains higher than the HTML page.
- SSR HTML pages are heavier: `/docs/id/introduction` reached **17,608 req/s**
  in the historical run through `/docs/introduction`
  (p95 **2.20 ms**), while the `/` landing page reached **9,934 req/s**
  (p95 **3.54 ms**). The larger landing-page body also increases data that
  must be created and sent per request.

This pattern is consistent with different work costs and response sizes, but
these numbers do not isolate rendering, serialization, or transfer costs one
by one. Because k6 and the server ran on the same machine, large-page
throughput is also affected by the machine's ability to handle and move data.

### Latency, errors, and spikes

Every endpoint returned the expected status with **0% failed requests** in this
run. To understand the majority of requests, p95 is more useful than max:
p95 ranged from **0.92–3.54 ms**. However, the max for the landing page
(**1.54 s**) and docs page (**1.49 s**) shows tail-latency spikes that warrant
attention. These benchmark data alone cannot determine whether spikes came
from the application, runtime, operating system, or resource contention with k6.

### Limits of conclusions

The req/s values are throughput achieved with **20 VUs and no think time**, not
the server's maximum capacity or a production traffic prediction. This is a
closed-loop model: each VU sends the next request after the previous response
completes, so request rate falls when responses slow down. In addition, k6 and
the server share CPU, the run lasts only 15 seconds, and endpoints are tested
one at a time.

These results show that under those local conditions all endpoints responded
without errors and with low p95 values, but they do not prove capacity under a
constant arrival rate or a realistic traffic mix. To establish capacity, run k6
from a separate machine, gradually increase arrival rate or VUs, run longer or
repeat runs, and monitor CPU, memory, and p95/p99 latency. Investigating max
spikes also requires server measurement/profiling during benchmarking.
