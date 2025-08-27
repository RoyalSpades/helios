# Helios — Distributed Job Scheduler 

**Core:** Go (API/Scheduler/Dispatcher) • **Worker SDK/Demo:** Java (Spring Boot 3, Java 21)

This starter includes:
- Go service with a basic HTTP API scaffold (chi), Postgres connection (pgx), and structure for scheduler/dispatcher loops.
- SQL migrations for core tables.
- Docker Compose for Postgres + Adminer.
- Java worker SDK demo (Spring Boot) showing a worker process that can lease/ack jobs.

> TODO: Expand modules incrementally (scheduler tick, dispatcher leasing, retries, metrics, UI).

## Quickstart

```bash
# 1) Bring up Postgres + Adminer
docker compose up -d db adminer

# 2) Apply migrations (using goose)
cd backend && go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir ./migrations postgres "$HELIOS_DATABASE_URL" up

# 3) Run Helios backend (API + skeleton loops)
go run ./cmd/helios

# 4) Open Adminer (http://localhost:8080), server: db, user: helios, pass: helios, db: helios

# 5) (Optional) Run Java worker
cd ../worker-java
./gradlew bootRun
```

### Env

Create `.env` in `backend`:
```
HELIOS_DATABASE_URL=postgres://helios:helios@localhost:5432/helios?sslmode=disable
HELIOS_HTTP_ADDR=:8081
```

### API (initial)
- `GET /healthz` — liveness
- `POST /v1/jobs` — enqueue a job (mock)
- `POST /v1/worker/register` — register worker (mock)
- `POST /v1/worker/lease` — long-poll lease (mock)
- `POST /v1/worker/ack` — ack job (mock)

> Replace mock handlers with real DB-backed logic as you build scheduler/dispatcher.

---

## Structure

```
helios-starter/
├── backend/
│   ├── cmd/helios/main.go
│   ├── go.mod
│   ├── go.sum (generated)
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handler.go
│   │   │   └── router.go
│   │   ├── scheduler/
│   │   │   └── leader.go
│   │   ├── dispatcher/
│   │   │   └── dispatcher.go
│   │   ├── store/
│   │   │   ├── db.go
│   │   │   └── migrations/
│   │   │       └── 001_init.sql
│   │   └── util/
│   │       └── config.go
│   └── .env.example
├── docker-compose.yml
├── worker-java/
│   ├── build.gradle.kts
│   ├── settings.gradle.kts
│   └── src/main/java/com/example/worker/WorkerApplication.java
└── README.md
```

---

## Next steps
- Implement advisory-lock leader election (scheduler/leader.go).
- Implement cron expansion & retry requeue in scheduler tick.
- Implement `SELECT … FOR UPDATE SKIP LOCKED` leasing in dispatcher.
- Flesh out API endpoints to hit Postgres (store/db.go).
- Add metrics (Prometheus) & traces (OTel).
