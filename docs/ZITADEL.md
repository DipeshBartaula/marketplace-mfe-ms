# ZITADEL Auth Notes (MVP)

This repo can use **ZITADEL** as the central Identity Provider (OIDC/OAuth2), same overall flow as `docs/KEYCLOAK.md`.

## Incoming Requests (Gateway → Microservices)

- Every request carries `Authorization: Bearer <access_token>` (typically a JWT).
- Each microservice validates JWTs **locally** using standard OIDC discovery + JWKS (no per-request network hop):
  - OpenID discovery: `<issuer>/.well-known/openid-configuration`
  - JWKS: use `jwks_uri` from discovery (public keys)
- Minimum checks:
  - Signature validity (JWKS)
  - `iss` (issuer) matches the configured ZITADEL issuer
  - `exp` not expired
  - `aud` matches the service/API (when configured)
- Authorization (simple): enforce required `scope`/roles/claims for each endpoint.

## Service-to-Service Calls

Simplest approach: OAuth2 **Client Credentials** per service.

- Each service has its own ZITADEL client/application.
- Caller mints a token from the `token_endpoint` returned by OIDC discovery.
- Caller sends `Authorization: Bearer <token>` to the callee.
- Callee validates the JWT the same way as any incoming request (JWKS + claims checks).

## Optional (Not for “keep it simple” MVP)

- Userinfo: use `userinfo_endpoint` from OIDC discovery (if enabled)
- Introspection: use `introspection_endpoint` from OIDC discovery (if enabled)

