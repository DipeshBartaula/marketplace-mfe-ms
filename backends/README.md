# Backends Run Guide

Backend services:

- `profile-service` on `http://localhost:8081`
- `bff` on `http://localhost:8080`
- `chat-service` on `http://localhost:8082`
- `redis` (dependency) on `localhost:6379`

`bff` depends on `profile-service` and Redis.

## Prerequisites

- Go `1.26+`
- Docker Engine + Docker Compose
- ZITADEL tenant + app for BFF login
- Auth setup guide: [`docs/ZITADEL-LOGIN.md`]

## 1) Create env files

```bash
cp backends/profile-service/.env.example backends/profile-service/.env
cp backends/bff/.env.example backends/bff/.env
cp backends/chat-service/.env.example backends/chat-service/.env
```

`backends/bff/.env` required:

- `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`
- `OIDC_REDIRECT_URL`, `OIDC_POST_LOGOUT_REDIRECT_URL`
- `OIDC_STATE_SIGNING_SECRET`
- `OIDC_TOKEN_AUTH_METHOD`:
  - `client_secret_post`: set `OIDC_CLIENT_SECRET`
  - `private_key_jwt`: set `OIDC_PRIVATE_KEY_ID`, `OIDC_PRIVATE_KEY`
- `INTERNAL_JWT_SECRET`
- `PROFILE_SERVICE_BASE_URL=http://localhost:8081`
- `REDIS_ADDR=localhost:6379`

`backends/profile-service/.env` required:

- `AUTH_MODE=internal`
- `INTERNAL_JWT_ISSUER=bff`
- `INTERNAL_JWT_AUDIENCE=profile-service`
- `INTERNAL_JWT_SECRET` (same as BFF)

`backends/chat-service/.env` optional overrides:

- `PORT` default `8082`
- `ALLOWED_ORIGINS` for browser websocket origins
- `WS_ALLOW_ALL_ORIGINS=false` by default

Local HTTP note: set `SESSION_COOKIE_SECURE=false` for localhost without HTTPS.

## 2) Run with Make

From repo root:

```bash
make dev-backends
```

Or per service:

```bash
make dev-profile
make dev-bff
make dev-chat
```

## 3) Run with Docker

```bash
make docker-backends-up
curl http://localhost:8081/healthz
curl http://localhost:8080/healthz
curl http://localhost:8082/healthz
```

More Docker details:

- [`docs/DOCKER.md`]

## 4) Run manually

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

Terminal 3:

```bash
cd backends/chat-service
set -a; source .env; set +a
go run ./cmd/server
```

## 5) Verify auth flow

1. Open shell app (`http://localhost:7000`).
2. Login via BFF (`/auth/login`).
3. Ensure `__Host-sid` and `csrf` cookies exist.
4. Call `GET /api/v1/account/me` and expect `200`.

## 6) Run tests

```bash
cd backends/profile-service && go test ./...
cd backends/bff && go test ./...
cd backends/chat-service && go test ./...
```

Or from repo root:

```bash
make test-backends
```
