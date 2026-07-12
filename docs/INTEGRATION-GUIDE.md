# Integration Guide

This guide explains how to add a new microfrontend or backend service to the current marketplace architecture.

The architecture boundary is:

```text
Microfrontend -> BFF -> Backend Service -> Service-owned storage
```

Browser applications use the BFF session-cookie contract. Backend services do not receive browser cookies directly; the BFF authenticates its downstream requests.

## 1. Adding a microfrontend

### Step 1: Create the MFE

Create the application under `frontends/<name>-mfe` and provide:

- `package.json` with `dev`, `build`, and test/type-check scripts;
- an HTML entry point;
- a framework entry file;
- a standalone development mode; and
- Qiankun lifecycle exports: `bootstrap`, `mount`, and `unmount`.

The Listings MFE is the reference implementation:

[frontends/listings-mfe/src/index.tsx](../frontends/listings-mfe/src/index.tsx#L10-L37)

### Step 2: Register it in the shell

Add the MFE to the shell's `registerMicroApps` configuration:

[frontends/app-shell/src/qiankun.ts](../frontends/app-shell/src/qiankun.ts#L79-L158)

Define:

- a unique Qiankun `name`;
- the development or deployed `entry` URL;
- the shell container element;
- an `activeRule` if it is route-mounted;
- the props required by the MFE; and
- cleanup behavior through the returned subscription functions.

Listings and Account are mounted by shell routes. Messages is mounted inside the shell-owned Chat Widget rather than as a normal top-level route. See [ChatWidgetShell.vue](../frontends/app-shell/src/components/shell/ChatWidgetShell.vue#L31-L67).

### Step 3: Define the shell-props contract

Shared capabilities should be passed through props rather than direct global state. Typical props include:

- `getAuthSnapshot()`;
- `login()`;
- `subscribeToAuthChanges()`;
- `openChatWidget()`;
- feature-specific actions; and
- feature-specific subscriptions.

Define a local TypeScript interface for the MFE's expected shell props. Keep the contract small and document any new callback in this guide or the relevant MFE README.

### Step 4: Use the BFF API contract

MFEs should call the BFF rather than backend service ports directly:

```typescript
fetch('/api/v1/example', {
  credentials: 'include',
})
```

For mutating requests, read the `csrf` cookie and send it as `X-CSRF-Token`. Do not store or pass access tokens through MFE state, props, LocalStorage, or sessionStorage.

The shell's BFF client provides the current pattern in [frontends/app-shell/src/auth/bff.ts](../frontends/app-shell/src/auth/bff.ts#L74-L165).

### Step 5: Add the development runner entry

Add the MFE's directory and port to [run-frontends.js](../run-frontends.js#L19-L25). Then verify:

```bash
cd frontends/<name>-mfe
npm install
npm run dev
```

Also verify that the MFE can run standalone and through the shell.

### Microfrontend checklist

- [ ] Development and production builds work.
- [ ] Qiankun lifecycle exports are implemented.
- [ ] Standalone mode works.
- [ ] Shell registration and route/container are configured.
- [ ] Shell props have a TypeScript contract.
- [ ] Browser API calls use the BFF.
- [ ] Mutating calls send the CSRF header.
- [ ] No bearer tokens are stored in the browser.
- [ ] The MFE is included in the development runner.
- [ ] Build, type-check, lint, and relevant tests pass.

## 2. Adding a backend service

### Step 1: Define ownership

Before creating code, define:

- the domain owned by the service;
- the data it owns;
- the API operations it exposes;
- the authentication audience or trust contract;
- whether it needs synchronous calls to another service; and
- its migration, backup, and local-development strategy.

Each service should own its domain data. Do not read another service's database directly.

### Step 2: Create the service

Create the service under `backends/<service-name>` with:

- a server entry point;
- configuration loading and validation;
- `/healthz`, `/readyz`, and `/version` endpoints;
- protected domain routes;
- structured request logging;
- a service-owned persistence layer; and
- unit/integration tests.

The existing service containers are wired in [backends/docker-compose.yml](../backends/docker-compose.yml#L18-L72).

### Step 3: Add BFF configuration

Add the service base URL, audience, timeout, and any required settings to:

- [BFF config loading](../backends/bff/internal/config/config.go#L41-L140);
- `backends/bff/.env.example`; and
- the Docker Compose environment configuration.

Do not expose the service as a browser-facing API just because it has a local port. The BFF should remain the frontend API boundary.

### Step 4: Add a typed BFF client

Create `backends/bff/internal/clients/<service>/client.go` with:

- request and response types;
- a client interface;
- an HTTP implementation;
- configured request timeouts;
- service-scoped authentication; and
- stable downstream error mapping.

Existing typed clients are located under [backends/bff/internal/clients](../backends/bff/internal/clients).

The BFF should map frontend-friendly payloads and errors, but domain business rules should remain in the owning service unless the behavior is explicitly BFF orchestration.

### Reference implementation: Listing Service

The existing Listing Service integration is the reference pattern for adding a backend service behind the BFF:

```text
Browser -> BFF route -> typed downstream client
       -> service-scoped authentication -> Listing Service
```

#### 1. Define the typed client contract

Implementation: [backends/bff/internal/clients/listing/client.go](../backends/bff/internal/clients/listing/client.go#L67-L112)

```go
type Client interface {
    GetListings(ctx context.Context, skip int, limit int) ([]Listing, error)
    GetListing(ctx context.Context, id string) (Listing, error)
}

type HTTPClient struct {
    baseURL       string
    audience      string
    tokenProvider TokenProvider
    client        *http.Client
}
```

The concrete client builds requests to the downstream service and maps service responses into typed BFF values. Authenticated operations use the configured service audience.

#### 2. Register BFF routes

Implementation: [backends/bff/internal/http/router/listing.go](../backends/bff/internal/http/router/listing.go#L11-L31)

```go
v1 := router.Group("/api/v1")
listings := v1.Group("/listings")

listings.GET("/", listingHandler.GetListings)
listings.GET("/:id", listingHandler.GetListing)

protected := listings.Group("/")
protected.Use(httpcore.SessionAuthMiddleware(sessionManager))
protected.POST("/", httpcore.CSRFMiddleware(), listingHandler.CreateListing)
```

Public and protected routes should be separated explicitly. Mutating cookie-authenticated routes must apply CSRF middleware.

#### 3. Wire the client into the BFF

Implementation: [backends/bff/cmd/server/main.go](../backends/bff/cmd/server/main.go#L68-L85)

```go
listingClient := listing.NewHTTPClient(
    cfg.ListingServiceBaseURL,
    "listing-service",
    tokenProvider,
    httpClient,
)

router := httpserver.NewRouter(httpserver.Dependencies{
    ListingClient: listingClient,
})
```

Add the service base URL and audience to [BFF configuration](../backends/bff/internal/config/config.go#L41-L140), then add the service to [Docker Compose](../backends/docker-compose.yml#L28-L39).

#### 4. Validate the downstream token

The downstream service validates the bearer token sent by the BFF, including its issuer and audience. The Listing Service reference implementation is in [app/core/auth.py](../backends/listing-service/app/core/auth.py#L8-L34):

```python
payload = jwt.decode(
    token,
    settings.INTERNAL_JWT_SECRET,
    algorithms=["HS256"],
    issuer=settings.INTERNAL_JWT_ISSUER,
    audience=settings.INTERNAL_JWT_AUDIENCE,
)
```

#### 5. Test the integration

Add route, authentication, CSRF, client, and downstream-error tests. Existing BFF route tests are in [router_test.go](../backends/bff/internal/http/router/router_test.go#L146-L230).

### Step 5: Add BFF handlers and routes

Add:

- a handler under `backends/bff/internal/http/handler`;
- a route registrar under `backends/bff/internal/http/router`;
- session authentication for protected routes; and
- CSRF middleware for mutating routes.

Register the route in [router.go](../backends/bff/internal/http/router/router.go#L26-L42).

Use the existing frontend API conventions:

```text
/api/v1/<domain>
```

Return the stable BFF error shape instead of exposing internal service details.

### Step 6: Update the API contract

Add every new frontend-facing route and schema to [backends/bff/api/openapi.yaml](../backends/bff/api/openapi.yaml#L1-L231).

The OpenAPI document should describe:

- authentication requirements;
- CSRF headers for writes;
- request and response schemas;
- expected error responses; and
- pagination or upload behavior where applicable.

### Step 7: Add service tests

At minimum, add tests for:

- configuration validation;
- service-token verification and audience checks;
- health/readiness behavior;
- successful domain operations;
- authorization failures;
- malformed requests;
- downstream service failures; and
- database or migration behavior.

Add BFF tests for:

- route authentication;
- CSRF enforcement;
- typed client request construction;
- success mapping;
- downstream error mapping; and
- OpenAPI/implementation alignment.

The repository's backend test commands are defined in [Makefile](../Makefile#L77-L99).

### Backend service checklist

- [ ] Domain ownership and persistence boundary are documented.
- [ ] Service configuration and validation are implemented.
- [ ] Health, readiness, and version endpoints exist.
- [ ] Service authentication validates issuer, audience, expiry, and signature.
- [ ] BFF config and environment examples are updated.
- [ ] A typed BFF client exists.
- [ ] BFF handlers and routes are registered.
- [ ] Mutating BFF routes enforce CSRF.
- [ ] OpenAPI is updated.
- [ ] Docker Compose is updated.
- [ ] Backend and BFF tests are added.
- [ ] Logs, errors, and request IDs follow existing conventions.

## 3. Existing detailed guides

- [Current architecture](./ARCHITECTURE-V2.md)
- [Qiankun decision record](./MICROFRONTENDS.md)
- [BFF gateway guide](./BFF-GATEWAY.md)
- [Backend run guide](../backends/README.md)
- [Docker guide](./DOCKER.md)
