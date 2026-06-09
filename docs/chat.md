# Marketplace Chat Service Developer & Testing Documentation

This document describes the backend architecture, real-time message workflow, and procedures for testing and interacting with the **Chat Service** and its WebSocket rooms.

---

## 1. Chat Backend Architecture & Workflow

The Chat Service is designed as a standalone, highly concurrent, real-time message broker using **Go channels, goroutines, and a WAL-enabled SQLite database**.

### System Architecture
```
┌────────────────────────────────────────────────────────────────────────┐
│                              Chat Service                              │
│                                                                        │
│  ┌───────────────┐        ┌───────────────┐        ┌────────────────┐  │
│  │     Client    ├───────>│ Token Verifier├───────>│ SQLite DB (WAL)│  │
│  │  (Postman/JS) │        │ (OIDC/HMAC/Dev)        │ (users/msg/cov)│  │
│  └──────┬────────┘        └───────────────┘        └────────┬───────┘  │
│         │                                                   ^          │
│         │ Upgrade                                           │          │
│         ▼                                                   │          │
│  ┌───────────────┐        ┌───────────────┐                 │          │
│  │  Client Pumps ├───────>│  State Hub    ├─────────────────┘          │
│  │ (Read/Write)  │  Chan  │  (Rooms Map)  │ (Persist on Message)       │
│  └───────────────┘        └───────────────┘                                 │
└────────────────────────────────────────────────────────────────────────┘
```

The system is split across four core modular layers:
1. **`internal/config`**: Reads runtime parameters from environment files, including Port mapping, same-origin/cross-origin constraints, and Auth mode flags.
2. **`internal/db`**: Manages the SQLite file store. It is configured to run in Write-Ahead Logging (`WAL`) mode with foreign key constraints enabled. It automatically seeds default users and listing items on startup to simplify local development.
3. **`internal/auth`**: A Token Verifier middleware supporting three modes: direct Zitadel OIDC token verification (introspection check), fallback symmetric HMAC JWT parsing using `INTERNAL_JWT_SECRET`, and a local development bypass token prepended with `dev-`.
4. **`internal/chat`**: Manages the WebSocket state. 
   * **`Hub`**: The room manager. It runs a background event loop that manages a map of active chat rooms: `rooms map[string]map[*Client]bool` keyed by conversation UUID. It routes messages asynchronously using Go registration, unregistration, and broadcast channels.
   * **`Client`**: Represents a single connection. It runs two concurrent goroutines (`ReadPump` and `WritePump`) to read incoming data and push outbound buffers to the client.

### End-to-End Chat Workflow

The workflow of creating a room, connecting, and broadcasting messages proceeds as follows:

```mermaid
sequenceDiagram
    autonumber
    actor C as Client (Buyer/Seller)
    participant R as Router / Handler
    participant V as Token Verifier
    participant DB as SQLite DB
    participant H as Hub (Rooms Map)

    Note over C,R: Step A: Room Initialization
    C->>R: POST /api/conversations {listing_id} + Bearer Token
    R->>V: Verify Authenticate(Request)
    V-->>R: Return verified User ID (buyer_id)
    R->>DB: Query listing_id (resolve seller_id)
    DB-->>R: Return listing details
    R->>DB: Atomic INSERT ... ON CONFLICT RETURNING Conversation ID
    DB-->>R: Return Conversation ID (Room UUID)
    R-->>C: Return 200 OK + Conversation JSON

    Note over C,H: Step B: WebSocket Connection
    C->>R: GET /api/ws?token=...&conversation_id=...
    R->>V: Verify Authenticate(Request)
    V-->>R: Return verified User ID
    R->>DB: Check room exists & User is participant
    DB-->>R: User authorized
    R->>C: Upgrade HTTP to WebSocket
    R->>H: Register client to room in Hub
    activate H

    Note over C,DB: Step C: Message Broadcast
    C->>R: Send Frame {text: "hello"} over socket
    Note over R: Client ReadPump processes frame
    R->>DB: CreateMessage(conversation_id, sender_id, text)
    DB-->>R: Return Saved Message (with timestamp)
    R->>H: Send BroadcastMessage to Hub broadcast channel
    H->>C: Broadcast message to all Clients in the Room
    deactivate H
```

1. **Room Setup (`POST /api/conversations`)**: 
   A buyer initiates a conversation by sending a JSON request containing the `listing_id`. The server checks the token, looks up the listing to resolve the seller's true user ID, and upserts a conversation record mapping the buyer and seller. An existing or new conversation ID is returned.
2. **WebSocket Upgrade Handshake (`GET /api/ws`)**: 
   The client requests a connection upgrade, providing the verified token and the conversation ID in query-string parameters. The server validates the token, asserts that the user is a participant of the conversation, upgrades the connection to WebSocket, and spawns the client read/write loops.
3. **Registering with the Hub**: 
   The server registers the client connection into the `Hub`'s active rooms map under the matching conversation ID key.
