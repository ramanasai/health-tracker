# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-01-24

### Added
- Initial project setup including basic directory structure.
- Dockerfile configuration for app and backend services.
- Basic documentation (README.md, docs/README.md).
- Development tools configuration (Makefile, .gitignore, .env.example).
- Initial Go backend architecture (Gin, OpenFGA SDK, gRPC support).
- Dockerfile updated for Go 1.25.
- Environment variable template (.env.example) for DB and OpenFGA.
- Uber Zap structured logging integration.
- Prometheus metrics endpoint (`/metrics`) with conditional enable.
- OpenTelemetry (OTEL) tracing with conditional enable.
- Enhanced Zap logging configuration (JSON format, UTC timestamps, Debug level).
- Taskfile.yml for automating backend build and run operations.
- Added go-task for building and running the backend.
- Added docker-compose.yml for setting up Redis.
