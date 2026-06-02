# Marketplace Chat Service Developer & Testing Documentation

This document describes how to test and interact with the **Chat Service** and its real-time WebSocket rooms using **Postman**. 

---

## 1. Local Bypass Authentication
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

