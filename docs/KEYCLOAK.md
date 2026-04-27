# Keycloak Auth Notes (MVP)

This repo can use **Keycloak** as the central Identity Provider (OIDC/OAuth2). (Alternative: `docs/ZITADEL.md`.)

## Incoming Requests (Gateway → Microservices)

- Every request carries `Authorization: Bearer <access_token>` (typically a JWT).
- Each microservice validates JWTs **locally** using Keycloak realm discovery + JWKS (no per-request network hop):
  - OpenID discovery: `/<keycloak>/realms/<realm>/.well-known/openid-configuration`
  - JWKS (public keys): `/<keycloak>/realms/<realm>/protocol/openid-connect/certs`
- Minimum checks:
  - Signature validity (JWKS)
  - `iss` (issuer) matches the realm
  - `exp` not expired
  - `aud` matches the service/API (when configured)
- Authorization (simple): enforce required `scope`/roles/claims for each endpoint.

## Service-to-Service Calls

Simplest approach: OAuth2 **Client Credentials** per service.

- Each service has its own Keycloak client (service account).
- Caller mints a token from:
  - Token endpoint: `/<keycloak>/realms/<realm>/protocol/openid-connect/token`
- Caller sends `Authorization: Bearer <token>` to the callee.
- Callee validates the JWT the same way as any incoming request (JWKS + claims checks).

## Optional (Not for “keep it simple” MVP)

- Userinfo: `/<keycloak>/realms/<realm>/protocol/openid-connect/userinfo`
- Introspection: `/<keycloak>/realms/<realm>/protocol/openid-connect/token/introspect`
