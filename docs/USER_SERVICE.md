# User Service (ZITADEL + SQLite, DDD)

This **User Service** provides an application-facing API to fetch user details from **ZITADEL** and persists a cached copy in **SQLite**.

It supports two primary flows:

1. **End user**: fetch *their own* details via the OIDC **UserInfo** endpoint using their `access_token`.
2. **Admin**: fetch *any user’s* details via the ZITADEL **User v2 API** using a **service account** (client credentials).

The service also validates incoming JWTs locally (OIDC discovery + JWKS) before executing any authenticated request.

Related repo docs:
- ZITADEL notes: `docs/ZITADEL.md`
- Keycloak notes (similar flow): `docs/KEYCLOAK.md`

---

## API

### `GET /healthz` (no auth)

Liveness endpoint.

### `GET /v1/me` (auth)

Returns the caller’s user details from ZITADEL (`userinfo_endpoint`) and upserts the record into SQLite.

Auth:
- Requires `Authorization: Bearer <access_token>`
- Token is validated locally (signature, `iss`, `exp`, optional `aud`)

### `GET /v1/users/{user_id}` (auth + admin)

Returns **any** user’s details from ZITADEL (`GET /v2/users/{user_id}`) using a service-account token (client credentials), and upserts the record into SQLite.

Auth:
- Requires `Authorization: Bearer <access_token>`
- Requires `scope` to include `ADMIN_SCOPE` (default `user-service:admin`)
- Requires service account credentials to be configured (`ZITADEL_SERVICE_CLIENT_ID` + `ZITADEL_SERVICE_CLIENT_SECRET`)

OpenAPI:
- `docs/USER_SERVICE.openapi.yaml`

---

## Configuration

Environment variables:

| Env var | Required | Default | Description |
|---|---:|---|---|
| `PORT` | no | `8081` | HTTP port |
| `ISSUER_URL` | yes | - | ZITADEL issuer URL (used for discovery + JWT validation) |
| `AUDIENCE` | no | - | If set, validates JWT `aud` contains this value |
| `ADMIN_SCOPE` | no | `user-service:admin` | Scope required for admin endpoint |
| `SQLITE_PATH` | no | `./data/user-service.db` | SQLite database file |
| `JWKS_REFRESH_INTERVAL` | no | `15m` | JWKS refresh interval |
| `ZITADEL_SERVICE_CLIENT_ID` | admin only | - | Service account client ID for ZITADEL APIs |
| `ZITADEL_SERVICE_CLIENT_SECRET` | admin only | - | Service account client secret |
| `ZITADEL_SERVICE_SCOPES` | admin only | `openid profile urn:zitadel:iam:org:project:id:zitadel:aud` | Scopes for client-credentials token (must include the reserved audience scope to access ZITADEL APIs) |

Notes:
- The **admin** endpoint (`/v1/users/{user_id}`) will return `500 admin_not_configured` if the service account env vars are missing.
- ZITADEL’s `userinfo_endpoint` and `token_endpoint` are discovered from `${ISSUER_URL}/.well-known/openid-configuration`.

---

## SQLite schema (MVP)

On startup the service runs a simple migration creating:

- `users` table (keyed by `id`)

This is used as a cache/audit trail for user details that were fetched from ZITADEL.

---

## DDD folder structure

This service follows a small DDD-inspired layout:

- `user-services/internal/user/domain` — entities/value objects (e.g., `User`)
- `user-services/internal/user/application` — use cases (e.g., `GetMe`, `GetUserByIDAdmin`)
- `user-services/internal/user/infrastructure` — external systems (ZITADEL, JWT verification, SQLite)
- `user-services/internal/user/interfaces` — delivery mechanism (HTTP handlers)

---

## Run locally

From repo root:

```bash
cd user-services

ISSUER_URL="https://<your-zitadel-domain>" \
go run ./cmd/user-service
```

Admin-enabled run:

```bash
cd user-services

ISSUER_URL="https://<your-zitadel-domain>" \
ZITADEL_SERVICE_CLIENT_ID="<service-account-client-id>" \
ZITADEL_SERVICE_CLIENT_SECRET="<service-account-client-secret>" \
go run ./cmd/user-service
```

---

## Quick test (curl)

```bash
TOKEN="<paste-user-access-token>"

curl -sS http://localhost:8081/healthz
curl -sS -H "Authorization: Bearer $TOKEN" http://localhost:8081/v1/me
```

Admin fetch:

```bash
USER_ID="<zitadel-user-id>"
curl -sS -H "Authorization: Bearer $TOKEN" http://localhost:8081/v1/users/$USER_ID
```

---

## Troubleshooting

- `401 invalid_token`
  - `ISSUER_URL` must match discovery `issuer`
  - token must be unexpired (`exp`)
  - if you set `AUDIENCE`, ensure `aud` contains it
- `403 forbidden`
  - token `scope` missing `ADMIN_SCOPE`
- `502 zitadel_error`
  - user token lacks required scopes for userinfo claims
  - service account token lacks permissions/audience to access `/v2/users/{id}`
  - check `ZITADEL_SERVICE_SCOPES` includes `urn:zitadel:iam:org:project:id:zitadel:aud`
