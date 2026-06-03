# Meldbox

Meldbox is a small self-hosted shared paste buffer for trusted groups. It is meant for snippets, commands, notes, logs, config fragments, and temporary text that should be easy to push through a browser or `curl`.

## Status

MVP implementation:

- Go backend with `net/http` and `chi`
- OpenAPI-described API
- SQLite storage for paste metadata and bodies
- Cookie-session UI auth with CSRF protection
- Role-scoped API keys via `X-API-Key`
- Server-rendered UI using the `templ` runtime
- HTMX for UI partial updates
- Alpine.js for copy button state
- TailwindCSS styling
- Docker, compose, systemd, Caddy, Ansible, Terraform examples

## Quick Start

Create a bcrypt password hash:

```sh
go run ./cmd/meldbox-hash 'change-me'
```

Create `.env`:

```sh
MELDBOX_BASE_URL=http://localhost:8080
MELDBOX_UI_USERNAME=admin
MELDBOX_UI_PASSWORD_HASH=$2a$12$replace-with-bcrypt-hash
MELDBOX_SESSION_SECRET=replace-with-at-least-32-random-bytes
MELDBOX_API_KEY_READ=read-local-secret
MELDBOX_API_KEY_WRITE=write-local-secret
MELDBOX_API_KEY_ADMIN=admin-local-secret
MELDBOX_COOKIE_SECURE=false
```

Run:

```sh
docker compose up --build
```

Open `http://localhost:8080`.

## Curl Usage

Create a paste from a file:

```sh
curl -H "X-API-Key: $MELDBOX_WRITE_KEY" \
  -H "X-Meldbox-TTL: 24h" \
  -H "X-Meldbox-Title: config.toml" \
  --data-binary @config.toml \
  http://localhost:8080/api/pastes
```

Create a burn-after-read paste:

```sh
printf 'secret note' | curl -H "X-API-Key: $MELDBOX_WRITE_KEY" \
  -H "X-Meldbox-Burn-After-Read: true" \
  --data-binary @- \
  http://localhost:8080/api/pastes
```

Read raw text:

```sh
curl -H "X-API-Key: $MELDBOX_READ_KEY" http://localhost:8080/raw/PASTE_ID
```

## API

The OpenAPI spec is in `openapi/meldbox.yaml`.

Core endpoints:

- `POST /api/pastes`
- `GET /api/pastes`
- `GET /api/pastes/{id}`
- `GET /api/pastes/{id}/metadata`
- `DELETE /api/pastes/{id}`
- `GET /raw/{id}`
- `GET /healthz`
- `GET /readyz`
- `GET /version`

## Configuration

Important environment variables:

- `MELDBOX_ADDR`, default `:8080`
- `MELDBOX_BASE_URL`, used for response URLs
- `MELDBOX_DATA_DIR`, default `/var/lib/meldbox`
- `MELDBOX_SQLITE_PATH`, default `/var/lib/meldbox/meldbox.db`
- `MELDBOX_MAX_PASTE_BYTES`, default `1048576`
- `MELDBOX_DEFAULT_TTL`, optional Go duration like `24h`
- `MELDBOX_MAX_TTL`, optional Go duration
- `MELDBOX_DEFAULT_VISIBILITY`, default `private`
- `MELDBOX_UI_USERNAME`
- `MELDBOX_UI_PASSWORD_HASH`
- `MELDBOX_SESSION_SECRET`
- `MELDBOX_API_KEY_READ`
- `MELDBOX_API_KEY_WRITE`
- `MELDBOX_API_KEY_ADMIN`
- `MELDBOX_ENABLE_METRICS`, default `false`
- `MELDBOX_RATE_LIMIT_ENABLED`, default `true`
- `MELDBOX_LOG_FORMAT`, default `json`

## Security

Meldbox assumes HTTPS is terminated by a reverse proxy such as Caddy.

Implemented defaults:

- Constant-time API key and username comparison
- bcrypt UI password verification
- Signed HTTP-only session cookie
- CSRF token on browser mutations
- Request size limits
- Escaped HTML paste rendering
- Raw text served as `text/plain`
- CORS disabled by default
- Security headers including CSP, `nosniff`, and referrer policy
- Paste body and secrets are not logged

## Deployment

Artifacts:

- `Dockerfile`
- `docker-compose.yml`
- `deploy/systemd/meldbox.service`
- `deploy/caddy/Caddyfile`
- `deploy/ansible`
- `deploy/terraform`

For homelab integration, mirror the Ansible and Terraform examples into `/root/projects/devops/ansible/meldbox` and `/root/projects/devops/terraform/meldbox`.

## Development

```sh
npm install
npm run vendor
npm run build:css
go test ./...
go run ./cmd/meldbox
```

## Operations

- Liveness: `/healthz`
- Readiness: `/readyz`
- Version: `/version`
- Metrics: `/metrics` when enabled

Read `docs/backup-restore.md` and `docs/upgrade.md` before production upgrades.
