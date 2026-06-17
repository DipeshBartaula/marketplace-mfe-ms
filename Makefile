SHELL := /bin/bash
.DEFAULT_GOAL := help

.PHONY: help check-env dev-profile dev-bff dev-chat dev-backends dev-frontends test-profile test-bff test-chat test-backends test-bff-race test-profile-race test-auth-race docker-backends-up docker-backends-down docker-backends-logs docker-backends-build

help:
	@echo "Available targets:"
	@echo "  make dev-profile    Run profile-service (loads backends/profile-service/.env)"
	@echo "  make dev-bff        Run bff (loads backends/bff/.env)"
	@echo "  make dev-chat       Run chat-service (loads backends/chat-service/.env)"
	@echo "  make dev-backends   Run profile-service, bff, and chat-service together"
	@echo "  make dev-frontends  Run all five microfrontends concurrently"
	@echo "  make test-profile   Run profile-service tests"
	@echo "  make test-bff       Run bff tests"
	@echo "  make test-chat      Run chat-service tests"
	@echo "  make test-backends  Run all backend tests"
	@echo "  make test-auth-race Run race tests for auth/session critical packages"
	@echo "  make docker-backends-up     Build and run backend containers"
	@echo "  make docker-backends-down   Stop backend containers"
	@echo "  make docker-backends-logs   Tail backend container logs"
	@echo "  make docker-backends-build  Build backend container images"

check-env:
	@test -f backends/profile-service/.env || (echo "Missing backends/profile-service/.env (copy from .env.example)" && exit 1)
	@test -f backends/bff/.env || (echo "Missing backends/bff/.env (copy from .env.example)" && exit 1)
	@test -f backends/chat-service/.env || (echo "Missing backends/chat-service/.env (copy from .env.example)" && exit 1)

dev-profile:
	@cd backends/profile-service; \
	set -a; source .env; set +a; \
	go run ./cmd/server

dev-listing:
	@cd backends/listing-service; \
	source venv/bin/activate; \
	uvicorn app.main:app --reload

dev-bff:
	@cd backends/bff; \
	set -a; source .env; set +a; \
	go run ./cmd/server

dev-chat:
	@cd backends/chat-service; \
	set -a; source .env; set +a; \
	go run ./cmd/server

dev-backends: check-env
	@set -euo pipefail; \
	profile_pid=""; \
	listing_pid=""; \
	bff_pid=""; \
	chat_pid=""; \
	cleanup() { \
		if [[ -n "$$profile_pid" ]]; then kill "$$profile_pid" 2>/dev/null || true; fi; \
		if [[ -n "$$listing_pid" ]]; then kill "$$listing_pid" 2>/dev/null || true; fi; \
		if [[ -n "$$bff_pid" ]]; then kill "$$bff_pid" 2>/dev/null || true; fi; \
		if [[ -n "$$chat_pid" ]]; then kill "$$chat_pid" 2>/dev/null || true; fi; \
	}; \
	trap cleanup INT TERM EXIT; \
	( cd backends/profile-service; set -a; source .env; set +a; go run ./cmd/server ) & profile_pid=$$!; \
	sleep 1; \
	( cd backends/listing-service; source venv/bin/activate; uvicorn app.main:app --port 8000 ) & listing_pid=$$!; \
	sleep 1; \
	( cd backends/bff; set -a; source .env; set +a; go run ./cmd/server ) & bff_pid=$$!; \
	sleep 1; \
	( cd backends/chat-service; set -a; source .env; set +a; go run ./cmd/server ) & chat_pid=$$!; \
	echo "profile-service pid=$$profile_pid"; \
	echo "listing-service pid=$$listing_pid"; \
	echo "bff pid=$$bff_pid"; \
	echo "chat-service pid=$$chat_pid"; \
	wait "$$profile_pid" "$$bff_pid" "$$chat_pid"

dev-frontends:
	@node run-frontends.js

dev-frontends:
	@node run-frontends.js

test-profile:
	@cd backends/profile-service; \
	go test ./...

test-bff:
	@cd backends/bff; \
	go test ./...

test-chat:
	@cd backends/chat-service; \
	go test ./...

test-backends: test-profile test-bff test-chat

test-bff-race:
	@cd backends/bff; \
	go test -race ./internal/http/... ./internal/session/... ./internal/downstream/...

test-profile-race:
	@cd backends/profile-service; \
	go test -race ./internal/http/... ./internal/token/...

test-auth-race: test-bff-race test-profile-race

docker-backends-up: check-env
	@docker compose -f backends/docker-compose.yml up --build -d

docker-backends-down:
	@docker compose -f backends/docker-compose.yml down

docker-backends-logs:
	@docker compose -f backends/docker-compose.yml logs -f

docker-backends-build:
	@docker compose -f backends/docker-compose.yml build
