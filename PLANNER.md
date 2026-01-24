# Planner

## Stage: Setup

- [x] (Priority: 5) Initial Project Setup
  - Description: Initialize repository with basic structure, Dockerfiles, and documentation.
  - Status: Review
  - Dependencies: None
  - Affects: app, backend, infra, docs

- [x] (Priority: 5) Backend Re-platform (Go)
  - Description: Initialize backend with Go, Gin, sqlc, and OpenFGA.
  - Status: Review
  - Dependencies: None
  - Affects: backend, infra

- [x] (Priority: 5) Backend Observability
  - Description: Integrate Zap logging, Prometheus metrics, and OTEL tracing.
  - Status: Review
  - Dependencies: Backend Re-platform
  - Affects: backend

## Stage: Database

- [] (Priority: 5) Database Setup
  - Description: Initialize database with basic structure, Dockerfiles, and documentation.
  - Status: Review
  - Dependencies: None
  - Affects: app, backend, infra, docs

- [] (Priority: 5) Database Observability
  - Description: Integrate Zap logging, Prometheus metrics, and OTEL tracing.
  - Status: Review
  - Dependencies: Database Setup
  - Affects: backend

## Stage: Frontend

- [] (Priority: 5) Frontend Setup
  - Description: Initialize frontend with basic structure, Dockerfiles, and documentation.
  - Status: Review
  - Dependencies: None
  - Affects: app, backend, infra, docs

- [] (Priority: 5) Frontend Observability
  - Description: Integrate Zap logging, Prometheus metrics, and OTEL tracing.
  - Status: Review
  - Dependencies: Frontend Setup
  - Affects: app
