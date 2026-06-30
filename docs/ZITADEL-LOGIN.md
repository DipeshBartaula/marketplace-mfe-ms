# ZITADEL Setup for BFF Session Auth

This project uses a BFF-managed session cookie flow:

- browser logs in through the BFF
- BFF handles OIDC Authorization Code + PKCE with ZITADEL
- browser stores only `__Host-sid` and `csrf` cookies
- MFEs call the BFF with `credentials: include`
- BFF calls backend services on behalf of the user

No browser bearer token storage is used.

## 1) Create the ZITADEL Application

Create one application for the BFF login flow with these settings:

- Type: `Web`
- Response Type: `Code`
- Grant Type: `Authorization Code`
- Authentication Method: `Private Key JWT`
- PKCE: enabled
- Redirect URI: `http://localhost:8080/auth/callback`
- Post logout redirect URI: `http://localhost:7000/`

After saving the app:

1. open the `KEYS` section
2. create a new key
3. download or copy the private key
4. copy the `Client ID`
5. copy the `Key ID`

## 2) BFF Environment

Set `backends/bff/.env` like this:

```env
PORT=8080

OIDC_ISSUER_URL=https://<your-zitadel-domain>
OIDC_CLIENT_ID=<client-id>
OIDC_TOKEN_AUTH_METHOD=private_key_jwt
OIDC_PRIVATE_KEY_ID=<key-id>
OIDC_PRIVATE_KEY=-----BEGIN RSA PRIVATE KEY-----\n...\n-----END RSA PRIVATE KEY-----
OIDC_REDIRECT_URL=http://localhost:8080/auth/callback
OIDC_POST_LOGOUT_REDIRECT_URL=http://localhost:7000/
OIDC_STATE_SIGNING_SECRET=<long-random-secret>

SESSION_IDLE_TTL=30m
SESSION_ABSOLUTE_TTL=24h
SESSION_COOKIE_SECURE=false
DEFAULT_RETURN_TO=http://localhost:7000/listings

ALLOWED_ORIGINS=http://localhost:7000,http://localhost:7001,http://localhost:7002,http://localhost:7003

REDIS_ADDR=localhost:6379

PROFILE_SERVICE_BASE_URL=http://localhost:8081
INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_SECRET=<long-random-secret>

HTTP_CLIENT_TIMEOUT=5s
```

Notes:

- `OIDC_PRIVATE_KEY` must be a single-line env value with `\n` escapes
- copy the full key including `BEGIN` and `END`
- for plain local HTTP, use `SESSION_COOKIE_SECURE=false`
- for HTTPS environments, set `SESSION_COOKIE_SECURE=true`

### Generate `OIDC_STATE_SIGNING_SECRET`

Use this command:

```bash
openssl rand -base64 48 | tr '+/' '-_' | tr -d '\n'
```

## 3) Profile-service Environment

Set `backends/profile-service/.env` like this:

```env
PORT=8081

AUTH_MODE=internal
INTERNAL_JWT_ISSUER=bff
INTERNAL_JWT_AUDIENCE=profile-service
INTERNAL_JWT_SECRET=<same-as-bff>
```

`INTERNAL_JWT_SECRET` must be the exact same value in:

- `backends/bff/.env`
- `backends/profile-service/.env`

This secret is different from `OIDC_STATE_SIGNING_SECRET`.

- `OIDC_STATE_SIGNING_SECRET` protects the browser login flow in the BFF
- `INTERNAL_JWT_SECRET` is used when the BFF signs fallback internal JWTs for backend-to-backend calls

You can generate `INTERNAL_JWT_SECRET` with:

```bash
openssl rand -base64 48 | tr '+/' '-_' | tr -d '\n'
```

## 4) What Happens During Login

1. Shell or MFE redirects user to `GET /auth/login` on the BFF.
2. BFF creates signed login state and PKCE cookies, then redirects to ZITADEL.
3. User logs in on ZITADEL.
4. ZITADEL redirects back to `http://localhost:8080/auth/callback`.
5. BFF validates state, exchanges the code, creates a Redis-backed session, and sets:
   - `__Host-sid`
   - `csrf`
6. Browser then calls BFF APIs using cookies only.

## 5) Local Verification

1. Start Redis, `profile-service`, and `bff`.
2. Open the shell app at `http://localhost:7000`.
3. Trigger login.
4. Complete login in ZITADEL.
5. Confirm the browser has:
   - `__Host-sid`
   - `csrf`
6. Confirm `GET /api/v1/account/me` returns `200`.

## 6) Common Problems

- Redirect URI in ZITADEL does not exactly match `OIDC_REDIRECT_URL`
- Post logout redirect URI does not exactly match `OIDC_POST_LOGOUT_REDIRECT_URL`
- `OIDC_PRIVATE_KEY_ID` does not match the key created in ZITADEL
- `OIDC_PRIVATE_KEY` is pasted without `\n` escapes
- `SESSION_COOKIE_SECURE=true` while testing on plain `http://localhost`
- `INTERNAL_JWT_SECRET` differs between BFF and `profile-service`

## 7) Profile updates (Save on account page)

Saving profile edits from `/account` requires a ZITADEL service user PAT in `backends/bff/.env`.
Each developer should create their own service user and PAT.

See: [`ZITADEL-PROFILE-UPDATES.md`](ZITADEL-PROFILE-UPDATES.md)
