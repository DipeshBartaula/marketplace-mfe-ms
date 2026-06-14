# Backend Docker Guide

This repo includes Docker support for backend services in:

- `backends/profile-service`
- `backends/bff`
- `redis` (infrastructure service via image)

Compose file:

- `backends/docker-compose.yml`

## Run with Docker

1. Create local env files:

```bash
cp backends/profile-service/.env.example backends/profile-service/.env
cp backends/bff/.env.example backends/bff/.env
```

2. Set required values:

- `backends/bff/.env`:
  - `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID`
  - `OIDC_REDIRECT_URL`, `OIDC_POST_LOGOUT_REDIRECT_URL`
  - `OIDC_STATE_SIGNING_SECRET`
  - `OIDC_TOKEN_AUTH_METHOD`:
    - `client_secret_post`: set `OIDC_CLIENT_SECRET`
    - `private_key_jwt`: set `OIDC_PRIVATE_KEY_ID` and `OIDC_PRIVATE_KEY`
  - `INTERNAL_JWT_SECRET`
- `backends/profile-service/.env`:
  - `AUTH_MODE=internal`
  - `INTERNAL_JWT_SECRET` (must match BFF)

If you use `__Host-sid`, keep `SESSION_COOKIE_SECURE=true` and run HTTPS. For local HTTP-only debugging, temporarily set `SESSION_COOKIE_SECURE=false`.

3. Start containers from repo root:

```bash
make docker-backends-up
```

4. Verify services:

```bash
curl http://localhost:8081/healthz
curl http://localhost:8080/healthz
```

Optional Redis check:

```bash
docker compose -f backends/docker-compose.yml exec redis redis-cli ping
```

5. Tail logs or stop:

```bash
make docker-backends-logs
make docker-backends-down
```

## Redis connection details

- From host machine: `redis://localhost:6379`
- From another container in this compose project: `redis://redis:6379`

Redis data is persisted in the named volume `redis-data`.

## How to add a new backend service to Docker

Follow this checklist whenever a new backend is added under `backends/<service-name>`.

1. Add a `Dockerfile` in `backends/<service-name>/`.
2. Add a service block in `backends/docker-compose.yml`.
3. Add a `.env.example` (and local `.env`) for runtime config.
4. If another service depends on it, use the Compose service name for internal URLs (for example `http://<service-name>:<port>`).
5. Document exposed host ports in `backends/README.md`.

For third-party infrastructure containers (like Redis), no Dockerfile is required. Add an `image:`-based service block with any needed `volumes`, `ports`, and `healthcheck`.

### Dockerfile template (Go services)

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/service ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/service /app/service
EXPOSE 8082
USER nonroot:nonroot
ENTRYPOINT ["/app/service"]
```

### Compose service template

Add this under `services:` in `backends/docker-compose.yml`:

```yaml
my-service:
  build:
    context: ./my-service
    dockerfile: Dockerfile
  env_file:
    - ./my-service/.env
  ports:
    - "8082:8082"
  restart: unless-stopped
```

### Dependency wiring example

If `bff` needs the new service, set the downstream URL using the Compose DNS name:

```yaml
bff:
  environment:
    MY_SERVICE_BASE_URL: http://my-service:8082
```

Use `depends_on` when startup ordering matters:

```yaml
bff:
  depends_on:
    - my-service
```
