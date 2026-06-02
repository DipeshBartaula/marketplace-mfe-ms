# Microfrontends & Microservices Marketplace Application

This project is a microfrontends and microservices-based marketplace application. It consists of multiple frontend applications (managed under `/frontends` and run concurrently via a Node server) and multiple backend Go microservices (managed under `/backends` and orchestrated via a `Makefile`).

---

## Quick Start: Development Environment

To run the entire system locally, make sure you have copied the `.env.example` configurations to `.env` in the respective backend folders (`backends/profile-service/.env`, `backends/bff/.env`, `backends/chat-service/.env`).

### Run Backends Concurrently
Starts the `profile-service`, `bff`, and the real-time `chat-service` concurrently in local development mode:
```bash
make dev-backends
```

### Run Frontends Concurrently
Starts all five microfrontends concurrently:
```bash
make dev-frontends
```

### Alternative: Run Backend Microservices Independently
If you want to run or debug a specific service standalone:
*   **Profile Service** (Port `8081`): `make dev-profile`
*   **BFF (Backend For Frontend)** (Port `8080`): `make dev-bff`
*   **Chat Service** (Port `8082`): `make dev-chat`
