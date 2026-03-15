# Reddy — Bay Area Toddler Activity Finder

A personal website that collects and displays family-friendly activities near Palo Alto,
CA for parents with toddlers (ages 0–5). Activities are sourced from RedNote (小红书 /
Xiaohongshu) via MCP and stored locally for easy browsing.

> **This project was generated with [Claude Code](https://claude.ai/claude-code) (Anthropic).**

---

## How it works

1. A **Go collector** spawns the `rednote-mcp` server as a subprocess and searches
   RedNote with a set of English and Chinese keywords (e.g. "toddler activities Palo
   Alto", "亲子活动 湾区").
2. Results are filtered to those mentioning Bay Area locations and stored in a local
   **SQLite** database.
3. A **Go HTTP server** serves a REST API and the compiled Angular frontend from a
   single binary.
4. The **Angular frontend** displays activities as a card grid with search and tag
   filtering.

---

## Tech stack

| Layer | Technology |
|---|---|
| Backend | Go 1.25, `go-chi/chi`, `modernc.org/sqlite` (pure Go, no CGO) |
| MCP client | `mark3labs/mcp-go` |
| MCP server | `rednote-mcp` v0.2.3 (Node.js, Playwright) |
| Frontend | Angular 16, standalone components |
| Deploy | GCP Cloud Run (see `DEPLOY.md`) |

---

## Prerequisites

- Go 1.21+
- Node.js 18+ and npm
- Angular CLI: `npm install -g @angular/cli`
- `rednote-mcp`: `npm install -g rednote-mcp`
- Playwright browsers: `npx playwright install chromium`

---

## Setup

### 1. Clone and install dependencies

```bash
git clone <your-repo-url>
cd Reddy

# Install Angular dependencies
cd reddy-frontend && npm install && cd ..
```

### 2. Authenticate with RedNote (one-time)

`rednote-mcp` uses Playwright to automate a real browser session. You must log in
once to save cookies:

```bash
rednote-mcp init
```

This opens a Chromium window to the Xiaohongshu login page. Complete the login
(QR code or phone number) and the cookies will be saved to
`~/.mcp/rednote/cookies.json` automatically.

### 3. Run the collector

Fetch activities from RedNote and populate the local database:

```bash
make collect
# or: cd backend && go run ./cmd/collector -db ../activities.db
```

The collector runs 8 keyword searches (English + Chinese) and saves relevant
Bay Area results to `activities.db`. Re-run it whenever you want fresh content.

### 4. Start the backend

```bash
make dev-backend
# or: cd backend && go run ./cmd/server -db ../activities.db
# Listens on http://localhost:8080
```

### 5. Start the frontend (development)

In a second terminal:

```bash
make dev-frontend
# or: cd reddy-frontend && ng serve
# Opens http://localhost:4200 — API calls proxy to :8080
```

---

## Production build

Build a single Docker image containing the Go binary and compiled Angular assets:

```bash
make docker-build
docker run --rm -p 8080:8080 -v $(pwd)/data:/app/data reddy:latest \
  -db /app/data/activities.db
```

See **`DEPLOY.md`** for full GCP Cloud Run deployment instructions, including
persistent storage via Cloud Storage and scheduled collection via Cloud Scheduler.

---

## Project structure

```
Reddy/
├── backend/
│   ├── cmd/collector/      # CLI: fetch activities via MCP
│   ├── cmd/server/         # HTTP API + Angular static file server
│   └── internal/
│       ├── collector/      # MCP client, search, text parsing
│       ├── models/         # Activity struct
│       └── store/          # SQLite persistence
├── reddy-frontend/
│   └── src/app/
│       ├── components/     # ActivitiesList, ActivityDetail
│       └── services/       # ActivityService (HTTP client)
├── Dockerfile              # Multi-stage: node → go → distroless
├── Makefile                # Common dev/build commands
├── DEPLOY.md               # GCP Cloud Run deployment guide
└── README.md               # This file
```

---

## API

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/activities` | List activities (`?search=`, `?tag=`) |
| `GET` | `/api/activities/:id` | Get a single activity |
| `POST` | `/api/collect` | Trigger collection asynchronously |

---

## Makefile targets

```
make dev-backend     Run the Go server locally
make dev-frontend    Run ng serve with API proxy
make collect         Run the MCP collector once
make build-frontend  ng build --configuration=production
make build-backend   go build ./...
make docker-build    Build the production Docker image
```
