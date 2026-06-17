# Chat Service Microservice

The `chat-service` is a standalone Go microservice designed for a real-time marketplace chat feature. It uses Go standard library routing (`net/http`), Gorilla WebSockets (`github.com/gorilla/websocket`), and SQLite in Write-Ahead Logging (WAL) mode for database persistence.

---

## 1. Directory Structure

Consolidated into a clean flat layout for modularity and ease of maintenance:
*   `main.go`: Entry point, routing, configuration loading, token authentication middleware.
*   `service.go`: Database schema setup, mock data seeding, query/upsert methods.
*   `hub.go`: Real-time rooms state machine, client write/read concurrent loops.
*   `chat_test.go`: Automated integration tests covering HTTP APIs and WebSockets.

---

## 2. API Endpoints

All endpoints support Token authentication (OIDC Zitadel or HMAC fallback).

*   **`POST /api/conversations`**  
    Accepts JSON containing listing context `{"listing_id": "..."}`. Resolves owner (`seller_id`) from listings in SQLite, extracts `buyer_id` from the auth token, and performs an atomic upsert to return the room object.
    
*   **`GET /api/conversations/{id}/messages`**  
    Fetches room message history sorted chronologically by `created_at ASC`. Access is forbidden (`403`) for non-participants.
    
*   **`GET /api/ws`**  
    Upgrades standard HTTP connection to a real-time WebSocket connection. Requires `token` and `conversation_id` query parameters.

---

## 3. Run Locally

Ensure you have copied `.env.example` to `.env` inside this folder, then execute:

```bash
# Run standalone
go run .

# Run with custom Port
PORT=8089 go run .
```

---

## 4. Running Automated Tests

The service includes a complete automated integration test suite in `chat_test.go`. The test suite spins up a mock network server (`httptest.NewServer`) and an in-memory SQLite database to validate:
1.  **API Handler logic & CORS rules**.
2.  **Security and participant access boundaries** (asserting `403 Forbidden` response rules).
3.  **WebSocket Handshake and Upgrades**.
4.  **Real-Time Concurrency and Broadcasting** (spinning up simultaneous Buyer and Seller WebSockets, sending messages, and asserting they are broadcasted and saved).

### Run Tests
Execute the tests inside this directory:
```bash
go test -v ./...
```

### Run Tests with Race Detector
To check for memory conflicts and concurrent race conditions:
```bash
go test -v -race ./...
```