4. **Sending and Broadcasting Messages**: 
   When a client writes a message frame:
   * The client's concurrent `ReadPump` thread catches the frame, parses the text content, and writes the message to the database (generating a UUID and timestamp).
   * Once successfully persisted, the `ReadPump` sends the message to the `Hub`'s broadcast channel.
   * The `Hub` event loop picks up the broadcast message and writes the payload to the `send` channel of every client registered in that conversation room.
   * The concurrent `WritePump` of each receiving client picks up the payload and pushes it down the WebSocket connection to the frontends.
5. **Historical Loading (`GET /api/conversations/{id}/messages`)**: 
   When a participant wants to read the room's logs, the request hits the messages router, verifies the caller is a participant of the conversation ID, queries the database, and returns the list sorted chronologically by `created_at ASC`.

---

## 2. Local Bypass Authentication
To test without a live Zitadel OIDC instance, prepend `dev-` to your target user ID in the token field. The service will extract and trust it instantly:
*   `dev-user-buyer-1` (simulates the buyer user: `john_buyer`)
*   `dev-user-buyer-2` (simulates secondary buyer: `alice_buyer`)
*   `dev-user-seller-1` (simulates the listing owner/seller: `bob_seller`)

---

## 2. Step-by-Step Postman Testing Flow

### Step A: Create or Resolve the Chat Room (HTTP POST)
First, you need a conversation ID to join a WebSocket room. We will call the `/api/conversations` endpoint.

1.  Open **Postman** and create a new **HTTP Request** tab.
2.  Set the Method to **`POST`**.
3.  Set the URL to:
    ```
    http://localhost:8082/api/conversations
    ```
4.  Go to the **Headers** tab and add:
    *   `Authorization`: `Bearer dev-user-buyer-1`
    *   `Content-Type`: `application/json`
5.  Go to the **Body** tab, select **raw** and set the format type to **JSON**. Paste this body:
    ```json
    {
      "listing_id": "listing-bike-123"
    }
    ```
6.  Click **Send**.
7.  Copy the returned `"id"` value (a UUID representing the conversation room) from the response JSON:
    ```json
    {
      "id": "2fca8b68-e50e-4f1b-bf88-bd1d431c19b0",
      "listing_id": "listing-bike-123",
      "buyer_id": "user-buyer-1",
      "seller_id": "user-seller-1"
    }
    ```

---

### Step B: Connect to the Real-Time WebSocket (Postman WebSocket)
Postman has native out-of-the-box support for WebSocket connections.

1.  In Postman, click **New** (or the **`+`** icon) and select **WebSocket** (instead of standard HTTP).
2.  Set the request URL using the `ws://` protocol, passing your token and the `conversation_id` you copied in Step A:
    ```
    ws://localhost:8082/api/ws?token=dev-user-buyer-1&conversation_id=<YOUR_CONVERSATION_UUID>
    ```
3.  Click **Connect**.
4.  The log console will show `Connected to ws://localhost:8082...` in green. You are now registered in the room!

---

### Step C: Send and Receive Messages in Real-Time
1.  Under the WebSocket connection tab in Postman, locate the **Message** editor (bottom section).
2.  Set the editor format type to **JSON** (or Text).
3.  Paste a message payload:
    ```json
    {
      "text": "Hello, is the bicycle still available for pickup today?"
    }
    ```
4.  Click **Send**.
5.  Check the **Messages** history stream pane. You will see:
    *   An upward arrow (📤) showing the message you sent.
    *   A downward arrow (📥) showing the message broadcasted back to you by the server. It includes the database-assigned message UUID, sender ID, and SQLite UTC timestamp!
6.  *(Optional)* You can open a **second WebSocket tab** in Postman using the seller bypass token `token=dev-user-seller-1` and the **same** `conversation_id`. When either user sends a message, both Postman screens will display the real-time broadcast instantly.

---

### Step D: Fetch Historical Chat Messages (HTTP GET)
You can retrieve the persisted database history for a conversation at any time.

1.  In Postman, create a new **HTTP Request** tab.
2.  Set the Method to **`GET`**.
3.  Set the URL to (replace `<YOUR_CONVERSATION_UUID>` with the room ID):
    ```
    http://localhost:8082/api/conversations/<YOUR_CONVERSATION_UUID>/messages
    ```
4.  Go to the **Headers** tab and add:
    *   `Authorization`: `Bearer dev-user-buyer-1`
5.  Click **Send**.
6.  The response will return the array of messages sorted chronologically by `created_at ASC`.

> [!WARNING]
> **Security Boundaries Test**
> If you change the Header to `Authorization: Bearer dev-user-buyer-2` (who is not a participant of this conversation) and hit Send, the server will block access and return a **`403 Forbidden`** response.

---

## 3. Automated Integration Tests

In addition to manual testing via Postman, the service includes a robust automated integration test suite in `chat_test.go`.

### Running the Tests
To run the full suite (which tests API routing, security boundaries, WebSocket upgrades, and concurrent broadcasting):
```bash
cd backends/chat-service
go test -v ./...
```

### Checking for Race Conditions
To test the concurrent channels under Go's race detector to ensure complete thread-safety:
```bash
go test -v -race ./...
```

