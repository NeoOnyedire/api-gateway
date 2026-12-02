# api-gateway

A lightweight API gateway written in Go using the [Gin](https://github.com/gin-gonic/gin) web framework. It receives incoming HTTP requests, logs them, and reverse-proxies them to a configured backend service.

## Features

- **Reverse proxy** — forwards any request under `/api/*` to a target service (`net/http/httputil`)
- **Request logging middleware** — logs method, path, status code, and response time for every request
- **Live dashboard** — `GET /dashboard` shows total requests, success rate, latency, errors, a 60-second activity chart and the most recent requests, updating every second (data comes from `GET /stats`)
- **Demo mode** — `DEMO_MODE=true` adds a small built-in upstream so the gateway and dashboard work with no separate backend
- **Health check endpoint** — `GET /health` for uptime/liveness checks
- **Environment-based config** — configurable via `.env` file or system environment variables
- **Dockerized** — runs in a container via the included `Dockerfile`

## Project Structure

```
api-gateway/
├── cmd/
│   └── main.go                  # entry point — sets up router, middleware, routes
├── internal/
│   ├── config/
│   │   └── config.go            # loads .env / system env vars
│   ├── dashboard/
│   │   ├── dashboard.go         # serves /dashboard and /stats
│   │   └── index.html           # the dashboard page (embedded in the binary)
│   ├── handlers/
│   │   └── health.go            # GET /health handler
│   ├── middleware/
│   │   ├── logger.go            # request logging middleware
│   │   └── stats.go             # records requests for the dashboard
│   ├── mock/
│   │   └── mock.go              # built-in demo upstream (DEMO_MODE)
│   ├── stats/
│   │   └── stats.go             # in-memory request counters and recent-request buffer
│   └── proxy/
│       └── proxy.go             # reverse proxy handler
├── docs/                        # dev notes
├── Dockerfile
├── go.mod
└── .env.example
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.22+
- [Docker](https://docs.docker.com/get-docker/) (optional, for containerized runs)

## Setup

1. Clone the repo:
   ```bash
   git clone https://github.com/NeoOnyedire/api-gateway.git
   cd api-gateway
   ```

2. Copy the example env file and fill in your own values:
   ```bash
   cp .env.example .env
   ```

3. Install dependencies:
   ```bash
   go mod tidy      # also writes go.sum
   ```

## Environment Variables

| Variable         | Description                              | Default                   |
|-------------------|-------------------------------------------|----------------------------|
| `PORT`            | Port the gateway listens on               | `8080`                     |
| `TARGET_SERVICE`  | Backend service requests are forwarded to | `http://localhost:9000` (or the built-in demo upstream when `DEMO_MODE=true`) |
| `DEMO_MODE`       | `true` serves a built-in mock upstream at `/mock` and proxies to it | `false` |

If no `.env` file is found, the gateway falls back to system environment variables (or the defaults above).

## Running Locally

### Option A: Run directly with Go

```bash
go run ./cmd/main.go
```

Try the dashboard without any backend:

```bash
DEMO_MODE=true go run ./cmd/main.go
# open http://localhost:8080/dashboard and click the test buttons
```

### Option B: Run with Docker

```bash
docker build -t api-gateway .
docker run --env-file .env -p 8080:8080 api-gateway
```

## Usage

Once running, the gateway exposes:

- `GET /dashboard` — live traffic dashboard (`/` redirects here)
- `GET /stats` — the dashboard's data as JSON
- `GET /health` — returns `{"status": "ok"}`
- `ANY /api/*path` — proxies the request to `TARGET_SERVICE`, preserving the method and the rest of the path

Example:
```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/users
# forwarded to TARGET_SERVICE/api/users
```

## Known Issues

- Dashboard stats are kept in memory, so they reset when the gateway restarts and are per-instance.

## Roadmap

- [x] Fix proxy panic on invalid target URL
- [x] Live traffic dashboard
- [ ] Add error-handling middleware
- [ ] JWT authentication
- [ ] Clean up duplicate log entries
- [ ] Configurable / dynamic routing rules (currently a single static target)
- [ ] Rate limiting

## License

Add a license of your choice (MIT is a common default for open-source Go projects).
