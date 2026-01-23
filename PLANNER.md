# Planner

## Stage: Setup

- [ ] (Priority: 5) Initial Project Setup
  - Description: Initialize repository with basic structure, Dockerfiles, and documentation.
  - Status: Review
  - Dependencies: None
  - Affects: app, backend, infra, docs

- [ ] (Priority: 5) Backend Re-platform (Go)
  - Description: Initialize backend with Go, Gin, sqlc, and OpenFGA.
  - Status: Review
  - Dependencies: None
  - Affects: backend, infra

- [ ] (Priority: 5) Backend Observability
  - Description: Integrate Zap logging, Prometheus metrics, and OTEL tracing.
  - Status: Review
  - Dependencies: Backend Re-platform
  - Affects: backend
