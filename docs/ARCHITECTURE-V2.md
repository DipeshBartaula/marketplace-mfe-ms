# 2nd-Hand Marketplace - Current System Architecture (v2)

![Current system architecture](./Architecture-v2.png)

This document describes the architecture currently implemented in the repository. It includes development-time choices such as SQLite and local filesystem uploads; it is a current-state description, not a production-scale target architecture.

The application uses a Vue 3 Qiankun shell to compose React, Vue, and Svelte microfrontends. Browser API requests are handled through a Go Backend-for-Frontend (BFF), which manages the browser session and calls the backend services. Some development-only image assets are served directly by the Listing Service.

## 1. Current technology stack

### Browser and microfrontends

- **Qiankun shell / Vue 3**: Provides the application shell, navigation, authentication bootstrap, shared state callbacks, and the shell-owned chat widget.
- **Listings MFE / React 19**: Provides listing browsing, listing details, favorites, and listing management.
- **Account MFE / Vue 3**: Provides profile settings and account functionality.
- **Messages MFE / Svelte 5**: Provides the messaging interface and owns the browser realtime connection.

The frontend applications are independently developed and served during local development. The shell passes authentication and chat-widget state to the MFEs through Qiankun props and subscription callbacks.

### Backend services

- **BFF / Go**: Frontend-facing API gateway, OIDC client, session boundary, CSRF enforcement, downstream service client, and realtime WebSocket bridge.
- **Profile Service / Go**: Profile and profile-asset operations. It uses Zitadel-backed storage when configured and an in-memory store as a development fallback.
- **Listing Service / Python and FastAPI**: Listing lifecycle, categories, materials, favorites, and listing image uploads.
- **Chat Service / Go**: Conversations, messages, read status, participant checks, SQLite persistence, and WebSocket handling.

### Infrastructure and storage

- **Redis**: Stores BFF server-side session and token state.
- **SQLite**: Used by the Listing Service and Chat Service.
- **Local filesystem**: Used for Listing Service image uploads during development.
- **Zitadel**: Identity provider and external profile/asset API.

## 2. Browser architecture

The Vue Qiankun shell is the browser entry point. It owns the global layout and embeds the Chat Widget.

- The **Listings MFE** is mounted by the shell for routes under `/listings`.
- The **Account MFE** is mounted by the shell for routes under `/account`.
- The **Messages MFE** is mounted inside the shell-owned Chat Widget rather than being a normal top-level shell route.
- The shell passes authentication snapshots, login actions, profile actions, chat-widget state, and subscription callbacks to the MFEs.

The Chat Widget provides the global chat entry point and unread badge. The Messages MFE renders the actual messaging UI inside the widget and updates the shell's unread-count state through its Qiankun props.

### Shell-to-MFE integration

The shell registers the MFEs and passes shared capabilities through Qiankun props:

