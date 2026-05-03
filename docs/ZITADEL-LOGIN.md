# ZITADEL Login Guide (PKCE + Auth Code)

This guide explains how to log in with ZITADEL and call our BFF.

It covers:

- ZITADEL application setup
- Postman OAuth2 setup (Authorization Code + PKCE)
- Frontend setup (App Shell)
- Manual PKCE/Auth Code flow for debugging

## 1) Required ZITADEL Applications

Create these applications in your ZITADEL project:

1. `marketplace-shell` (type: **User Agent**)
2. `bff-api` (type: **API**)
3. `profile-api` (type: **API**)

Why both User Agent + API:

- User Agent app is for browser login (interactive OIDC)
- API apps provide backend resource audiences validated by services

## 2) User Agent App Settings

Set in the `marketplace-shell` app:

- Application Type: `User Agent`
- Response Type: `Code`
- Grant Type: `Authorization Code`
- Authentication Method: `None`
- PKCE: enabled

Redirect URIs:

- Frontend callback: `http://localhost:7000/auth/callback`
- Postman callback: `https://oauth.pstmn.io/v1/callback`

Post logout redirect URI:

- `http://localhost:7000/`

Note:

- For localhost + http, enable development mode in redirect settings.
- Redirect URI matching is exact. The value sent by client must be present in ZITADEL with the same scheme/host/path (including trailing slash behavior).
- If you test both frontend and Postman, add both redirect URIs in the same User Agent app.

## 3) Backend Env Mapping

### BFF (`backends/bff/.env`)

```env
OIDC_ISSUER_URL=https://<your-zitadel-domain>
OIDC_AUDIENCE=bff-api
PROFILE_SERVICE_BASE_URL=http://localhost:8081
```

### profile-service (`backends/profile-service/.env`)

```env
OIDC_ISSUER_URL=https://<your-zitadel-domain>
OIDC_AUDIENCE=profile-api
```

Current implementation note:

- BFF forwards the same user token to profile-service.
- For quick local testing, use the same audience in both services, or configure token audiences so both services can validate.

## 4) Postman: Get Access Token (Auth Code + PKCE)

In Postman request Authorization tab:

- Type: `OAuth 2.0`
- Grant Type: `Authorization Code (With PKCE)`
- Auth URL: `https://<your-zitadel-domain>/oauth/v2/authorize`
- Access Token URL: `https://<your-zitadel-domain>/oauth/v2/token`
- Client ID: `<marketplace-shell-client-id>`
- Callback URL: `https://oauth.pstmn.io/v1/callback`
- Code Challenge Method: `S256`
- Client Authentication: `Send client credentials in body` = off (public client)
- Scope: `openid profile email`

Then:

1. Click `Get New Access Token`
2. Complete login in browser
3. Click `Use Token`
4. Call BFF endpoint:

```http
GET http://localhost:8080/api/v1/account/me
Authorization: Bearer <access_token>
```

Important:

- The Postman callback URL must be configured in ZITADEL `Redirect Settings`.
- If you instead use `http://localhost:7000/auth/callback` in Postman, that exact value must be configured in ZITADEL as well.

## 5) Frontend Login (App Shell)

Recommended: use `oidc-client-ts` in `frontends/app-shell`.

Install:

```bash
cd frontends/app-shell
npm i oidc-client-ts
```

Example config:

```ts
import { UserManager } from 'oidc-client-ts'

export const oidc = new UserManager({
  authority: 'https://<your-zitadel-domain>',
  client_id: '<marketplace-shell-client-id>',
  redirect_uri: 'http://localhost:7000/auth/callback',
  post_logout_redirect_uri: 'http://localhost:7000/',
  response_type: 'code',
  scope: 'openid profile email',
})
```

Typical usage:

- Login: `oidc.signinRedirect()`
- Callback route `/auth/callback`: `oidc.signinRedirectCallback()`
- Logout: `oidc.signoutRedirect()`
- Attach token to API calls: `Authorization: Bearer <token>`

## 6) Manual PKCE/Auth Code Flow (Debug)

Use this when debugging auth without Postman/frontend libraries.

### Generate PKCE values

```bash
# code_verifier
VERIFIER=$(openssl rand -base64 64 | tr -d '=+/' | cut -c1-96)

# code_challenge (S256)
CHALLENGE=$(printf '%s' "$VERIFIER" | openssl dgst -binary -sha256 | openssl base64 -A | tr '+/' '-_' | tr -d '=')

echo "$VERIFIER"
echo "$CHALLENGE"
```

### Build authorize URL

Open this URL in a browser:

```text
https://<your-zitadel-domain>/oauth/v2/authorize?
client_id=<marketplace-shell-client-id>&
response_type=code&
redirect_uri=http%3A%2F%2Flocalhost%3A7000%2Fauth%2Fcallback&
scope=openid%20profile%20email&
code_challenge=<CHALLENGE>&
code_challenge_method=S256
```

After login, copy `code=...` from callback URL.

### Exchange code for token

```bash
curl -X POST "https://<your-zitadel-domain>/oauth/v2/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=<marketplace-shell-client-id>" \
  --data-urlencode "code=<authorization_code>" \
  --data-urlencode "redirect_uri=http://localhost:7000/auth/callback" \
  --data-urlencode "code_verifier=$VERIFIER"
```

## 7) Sanity Checks

1. `make dev-backends`
2. `GET http://localhost:8080/healthz` returns 200
3. Protected route without token returns 401
4. Protected route with valid token returns profile payload
