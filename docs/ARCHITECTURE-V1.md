@startuml
title 2nd-Hand Marketplace - High Level Architecture

left to right direction
skinparam componentStyle rectangle
skinparam packageStyle rectangle

actor User

package "Browser" {
  component "Qiankun Shell App\n(Main App)" as Shell
  component "Global Chat Widget\nUnread badge / quick preview" as ChatWidget

  component "Listings MFE" as ListingsMFE
  component "Sell MFE" as SellMFE
  component "Messages MFE\nFull messaging UI" as MessagesMFE
  component "Account MFE" as AccountMFE
}

component "Go BFF\nREST + WebSocket" as BFF
cloud "Zitadel\n(Authentication / OIDC)" as Zitadel

package "Backend Services" {
  component "Profile Service" as ProfileSvc
  component "Listing Service" as ListingSvc
  component "Messaging Service" as MessagingSvc
  component "Offer / Order Service" as OrderSvc
}

database "Profile DB" as ProfileDB
database "Listing DB" as ListingDB
database "Messaging DB" as MessagingDB
database "Order DB" as OrderDB

User --> Shell : Uses app

Shell --> ChatWidget : contains
Shell --> ListingsMFE : mounts by route
Shell --> SellMFE : mounts by route
Shell --> MessagesMFE : mounts by route
Shell --> AccountMFE : mounts by route

Shell --> Zitadel : Login / Logout

Shell --> BFF : WebSocket /ws\nrealtime events
ListingsMFE --> BFF : REST API\nbrowse listings
SellMFE --> BFF : REST API\ncreate / edit listings
MessagesMFE --> BFF : REST API\nload conversations / send messages
AccountMFE --> BFF : REST API\nprofile / settings

BFF --> Zitadel : Validate token / user identity

BFF --> ProfileSvc : Profile APIs
BFF --> ListingSvc : Listing APIs
BFF --> MessagingSvc : Messaging APIs
BFF --> OrderSvc : Offer / Order APIs

MessagingSvc --> BFF : realtime message events\nunread count updates

ProfileSvc --> ProfileDB
ListingSvc --> ListingDB
MessagingSvc --> MessagingDB
OrderSvc --> OrderDB

OrderSvc --> ListingSvc : reserve / mark sold
MessagingSvc --> ListingSvc : listing context lookup
MessagingSvc --> ProfileSvc : participant display info optional
ListingSvc --> ProfileSvc : seller profile lookup optional

ChatWidget --> Shell : updates badge / preview
ChatWidget --> MessagesMFE : navigate to\n/messages/{conversationId}

note right of Shell
Shell responsibilities:
- global layout
- navigation
- auth state
- micro app registration
- global WebSocket connection
- global chat widget
end note

note right of ChatWidget
Chat widget responsibilities:
- unread count
- recent message preview
- quick notification badge
- link to full messages page
end note

note right of BFF
BFF responsibilities:
- frontend-friendly REST APIs
- WebSocket endpoint
- auth/token handling
- orchestration
- hides internal services
end note

note bottom of MessagingSvc
Messaging Service owns:
- conversations
- messages
- read status
- participant permissions
- message persistence
end note

note bottom of Zitadel
Zitadel owns identity:
- login
- OIDC/OAuth
- tokens
- user subject ID
end note

@enduml

## Architecture Description (Aligned with the Diagram)

This architecture is a microfrontend-based 2nd-hand marketplace where a Qiankun shell hosts multiple domain-focused MFEs and communicates with backend services through a single Go BFF.

### 1) Frontend Composition in the Browser

- The user interacts with the `Qiankun Shell App` as the main entry point.
- The shell mounts feature MFEs by route:
  - `Listings MFE` for browsing listings
  - `Sell MFE` for creating or editing listings
  - `Messages MFE` for full messaging experience
  - `Account MFE` for profile and settings
- A global `Chat Widget` is embedded in the shell for unread badges and quick message preview.
- The widget can route users directly to `Messages MFE` conversation views.

### 2) Authentication and Identity

- Authentication is handled by `Zitadel` (OIDC/OAuth).
- The shell uses Zitadel for login/logout and user session identity.
- The `Go BFF` validates tokens and user identity with Zitadel before serving protected APIs.

### 3) API and Realtime Entry Point (BFF)

- All MFEs call the `Go BFF` for frontend-facing REST APIs.
- The shell maintains a global WebSocket connection (`/ws`) to the BFF for realtime events.
- The BFF provides:
  - frontend-friendly API surface
  - WebSocket endpoint for push events
  - token/auth handling
  - orchestration across internal services
  - abstraction of internal microservice topology

### 4) Backend Service Ownership

- `Profile Service` owns profile-related capabilities and writes to `Profile DB`.
- `Listing Service` owns listing lifecycle and writes to `Listing DB`.
- `Messaging Service` owns conversations/messages/read-status/permissions and writes to `Messaging DB`.
- `Offer / Order Service` owns offer/order flow and writes to `Order DB`.

Each service has its own dedicated datastore to preserve service boundaries and independent scaling.

### 5) Service-to-Service Interactions

- `Offer / Order Service -> Listing Service`: reserve item and mark item as sold.
- `Messaging Service -> Listing Service`: fetch listing context for conversations.
- `Messaging Service -> Profile Service`: fetch participant display metadata (optional).
- `Listing Service -> Profile Service`: fetch seller profile metadata (optional).

These interactions enrich domain workflows while keeping core ownership with each bounded service.

### 6) Realtime Messaging Flow

- `Messaging Service` emits realtime message and unread count events to the `BFF`.
- The `BFF` forwards relevant updates via WebSocket to the shell.
- The shell updates the `Chat Widget` badge/preview for global visibility.
- Users can jump from quick preview to the full conversation in `Messages MFE`.

### 7) Responsibility Summary

- `Shell`: layout, navigation, auth state, MFE registration, global WebSocket, global chat widget.
- `Chat Widget`: unread count, recent preview, notification badge, deep-link to messages.
- `BFF`: API facade, auth-aware gateway, orchestration, realtime bridge.
- `Messaging Service`: authoritative messaging domain and persistence.
- `Zitadel`: identity, token issuance, and user subject identity.