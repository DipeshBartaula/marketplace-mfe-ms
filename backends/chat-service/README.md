# chat-service

`chat-service` is a small Go websocket microservice based on the Gorilla WebSocket chat pattern.

## Endpoints

- `GET /` service metadata
- `GET /ws` websocket endpoint
- `GET /healthz`
- `GET /readyz`
- `GET /version`

## Run locally

```bash
cd backends/chat-service
set -a; source .env; set +a
go run ./cmd/server
```

Connect a websocket client to `ws://localhost:8082/ws` to confirm broadcast behavior.
