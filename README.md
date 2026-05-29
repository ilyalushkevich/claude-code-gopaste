# GoPaste

A minimal paste service built with Go, PostgreSQL, and Redis.

## Features

- Create pastes with optional title and syntax language tag
- Optional expiry: 1 hour / 1 day / 7 days / never
- Raw view (`/p/:slug/raw`)
- View count tracking with lazy Redis sync
- Background cleanup of expired pastes (every 10 min)
- Rate limiting: 10 pastes per minute per IP
- REST API + web UI

---

## Local Setup

### Prerequisites

- Go 1.25+
- PostgreSQL
- Redis

### Steps

```bash
# 1. Clone and enter the project
git clone <repo-url>
cd pastego

# 2. Configure environment
cp .env.example .env
# Edit .env — задай DATABASE_URL и остальные переменные

# 3. Start the server
go run ./cmd/server
```

Open http://localhost:8080 in your browser.

---

## Docker Setup

```bash
# Build and start all services (postgres + redis + app)
docker compose up --build

# Background mode
docker compose up --build -d
```

Open http://localhost:8080 — приложение подключается к контейнерам автоматически.

To stop:

```bash
docker compose down
```

To wipe database volume:

```bash
docker compose down -v
```

---

## API Reference

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/pastes` | Create a paste |
| `GET` | `/api/pastes/:slug` | Get paste by slug |
| `DELETE` | `/api/pastes/:slug` | Delete paste |
| `GET` | `/p/:slug` | View paste (web UI) |
| `GET` | `/p/:slug/raw` | Raw paste content |

### POST /api/pastes

```json
{
  "title": "My snippet",
  "content": "package main\n\nfunc main() {}",
  "language": "go",
  "expires_in": "1d"
}
```

Response `201`:

```json
{
  "slug": "aB3xKm9q",
  "url": "http://localhost:8080/p/aB3xKm9q",
  "title": "My snippet",
  "language": "go",
  "expires_at": "2025-09-01T00:00:00Z",
  "created_at": "2025-08-31T00:00:00Z"
}
```

`expires_in` accepts: `1h`, `1d`, `7d` — omit for no expiry.

---

## Project Structure

```
gopaste/
├── cmd/
│   └── server/
│       └── main.go           # entry point, router setup
├── internal/
│   ├── config/
│   │   └── config.go         # env config
│   ├── database/
│   │   └── database.go       # postgres + redis clients
│   ├── handler/
│   │   ├── paste_handler.go  # web UI handlers
│   │   └── api_handler.go    # JSON API handlers
│   ├── repository/
│   │   └── paste_repo.go     # database operations
│   ├── service/
│   │   └── paste_service.go  # business logic, rate limiting, cache
│   └── models/
│       └── paste.go          # Paste model
├── templates/
│   ├── base.html
│   ├── index.html
│   ├── paste.html
│   └── 404.html
├── static/
│   └── css/
├── docker-compose.yml
├── .env.example
└── go.mod
```