Implementation: [frontends/app-shell/src/qiankun.ts](../frontends/app-shell/src/qiankun.ts#L79-L99)

```typescript
registerMicroApps([
  {
    name: 'listings-mfe',
    entry: 'http://localhost:7001',
    container: '#subapp-viewport',
    activeRule: '/listings',
    props: {
      basePath: '/listings',
      getAuthSnapshot,
      login: () => shellAuth.login(),
      subscribeToAuthChanges: (listener: () => void) => {
        authListeners.add(listener)
        return () => authListeners.delete(listener)
      },
      openChatWidget: (options) => chatWidgetHost.openChatWidget(options),
    },
  },
  // Account and Messages are registered similarly.
])
```

The Listings MFE receives these values during its Qiankun mount lifecycle and passes them into its React component tree.

## 3. BFF, authentication, and browser sessions

Authentication follows a BFF-managed session-cookie model:

1. The browser starts login through the BFF.
2. The BFF performs the OIDC Authorization Code + PKCE flow with Zitadel.
3. The BFF authenticates at the token endpoint using the configured Private Key JWT client method.
4. The BFF creates a server-side session and stores it in Redis.
5. The BFF sets an HTTP-only `__Host-sid` session cookie and a readable `csrf` cookie.
6. MFEs call the BFF with `credentials: 'include'`; the browser sends the session cookie automatically.

The browser does not receive or store access, refresh, or service bearer tokens. This reduces token exposure to browser JavaScript, although an XSS vulnerability could still make authenticated same-origin requests.

For state-changing requests, the BFF requires the CSRF cookie value to be echoed in the `X-CSRF-Token` header.

The BFF uses the session principal when calling downstream services. The current downstream token provider first attempts a service-scoped token exchange and can fall back to a short-lived BFF-signed internal JWT for the requested service audience.

### Current public BFF responsibilities

- OIDC login, callback, and logout endpoints.
- Redis-backed session loading and expiry checks.
- Credentialed CORS for configured browser origins.
- CSRF protection for mutating requests.
- Frontend-facing REST APIs under `/api/v1`.
- Downstream calls to Profile, Listing, and Chat Services.
- Public realtime WebSocket bridging for the Messages MFE.

## 4. Current backend topology and ownership

### Profile Service

The Profile Service exposes profile and profile-asset endpoints to the BFF. It does not currently own a standalone Profile DB.

- When Zitadel is configured, profile operations use Zitadel user and asset APIs.
- When Zitadel is not configured, the service uses an in-memory profile store for development.
- The service validates the BFF's internal/service-scoped bearer token before serving protected endpoints.

### Listing Service

The Listing Service owns listing data and listing image files.

- Listing records are stored in SQLite.
- Uploaded images are stored on the local filesystem during development.
- Seller information is currently looked up directly through the Zitadel Management API using a machine-user PAT.
- The Listing Service does not currently call the Profile Service.

### Chat Service

The Chat Service owns:

- conversations;
- messages;
- read status;
- participant access checks; and
- conversation listing/display snapshots.

Chat data is stored in SQLite. Realtime connections are managed by an in-memory WebSocket hub inside the Chat Service process. Redis is not currently used for Chat Pub/Sub or cross-instance realtime fanout.

The Chat Service does not currently make direct calls to the Listing or Profile Services. The BFF supplies listing and participant context when it orchestrates messaging operations.

### BFF service relationships

The BFF calls each backend service through typed downstream clients:

- `BFF -> Profile Service`: profile and avatar operations.
- `BFF -> Listing Service`: listing, favorite, and seller/listing operations.
- `BFF -> Chat Service`: conversations, messages, read status, and the upstream realtime stream.

## 5. Realtime messaging flow

The current realtime path is:

1. The Messages MFE opens a browser WebSocket to the BFF at `/api/v1/messages/stream`.
2. The browser session cookie authenticates the public BFF connection.
3. The BFF opens an internal WebSocket connection to Chat Service at `/api/stream`.
4. The BFF authenticates the internal connection using service authentication.
5. Chat Service sends message and unread-count events to the BFF.
6. The BFF relays those events to the Messages MFE.
7. The Messages MFE updates its UI and sends unread-count updates to the shell-owned Chat Widget through Qiankun props.

The current Chat Service WebSocket hub is process-local. The architecture therefore currently assumes a single Chat Service instance for realtime state.

## 6. Current-state limitations

The following limitations are intentionally shown in the current architecture:

- Profile data is Zitadel-backed or in-memory rather than stored in a standalone Profile DB.
- Listing and Chat data use SQLite.
- Listing images use local filesystem storage.
- Listing Service accesses Zitadel directly for seller details.
- Chat realtime connections use an in-memory hub.
- Redis stores BFF session/token state but is not currently a Chat Pub/Sub layer.
- Some development asset URLs point directly to the Listing Service.
- The BFF OpenAPI document is a work in progress and must remain aligned with implemented routes.

These are descriptions of the current repository rather than recommendations for the eventual production architecture.
