# ZITADEL Profile Updates (Service User PAT)

This guide explains how each developer sets up their **own** ZITADEL service user and Personal Access Token (PAT) so profile edits on the account page are saved back to ZITADEL.

Related docs:

- Login and session auth: [`ZITADEL-LOGIN.md`](ZITADEL-LOGIN.md)

---

## What this is for

| Feature | Required config |
|---------|-----------------|
| Login, view profile | OIDC vars only (`OIDC_*`) — see [`ZITADEL-LOGIN.md`](ZITADEL-LOGIN.md) |
| **Save / edit profile** | `ZITADEL_SERVICE_USER_PAT` in `backends/profile-service/.env` |
| **Profile photo upload** | `OIDC_SCOPE` in BFF must include `urn:zitadel:iam:org:project:id:zitadel:aud`; profile-service handles upload via Zitadel Assets API |

When a user clicks **Save** on `/account`, the BFF forwards the request to **profile-service**, which calls Zitadel User Service v2:

```http
PATCH /v2/users/{userId}
Authorization: Bearer <service-user-pat>
```

That PAT must belong to a service user with permission to update users in your organization.

---

## Recommended approach: one service user per developer

Each developer creates **their own** service user and PAT.

Examples:

- `bff-profile-dev-alice`
- `bff-profile-dev-bob`
- `bff-profile-dev-charlie`

**Why not share one PAT?**

- Each developer can be revoked independently
- Leaked tokens do not affect the whole team
- Clearer audit trail in ZITADEL

**What is shared across the team?**

- ZITADEL tenant URL (`ZITADEL_API_BASE_URL` / `OIDC_ISSUER_URL`)
- OIDC login application (same BFF client for local dev)
- Organization and roles policy

**What is never shared or committed?**

- Personal Access Tokens — keep them in local `.env` only
- `.env` files are gitignored (`**/.env`)

---

## Per-developer setup

### 1) Create your service user

