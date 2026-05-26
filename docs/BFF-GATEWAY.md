# BFF Gateway Guide

This document explains the purpose of the BFF in this repository, how it interacts with microfrontends and microservices, and how to add new services behind the gateway.

## 1) What the BFF is in this repo

`backends/bff` is the frontend-facing gateway.

It is responsible for:

- exposing stable, frontend-friendly APIs under `/api/v1/*`
- validating session cookies from clients
- forwarding calls to downstream microservices
- normalizing errors and response shapes for frontend use
- hiding internal service topology from MFEs

It is not responsible for domain data ownership or persistence.

## 2) How BFF works with microfrontends

Current flow from microfrontend to backend:

1. A microfrontend (mounted by app shell) calls BFF route (for example `GET /api/v1/account/me`).
2. BFF auth middleware validates `__Host-sid` cookie session.
3. On success, BFF handler calls a typed downstream client.
4. Downstream service returns domain response.
5. BFF returns normalized JSON to frontend.

Why this pattern:

- frontend teams call one gateway instead of many services
- service URLs and contracts can evolve behind BFF
- authentication and cross-cutting concerns stay centralized

## 3) How BFF works with microservices

Current implementation uses a typed downstream client boundary per domain.

Example already present:

- BFF route: `/api/v1/account/me`
- BFF client adapter: `internal/clients/profile/client.go`
- Downstream service route: `/me` in `profile-service`

Important current behavior:

- BFF mints or exchanges service-scoped downstream token.
- Downstream services validate service-scoped token independently.

## 4) Current BFF structure

- `cmd/server`: process bootstrap, HTTP server, graceful shutdown
- `internal/config`: env loading + validation
- `internal/oidcclient`: OIDC login/token exchange integration
- `internal/auth`: claims model + context helpers
- `internal/http/errors.go` + `internal/http/middleware.go`: shared HTTP concerns
- `internal/http/handler/<domain>.go`: domain handlers
- `internal/http/router/<domain>.go`: domain route registration
- `internal/http/router/router.go`: router composition + middleware setup
- `internal/clients/<service>`: typed outbound clients per downstream domain
- `api/openapi.yaml`: BFF contract source for frontend-facing endpoints

## 5) Add a new service behind the gateway

Use this sequence for every new domain service integration.

### Step 1: Define frontend-facing contract in BFF

- Add/extend endpoint in `backends/bff/api/openapi.yaml`.
- Keep endpoint names and payloads frontend-friendly.

### Step 2: Add typed downstream client

- Create `backends/bff/internal/clients/<newservice>/client.go`.
- Define:
  - request/response structs
  - `Client` interface
  - `HTTPClient` implementation
- Resolve service-scoped downstream token when user context is required.

### Step 3: Add BFF handlers and routes

- Add handler file in `backends/bff/internal/http/handler/<domain>.go`.
- Add route file in `backends/bff/internal/http/router/<domain>.go`.
- Register protected routes under `/api/v1` and apply auth middleware in the route registrar.

### Step 4: Wire dependencies in server bootstrap

- Create concrete downstream client in `backends/bff/cmd/server/main.go`.
- Inject into `internal/http/router.Dependencies`.

### Step 5: Add configuration

- Add `*_SERVICE_BASE_URL` (and other required settings) in:
  - `internal/config/config.go`
  - `internal/config/config_test.go`
  - `.env.example`

### Step 6: Add tests

- Unit tests for new client behavior.
- Handler/route tests in `backends/bff/internal/http/router/router_test.go` for success + error mapping.
- Auth-protected route tests.

### Step 7: Keep service boundaries clean

- Domain logic stays in downstream microservice.
- BFF should only orchestrate, map, and shape data for frontend.

## 6) Route and contract conventions

Follow these conventions when adding BFF APIs:

- Prefix frontend-facing APIs with `/api/v1`.
- Use noun-based paths grouped by domain (for example `/account`, `/listings`, `/messages`).
- Keep error body consistent:
  - `{ "code": "...", "message": "...", "requestId": "..." }`
- Surface downstream failures as stable BFF-level errors (do not leak internals).

## 7) Operational checklist for new gateway integrations

Before merging new service integration, verify:

- BFF and service both start with their `.env` files.
- `go test ./...` passes in both service repos/folders.
- Protected route returns:
  - `401` without valid session cookie
  - success with valid session cookie + CSRF for mutating routes
- OpenAPI reflects implemented BFF routes.
- BFF does not contain service-owned business logic.
