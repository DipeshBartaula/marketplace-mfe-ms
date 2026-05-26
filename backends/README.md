# Backends Run Guide

This repo currently has two backend services:

- `profile-service` (domain service) on `http://localhost:8081`
- `bff` (gateway/BFF) on `http://localhost:8080`

It also includes one backend infrastructure dependency in Docker:

- `redis` on `localhost:6379`

`bff` depends on `profile-service`, so start `profile-service` first.

## Prerequisites

- Go `1.26+`
- Docker Engine + Docker Compose (for containerized run)
- ZITADEL issuer URL and audience values
- Login/token setup guide: [`docs/ZITADEL-LOGIN.md`]

## 1) Create local env files

Create local `.env` files from templates:

```bash
cp backends/profile-service/.env.example backends/profile-service/.env
cp backends/bff/.env.example backends/bff/.env
```

Update values in both files for the new session-based flow:

- `backends/bff/.env`:
  - `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`
  - `OIDC_REDIRECT_URL`, `OIDC_POST_LOGOUT_REDIRECT_URL`
  - `INTERNAL_JWT_SECRET`
  - `PROFILE_SERVICE_BASE_URL=http://localhost:8081`
  - `REDIS_ADDR=localhost:6379`
- `backends/profile-service/.env`:
  - `AUTH_MODE=internal`
  - `INTERNAL_JWT_ISSUER=bff`
  - `INTERNAL_JWT_AUDIENCE=profile-service`
  - `INTERNAL_JWT_SECRET` (same as BFF)

Note: `__Host-sid` cookie requires `Secure`. Use HTTPS in local/dev, or temporarily set `SESSION_COOKIE_SECURE=false` only for local debugging.

## 2) Quick start (Makefile, zsh/bash)

From repo root:

```bash
make dev-backends
```

Individual services:

```bash
make dev-profile
make dev-bff
```

## 2b) Quick start with Docker

From repo root:

```bash
make docker-backends-up
```

Then verify:

```bash
curl http://localhost:8081/healthz
curl http://localhost:8080/healthz
```

Optional Redis connectivity check:

```bash
docker compose -f backends/docker-compose.yml exec redis redis-cli ping
```

Useful commands:

```bash
make docker-backends-logs
make docker-backends-down
make docker-backends-build
```

For a detailed Docker guide and instructions to add new backend services to Docker Compose, see:

- [backends/DOCKER.md]

## 3) Run services manually (zsh/bash)

Terminal 1:

```bash
cd backends/profile-service
set -a; source .env; set +a
go run ./cmd/server
```

Terminal 2:

```bash
cd backends/bff
set -a; source .env; set +a
go run ./cmd/server
```

## 4) Run services (fish)

Terminal 1:

```fish
cd backends/profile-service
set -x PORT 8081
set -x OIDC_ISSUER_URL https://<your-zitadel-domain>
set -x OIDC_AUDIENCE profile-api
go run ./cmd/server
```

Terminal 2:

```fish
cd backends/bff
set -x PORT 8080
set -x OIDC_ISSUER_URL https://<your-zitadel-domain>
set -x OIDC_AUDIENCE bff-api
set -x PROFILE_SERVICE_BASE_URL http://localhost:8081
set -x HTTP_CLIENT_TIMEOUT 5s
go run ./cmd/server
```

## 5) Run services (Windows PowerShell)

Terminal 1:

```powershell
cd backends/profile-service
$env:PORT="8081"
$env:OIDC_ISSUER_URL="https://<your-zitadel-domain>"
$env:OIDC_AUDIENCE="profile-api"
go run ./cmd/server
```

Terminal 2:

```powershell
cd backends/bff
$env:PORT="8080"
$env:OIDC_ISSUER_URL="https://<your-zitadel-domain>"
$env:OIDC_AUDIENCE="bff-api"
$env:PROFILE_SERVICE_BASE_URL="http://localhost:8081"
$env:HTTP_CLIENT_TIMEOUT="5s"
go run ./cmd/server
```

## 6) Run services (Windows CMD)

Terminal 1:

```bat
cd backends\profile-service
set PORT=8081
set OIDC_ISSUER_URL=https://<your-zitadel-domain>
set OIDC_AUDIENCE=profile-api
go run ./cmd/server
```

Terminal 2:

```bat
cd backends\bff
set PORT=8080
set OIDC_ISSUER_URL=https://<your-zitadel-domain>
set OIDC_AUDIENCE=bff-api
set PROFILE_SERVICE_BASE_URL=http://localhost:8081
set HTTP_CLIENT_TIMEOUT=5s
go run ./cmd/server
```

## 7) Verify services

Check public endpoints:

```bash
curl http://localhost:8081/healthz
curl http://localhost:8080/healthz
```

`/api/v1/account/me` on BFF requires a valid `__Host-sid` session cookie.

## 8) Run tests

```bash
cd backends/profile-service && go test ./...
cd backends/bff && go test ./...
```

Or from repo root:

```bash
make test-backends
```
