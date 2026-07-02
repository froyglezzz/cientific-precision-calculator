# Convenience wrapper around the common commands. Optional — every target maps
# to a plain command documented in the README. Requires `make` (preinstalled on
# macOS/Linux; on Windows use Git Bash/WSL or run the underlying commands).

.PHONY: help \
        backend-test backend-cover backend-run backend-vet \
        frontend-install frontend-test frontend-cover frontend-dev frontend-build \
        up down logs

help:
	@echo "Backend:"
	@echo "  make backend-test    - run Go unit tests"
	@echo "  make backend-cover   - run Go tests with a coverage report"
	@echo "  make backend-run     - run the API locally on :8080"
	@echo "Frontend:"
	@echo "  make frontend-install- install npm dependencies"
	@echo "  make frontend-test   - run the Vitest suite"
	@echo "  make frontend-cover  - run tests with a coverage report"
	@echo "  make frontend-dev    - start the Vite dev server on :5173"
	@echo "Docker:"
	@echo "  make up              - build & run the full stack (compose)"
	@echo "  make down            - stop the stack"

# ---- Backend ----
backend-test:
	cd backend && go test ./...

backend-cover:
	cd backend && go test ./... -coverprofile=coverage.out && go tool cover -func=coverage.out

backend-vet:
	cd backend && go vet ./...

backend-run:
	cd backend && go run .

# ---- Frontend ----
frontend-install:
	cd frontend && npm install

frontend-test:
	cd frontend && npm test

frontend-cover:
	cd frontend && npm run coverage

frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

# ---- Docker ----
up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f
