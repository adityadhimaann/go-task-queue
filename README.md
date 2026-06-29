# Go Distributed Task Queue

A highly concurrent, cloud-native background job scheduler built in Go.

This project demonstrates how to build a robust microservice using Go's powerful concurrency primitives (`goroutines` and `channels`), integrate Database Persistence using SQLite for crash recovery, and containerize the application for production using Docker.

## Features

- **Concurrent Worker Pool:** Spin up a configurable number of background workers to process jobs concurrently from an in-memory channel.
- **RESTful API:** Submit jobs via a POST endpoint and check queue stats via a GET endpoint.
- **Database Persistence & Crash Recovery:** Jobs are stored locally in a SQLite database (`queue.db`). If the server crashes or restarts, any pending jobs are automatically recovered and queued.
- **Dockerized:** Includes a multi-stage `Dockerfile` and `docker-compose.yml` for zero-dependency local execution.

## Getting Started

### Prerequisites

- Go 1.21+ (if running locally)
- Docker & Docker Compose (if running via container)

### 1. Run with Docker (Recommended)

You don't need Go installed. Just spin up the container using Docker Compose:

```bash
make docker-up
```
*(This will build the image, start the server on port 8080, and mount a `data/` volume for persistent SQLite storage).*

To stop the container:
```bash
make docker-down
```

### 2. Run Locally (Requires Go)

Download dependencies and start the server:
```bash
go mod tidy
make run
# Or: go run cmd/server/main.go
```

## Usage

### Submit a Job
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"type":"email","payload":"user@example.com"}' \
  http://localhost:8080/jobs
```

### Check Queue Stats
```bash
curl http://localhost:8080/stats
```

### Run a Test Workload
Quickly fire off a test job using the Makefile:
```bash
make test
```

## Project Structure

- `cmd/server/main.go`: Application entry point and initialization.
- `internal/api/`: REST API handlers for job submission and stats.
- `internal/worker/`: Core logic for channels, waitgroups, and the worker pool.
- `internal/repository/`: SQLite database interactions for persistence and crash recovery.
- `internal/models/`: Data structures representing the jobs and statuses.
