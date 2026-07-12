# Hermes Backend

Go backend service for [Hermes Agent](https://github.com/NousResearch/hermes-agent) — a single binary that proxies chat/sessions/cron, manages Mega.nz files via rclone, monitors VPS resources, and streams real-time updates via WebSocket.

Built for mobile: your Android app talks to this, and this talks to Hermes.

## Features

| Module | What |
|---|---|
| **Hermes Proxy** | Chat (SSE streaming), session list/detail, cron job management — all proxied to Hermes API Server (`:8642`) |
| **File Management** | List, download, and share Mega.nz files via rclone (`lsjson` / `cat` / `link`) |
| **VPS Monitor** | CPU, RAM, disk, load average — collected every 30s with 24h ring buffer history |
| **Log Tailing** | Read and tail Hermes gateway logs |
| **WebSocket** | Real-time push for monitor updates and cron completions |
| **Session Reader** | Read-only access to Hermes `state.db` (SQLite) for session history |
| **Auth** | API key via `X-API-Key` header — single-user design |

## API

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `GET` | `/api/health` | No | Backend + Hermes + rclone status |
| `POST` | `/api/chat` | Yes | SSE stream → Hermes chat |
| `GET` | `/api/sessions` | Yes | List recent sessions |
| `GET` | `/api/sessions/{id}` | Yes | Session details + messages |
| `GET` | `/api/cron` | Yes | List cron jobs |
| `POST` | `/api/cron/{id}/{action}` | Yes | Pause / resume / trigger cron |
| `GET` | `/api/files?path=` | Yes | List Mega directory |
| `GET` | `/api/files/download?path=` | Yes | Download file stream |
| `GET` | `/api/files/link?path=` | Yes | Get public share link |
| `GET` | `/api/monitor/current` | Yes | Live CPU/RAM/disk |
| `GET` | `/api/monitor/history` | Yes | 24h ring buffer |
| `GET` | `/api/logs?tail=50` | Yes | Hermes log tail |
| `WS` | `/ws` | Yes | Real-time push |
| `GET` | `/api/config` | Yes | Read-only config |

## Quick Start

```bash
# Clone
git clone git@github.com:nuanxue-agent/hermes-backend.git
cd hermes-backend

# Copy and edit config
cp config.example.json config.json
# Edit: set api_key, hermes_url, rclone_path, state_db_path

# Build (CGO required for SQLite)
CGO_ENABLED=1 go build -ldflags="-s -w" -o hermes-backend .

# Run
./hermes-backend
```

## Configuration

Copy `config.example.json` → `config.json`:

| Key | Description |
|---|---|
| `port` | HTTP listen port (default: `8080`) |
| `api_key` | API key for auth — set to a strong random string |
| `hermes_url` | Hermes API server URL (default: `http://127.0.0.1:8642`) |
| `rclone_path` | Path to rclone binary |
| `rclone_remote` | Rclone remote name (default: `mega:`) |
| `state_db_path` | Path to Hermes `state.db` for session reader |
| `hermes_log_path` | Path to Hermes gateway log |
| `monitor_interval_seconds` | Monitor collection interval (default: `30`) |
| `history_hours` | How long to keep monitor history (default: `24`) |
| `max_log_lines` | Max log lines in ring buffer (default: `500`) |

## Running Tests

```bash
# Pure Go packages (no CGO)
CGO_ENABLED=0 go test ./internal/auth/ ./internal/files/ ./internal/logs/   ./internal/monitor/ ./internal/proxy/ ./internal/ws/ -count=1 -v

# DB package (needs CGO for SQLite)
CGO_ENABLED=1 go test ./internal/db/ -count=1 -v

# Root package (HTTP handlers)
go test . -count=1 -v

# Run everything
go test ./... -count=1
```

## Docker / Podman

```bash
# Build
podman build -t hermes-backend -f Containerfile .

# Run
podman run -p 8080:8080   -v ./config.json:/etc/hermes-backend/config.json   hermes-backend
```

## Singularity

```bash
# Build
singularity build hermes-backend.sif Singularity.def

# Run
singularity instance start --bind config.json:/etc/hermes-backend/config.json   hermes-backend.sif backend
```

## Deploy with Cloudflare Tunnel

No open ports on the VPS:

```bash
# Install cloudflared
curl -L https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64 -o cloudflared
chmod +x cloudflared

# Create tunnel
cloudflared tunnel create hermes-backend
cloudflared tunnel route dns hermes-backend api.yourdomain.com

# Run
cloudflared tunnel run hermes-backend --url http://localhost:8080
```

Your mobile app connects to `https://api.yourdomain.com` — Cloudflare handles HTTPS, DDoS protection, and routing.

## Technology

- **Go 1.23** — stdlib-first, minimal dependencies
- **gopsutil** — CPU/RAM/disk monitoring
- **go-sqlite3** — reading Hermes state.db
- **nhooyr.io/websocket** — WebSocket server
- **rclone** — Mega.nz file management (external binary)
- **cloudflared** — Cloudflare Tunnel for secure access

## License

MIT
