# ZITADEL Profile Updates (User API v2)

Profile edits on the account page use the logged-in user's access token via the [ZITADEL User API v2](https://zitadel.com/docs/apis/introduction) — **no service account or PAT is required**.

Related docs:

- Login and session auth: [`ZITADEL-LOGIN.md`](ZITADEL-LOGIN.md)

---

## What this is for

| Feature | Required config |
|---------|-----------------|
| Login, view profile | OIDC vars in BFF — see [`ZITADEL-LOGIN.md`](ZITADEL-LOGIN.md) |
| **Save / edit profile** | User access token with Zitadel API audience scope |
| **Profile photo upload** | Same audience scope; profile-service uses Zitadel Assets API |

When a user clicks **Save** on `/account`:

1. BFF forwards the request to **profile-service** with the user's access token.
2. profile-service calls User API v2 on behalf of that user:

```http
PATCH /v2/users/{userId}
Authorization: Bearer <user-access-token>
```

See [UpdateUser](https://zitadel.com/docs/reference/api/user/zitadel.user.v2.UserService.UpdateUser) for the request body (`username`, `human.profile` with `givenName`, `familyName`, `nickName`, `displayName`, `preferredLanguage`, `gender`).

Profile reads use [GetUserByID](https://zitadel.com/docs/reference/api/user/zitadel.user.v2.UserService.GetUserByID):

```http
GET /v2/users/{userId}
Authorization: Bearer <user-access-token>
```

---

## Required setup

### 1) OIDC scope (BFF)

The user's access token must include the Zitadel API audience. In `backends/bff/.env`:

```env
OIDC_SCOPE=openid profile email offline_access urn:zitadel:iam:org:project:id:zitadel:aud
```

After changing scope, users must **log out and log back in**.

### 2) Zitadel issuer (profile-service)

In `backends/profile-service/.env`:

```env
OIDC_ISSUER_URL=https://<your-zitadel-domain>
INTERNAL_JWT_SECRET=<same-as-bff>
```

### 3) Restart services

```bash
docker compose -f backends/docker-compose.yml up -d --build profile-service bff
```

### 4) Verify

1. Open `http://localhost:7000/account` and log in.
2. Edit a field and click **Save**.
3. Refresh — the change should persist.

---

## Troubleshooting

| Error / symptom | Likely cause | Fix |
|-----------------|--------------|-----|
| `zitadel_audience_required` / `invalid audience` | Token missing Zitadel API audience | Add audience scope to BFF `OIDC_SCOPE`, log out and back in |
| `missing_access_token` | Session has no user token | Log out and log back in |
| `zitadel_update_failed` + `403` | Token lacks `user.write` on self | Confirm audience scope; re-login |
| `avatar_too_large` | Photo exceeds 500 KB (ZITADEL limit) | Choose a smaller image or compress it |
| Save works but page shows old data | Stale session | Log out and log back in |

Check profile-service logs:

```bash
docker compose -f backends/docker-compose.yml logs profile-service --tail 30
```

---

## Profile photo

Avatar upload/download uses the same user access token against the [Assets API](https://zitadel.com/docs/apis/assets/assets) (`POST /assets/v1/users/me/avatar`).

ZITADEL enforces a **500 KB** maximum file size for user avatars (hard-coded in ZITADEL, not configurable per tenant). Files larger than that are rejected with `avatar_too_large` before upload reaches ZITADEL, or with a ZITADEL error if the limit changes upstream.
