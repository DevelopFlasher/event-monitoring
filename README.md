# Event Monitoring System

[Russian version](README.ru.md)

A full-stack event monitoring platform for collecting infrastructure events, processing them through rule-based analysis, and turning high-severity signals into trackable incidents.

The project was built as a diploma MVP and is structured as a portfolio-ready example of a distributed system: Go microservices, PostgreSQL, Kafka, React, Grafana, JWT authentication, role-based access control, audit logging, and Docker Compose orchestration.

## Highlights

- Event ingestion API with validation and Kafka publishing
- Kafka processor that applies configurable analysis rules
- Incident lifecycle tracking with status changes and audit history
- React dashboard for events, incidents, rules, reports, and administration
- Grafana dashboard provisioned automatically from repository files
- Demo users with role-based access: admin, operator, analyst
- One-command local launch with Docker Compose

## Architecture

```text
event-generator -> event-ingestion -> PostgreSQL
                         |
                         v
                       Kafka
                         |
                         v
                  event-processor -> PostgreSQL
                         |
                         v
React frontend -> api-service -> PostgreSQL
Grafana ----------------> PostgreSQL
```

## Tech Stack

| Area | Technologies |
| --- | --- |
| Backend | Go 1.22, Chi, pgx, kafka-go, JWT |
| Frontend | React 18, Vite, TypeScript |
| Data | PostgreSQL 16 |
| Messaging | Apache Kafka 3.8 in KRaft mode |
| Observability | Grafana 10 |
| Runtime | Docker, Docker Compose |

## Services

| Service | Purpose | Port |
| --- | --- | --- |
| `postgres` | Application database | `5432` |
| `kafka` | Event stream | `9092` |
| `event-ingestion` | Receives and publishes events | `8081` |
| `event-processor` | Consumes events and creates incidents | internal |
| `api` | REST API for the frontend | `8080` |
| `frontend` | React SPA served by nginx | `3000` |
| `grafana` | Analytics dashboard | `3002` |
| `event-generator` | Demo event producer | internal |

## Quick Start

### Requirements

- Docker Desktop or Docker Engine with Docker Compose v2
- At least 4 GB of available RAM for Kafka and image builds

### Run

```bash
docker compose up --build -d
```

The first launch can take several minutes while Docker builds the Go services and frontend image.

Check the containers:

```bash
docker compose ps
```

Stop the stack:

```bash
docker compose down
```

Reset all persisted demo data:

```bash
docker compose down -v
```

## Local URLs

| Component | URL |
| --- | --- |
| Frontend | http://localhost:3000 |
| API | http://localhost:8080 |
| Event ingestion | http://localhost:8081 |
| Grafana | http://localhost:3002 |

## Demo Accounts

| Role | Email | Password |
| --- | --- | --- |
| Admin | `admin@example.com` | `admin123` |
| Operator | `operator@example.com` | `operator123` |
| Analyst | `analyst@example.com` | `analyst123` |

Grafana demo login: `admin` / `grafana`.

## Demo Flow

1. Start the stack with `docker compose up --build -d`.
2. Wait until `postgres` and `kafka` are healthy.
3. Open http://localhost:3000 and sign in as `admin@example.com`.
4. Use the dashboard to review event and incident totals.
5. Open the events page to inspect incoming demo events and payload JSON.
6. Open incidents to update statuses and review audit history.
7. Review analysis rules from the admin interface.
8. Wait for `event-generator` to publish fresh events.
9. Open Grafana at http://localhost:3002 and view the provisioned analytics dashboard.

## API Overview

Base URL:

```text
http://localhost:8080
```

Authentication:

```http
POST /api/v1/auth/login
Content-Type: application/json

{"email":"admin@example.com","password":"admin123"}
```

Use the returned token as:

```http
Authorization: Bearer <token>
```

Main endpoints:

| Endpoint | Description |
| --- | --- |
| `GET /api/v1/dashboard` | Aggregated dashboard metrics |
| `GET /api/v1/events` | Search and filter events |
| `GET /api/v1/events/{id}` | Event details |
| `GET /api/v1/incidents` | Search and filter incidents |
| `GET /api/v1/incidents/{id}` | Incident details |
| `PATCH /api/v1/incidents/{id}/status` | Update incident status |
| `GET /api/v1/incidents/{id}/audit` | Incident audit trail |
| `GET /api/v1/rules` | List analysis rules |
| `POST /api/v1/rules` | Create a rule as admin |
| `PUT /api/v1/rules/{id}` | Update a rule as admin |
| `GET /api/v1/audit` | Global audit log as admin |
| `POST /api/v1/events` on port `8081` | Ingest an external event |

## Repository Structure

```text
cmd/
  api/          REST API service
  generator/    demo event generator
  ingestion/    event ingestion service
  processor/    Kafka event processor
internal/
  api/          HTTP handlers
  auth/         JWT, password hashing, demo users
  config/       environment configuration
  database/     PostgreSQL connection
  kafka/        producer and consumer helpers
  models/       domain models
  repository/   database access layer
  rules/        rule evaluation engine
db/init/        schema and seed data
frontend/       React and Vite application
grafana/        provisioned datasource and dashboards
```

## Development

Run backend checks:

```bash
go test ./...
```

Build the frontend:

```bash
cd frontend
npm install
npm run build
```

## Configuration

Copy `.env.example` to `.env` for local overrides. The repository intentionally ignores `.env` so local secrets do not get committed.

For any non-demo deployment, change `JWT_SECRET`, PostgreSQL credentials, and Grafana credentials before exposing the services.

## Portfolio Notes

This repository demonstrates:

- designing a small distributed monitoring architecture
- implementing service boundaries in Go
- integrating Kafka and PostgreSQL in a Dockerized environment
- building an operational UI with React and TypeScript
- provisioning observability assets as code
- documenting a runnable full-stack system for review

## License

Educational portfolio project.
