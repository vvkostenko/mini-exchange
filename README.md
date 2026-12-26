# Mini Exchange

Educational Go project: a distributed exchange simulator with FIX 4.4 order intake, order lifecycle management (OMS), and price-time priority matching.

No real funds, venue connections, or live executions - built to practice backend design, security controls, and operations.

## Architecture

Orders move through the matching core, then fan out from the event log:

```mermaid
flowchart TD
    Client[FIX Clients] --> Gateway[FIX Gateway]
    Gateway --> OMS[Order Management System]
    OMS --> Engine[Matching Engine]
    Engine --> Kafka[Apache Kafka]
    Kafka --> Market[Market Data Service]
    Kafka --> DB[(PostgreSQL)]
    Market --> Redis[(Redis)]

    Admin[Admin Users] --> API[REST Admin API]
    API --> OMS

    subgraph Observability
        OTel[OpenTelemetry]
        Grafana[Grafana Stack]
    end

    Gateway -.-> OTel
    OMS -.-> OTel
    Engine -.-> OTel
    Market -.-> OTel
    OTel --> Grafana
```

- **FIX Gateway** - TCP sessions, FIX 4.4 parsing, client auth.
- **OMS** - validation, order states, ownership checks, idempotency.
- **Matching Engine** - order book, limit orders, partial fills, price-time priority.
- **Kafka** - post-match event log feeding persistence and market data consumers.
- **Market Data Service** - trade and book updates backed by Redis.
- **Admin API** - REST endpoints for operations and inspection.
- **PostgreSQL** - system of record for history and state.

## Stack

- **Language:** Go
- **Protocols & APIs:** FIX 4.4 (TCP), REST / OpenAPI, gRPC, HTTP
- **Storage & Messaging:** PostgreSQL, Redis, Apache Kafka
- **Testing & Profiling:** `go test`, `testify`, `testcontainers-go`, `pprof`, `go tool trace`, `k6`
- **Delivery:** Docker, Kubernetes, Helm, GitHub Actions
- **Observability:** OpenTelemetry, Prometheus, Grafana, Loki, Tempo

## Focus Areas

Rather than treating security and engineering as a checklist, the goal is concrete implementation details:

- **Transport & Auth:** mTLS between services, OIDC/JWT with RBAC on admin routes, replay protection on FIX sessions.
- **Integrity:** order ownership checks, idempotent retry handling, audit logs, least-privilege DB roles.
- **Matching:** deterministic processing, state recovery, race-free concurrency.
- **Ops:** hardened images and K8s manifests, dependency/image scanning, no secrets in git.

## Status

Work in progress. Start with the event schemas between OMS, Engine, and Kafka before tuning Helm charts.