1. Open the [ZITADEL Console](https://zitadel.com/) and select your **organization**.
2. Go to **Users** → **Service Users**.
3. Click **New**.
4. Use a personal name, for example:
   - **User name:** `bff-profile-dev-alice`
   - **Display name:** `BFF Profile Dev (Alice)`
   - **Access Token Type:** `Bearer`
5. Click **Create**.

### 2) Grant `ORG_USER_MANAGER`

The service user needs permission to update human user profiles (`user.write`).

1. Go to **Organization** → **Members** (or **Administrators** / **Authorizations**).
2. Click **New** / **Add member**.
3. Select your service user (e.g. `bff-profile-dev-alice`).
4. Assign role: **`ORG_USER_MANAGER`**
   - Alternative for local dev only: **`ORG_OWNER`** (broader access; not recommended for production service accounts).
5. Save.

### 3) Generate your PAT

1. Open **your** service user in the console.
2. Go to **Personal Access Tokens** (or **Access Tokens**).
3. Click **New**.
4. Optionally set an expiration date (recommended for dev tokens).
5. Click **Add** / **Create**.
6. **Copy the token immediately** — ZITADEL will not show it again.

Store the PAT in a password manager. Do not paste it into Slack, email, or git.

### 4) Add to local profile-service env

Copy the example env if you have not already:

```bash
cp backends/profile-service/.env.example backends/profile-service/.env
```

Add or update these lines in `backends/profile-service/.env`:

```env
# Profile reads (userinfo) and writes (User Service v2)
OIDC_ISSUER_URL=https://<your-zitadel-domain>
ZITADEL_API_BASE_URL=https://<your-zitadel-domain>
ZITADEL_SERVICE_USER_PAT=<your-personal-pat>
```

Notes:

- `ZITADEL_API_BASE_URL` must match `OIDC_ISSUER_URL` (same tenant domain, no path suffix).
- If `ZITADEL_API_BASE_URL` is omitted, profile-service defaults to `OIDC_ISSUER_URL`.

### 5) Restart profile-service (and BFF if running)

**Docker:**

```bash
docker compose -f backends/docker-compose.yml up -d --build profile-service bff
```

**Local Go process:**

Stop and restart profile-service so it reloads `.env`.

### 6) Verify

1. Start the app and open `http://localhost:7000/account`.
2. Log in with your human ZITADEL user.
3. Edit a field (e.g. First Name) and click **Save**.
4. Refresh the page — the change should persist.
5. Confirm in ZITADEL Console → **Users** → your human user → profile shows the update.

Optional PAT check (replace placeholders):

```bash
curl -X PATCH "https://<your-zitadel-domain>/v2/users/<user-id>" \
  -H "Authorization: Bearer <your-pat>" \
  -H "Content-Type: application/json" \
  -d '{"human":{"profile":{"givenName":"Test"}}}'
```

- `200 OK` — PAT and permissions are correct
- `401` — invalid or expired PAT
- `403` — missing `ORG_USER_MANAGER` (or equivalent) role

---

## Onboarding checklist (new developer)

- [ ] Complete OIDC login setup from [`ZITADEL-LOGIN.md`](ZITADEL-LOGIN.md)
- [ ] Create personal service user `bff-profile-dev-<name>`
- [ ] Assign **`ORG_USER_MANAGER`** to that service user
- [ ] Generate personal PAT and store it securely
- [ ] Add `ZITADEL_SERVICE_USER_PAT` to local `backends/profile-service/.env`
- [ ] Restart profile-service
- [ ] Test Save on `/account`

Developers who only work on listings, chat, or other features can skip the PAT setup unless they need to test profile editing.

---

## When a developer leaves the team

1. Revoke or delete their PAT in ZITADEL.
2. Remove their service user (or remove its organization role).
3. No other developer's PAT needs to be rotated.

---

## Troubleshooting

| Error / symptom | Likely cause | Fix |
|-----------------|--------------|-----|
| `profile updates require ZITADEL_SERVICE_USER_PAT` | PAT not set in profile-service `.env` | Add PAT to `backends/profile-service/.env` and restart profile-service |
| `zitadel_update_failed` + `403` | Service user lacks role | Grant `ORG_USER_MANAGER` |
| `zitadel_update_failed` + `401` | Invalid or expired PAT | Generate a new PAT |
| `zitadel_update_failed` + `409` | Username already taken | Choose a different username |
| Save works but page shows old data | Stale session | Log out and log back in |
| Service still uses old config | Container not rebuilt | `docker compose ... up -d --build profile-service bff` |

Check profile-service logs:

```bash
docker compose -f backends/docker-compose.yml logs profile-service --tail 30
```

Look for `failed to update zitadel user` — the log includes the ZITADEL error body.

---

## Alternative: shared service user (Option A)

For a solo project or quick demo, one team service user (e.g. `bff-profile-updater`) with multiple PATs is acceptable:

1. Create one service user.
2. Grant `ORG_USER_MANAGER`.
3. Each developer creates their **own PAT** on that same service user.

Option B (one service user **per** developer) is preferred for real teams because access can be revoked per person without affecting others.

---

## Profile photo upload

Profile photos use ZITADEL's Assets API (`POST /assets/v1/users/me/avatar`) with the **logged-in user's access token**, not the service user PAT.

The access token must include the ZITADEL API in its audience. Add this scope to `OIDC_SCOPE` in `backends/bff/.env`:

```env
OIDC_SCOPE=openid profile email offline_access urn:zitadel:iam:org:project:id:zitadel:aud
```

If this scope was missing when you logged in, photo upload fails with `invalid audience`. Fix:

1. Add the scope to `backends/bff/.env` (or rely on the BFF default).
2. Rebuild/restart the BFF container.
3. **Log out and log back in** so ZITADEL issues a new access token with the correct audience.

---

## Production / staging

Use a dedicated service user per environment (not personal dev accounts), for example:

- `bff-profile-staging`
- `bff-profile-prod`

Store the PAT in your secrets manager (GitHub Actions secrets, Docker secrets, Azure Key Vault, etc.). Never commit production PATs to the repository.
