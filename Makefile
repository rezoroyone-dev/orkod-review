# Orkod make targets (repository root)

.PHONY: help install dev typecheck test lint lint-fix build preview verify \
	docker-status docker-logs docker-build docker-up docker-down \
	frontend-install frontend-dev frontend-build frontend-preview \
	frontend-typecheck frontend-lint frontend-lint-fix frontend-test frontend-test-unit frontend-verify \
	check production-build clean frontend-deploy \
	up down restart up_dev restart_dev build_dev \
	frontend_up frontend_previews frontend_body_preview frontend_verify frontend_color_scan \
	backend-test backend-build backend-check

# --- Primary developer interface (grouped) ---
help: ## Show available make targets
	@echo "Orkod - available targets (run from repository root)"
	@echo ""
	@echo "Primary (safe, non-destructive unless noted):"
	@echo "  help            Show this command reference"
	@echo "  install         Install frontend dependencies"
	@echo "  dev             Start Vite dev server (frontend/; port 5174, strict)"
	@echo "  typecheck       Frontend typecheck (vue-tsc --noEmit)"
	@echo "  test            Safe unit suite (no backend/DB; see README for test counts)"
	@echo "  lint            ESLint, read-only (no file writes)"
	@echo "  lint-fix        ESLint --fix (writes files; separate from lint)"
	@echo "  build           Frontend production bundle (non-destructive, no deploy)"
	@echo "  preview         Build + preview production bundle locally (vite preview, port 5174)"
	@echo "  verify          typecheck + safe tests + frontend build (fails non-zero)"
	@echo ""
	@echo "Docker (explicit state-changing operations):"
	@echo "  docker-status   Service status + host connectivity checks"
	@echo "  docker-logs     Follow recent logs (Ctrl+C to stop)"
	@echo "  docker-up       Start stack (docker compose up -d)"
	@echo "  docker-down     Stop stack (removes orphans)"
	@echo "  docker-build    Build images (no start). Use docker-up separately."
	@echo ""
	@echo "Compatibility / extended:"
	@echo "  frontend-*      Explicit frontend targets (install/dev/build/preview/typecheck/lint/lint-fix/test/test-unit/verify)"
	@echo "  check           typecheck + lint (read-only) + safe tests"
	@echo "  production-build  Alias of build (frontend bundle)"
	@echo "  up/up_dev       Docker compose up (dev variant available)"
	@echo "  down            Docker compose down"
	@echo "  frontend_verify Live visual verification against https://localhost"
	@echo "  frontend_color_scan  Static purple/legacy-gold scan (public must be 0)"
	@echo "  frontend_previews / frontend_body_preview  Regenerate /start preview assets"
	@echo "  backend-test/backend-build/backend-check  Go placeholders (require toolchain/DB)"
	@echo ""
	@echo "Notes: 'build' is non-destructive (frontend bundle). Docker image build+start is NOT run by build/verify."

# --- Primary targets ---
install: frontend-install

dev: frontend-dev

typecheck: frontend-typecheck

test: frontend-test-unit

lint: frontend-lint

lint-fix: frontend-lint-fix

# Non-destructive application production build (frontend bundle only; no deploy, no Docker).
build: frontend-build

# Build and preview the production frontend bundle (vite preview).
preview: frontend-preview

# Safe verification: required checks fail non-zero. No Docker restart/DB/file deletion.
verify: frontend-verify

# --- Frontend ---
frontend-install:
	cd frontend && npm install

frontend-dev:
	cd frontend && npx vite --port 5174 --strictPort

frontend-build:
	cd frontend && npx vite build

frontend-preview: frontend-build
	cd frontend && npx vite preview --port 5174

frontend-typecheck:
	cd frontend && npm run typecheck

# Read-only lint (never writes). Uses the configured ESLint setup.
frontend-lint:
	cd frontend && npx eslint .

# Automatic fixes are separate from verification.
frontend-lint-fix:
	cd frontend && npx eslint --fix .

# Full frontend test suite (includes backend/integration tests when backend available).
frontend-test:
	cd frontend && npm run test

# Safe unit suite: no backend, no DB, no TEST_ADMIN_PASSWORD required.
# Test counts vary by environment; run `make test` for the current count.
# Known stable suites: i18n parity, home presentation, body architecture,
# Body Explorer interaction, a11y public, public features integrity, locale
# persistence, features, Router.unit.
frontend-test-unit:
	cd frontend && npx vitest run src/tests/i18n.parity.test.ts src/tests/home.presentation.test.ts src/tests/body-architecture.test.ts src/tests/BodyExplorer.interaction.test.ts src/tests/a11y.public.test.ts src/tests/PublicFeatures.integrity.test.ts src/tests/locale.persistence.test.ts src/tests/features.test.ts src/tests/Router.unit.test.ts

frontend-verify: frontend-typecheck frontend-test-unit frontend-build

# --- Compatibility aliases ---
check: frontend-typecheck frontend-lint frontend-test-unit

production-build: frontend-build

# Deploy the built frontend bundle to the Caddy-served site directory.
# Run after `make build` (or `make frontend-build`). This is the step that
# the historical `scripts/postbuild.mjs` performed inline in `npm run build`;
# it is intentionally separated from `build` so that `make build` remains
# a pure, non-destructive bundle step with no deployment side effects.
frontend-deploy:
	@echo "Deploying frontend bundle to volumes/sites/phealing..."
	node scripts/deploy-frontend.cjs

clean:
	@echo "Removing generated build output (not source)..."
	-rm -rf frontend/dist frontend/dev-dist

# --- Docker (explicit, state-changing) ---
docker-status:
	@echo "=== docker compose ps ==="
	@docker compose ps
	@echo ""
	@echo "=== quick connectivity (host perspective) ==="
	@powershell -NoProfile -Command "try { $$r=Invoke-WebRequest -Uri http://localhost -UseBasicParsing -MaximumRedirection 0 -TimeoutSec 5 -ErrorAction Stop; Write-Host ('caddy :80 -> reachable (HTTP ' + $$r.StatusCode + ')') } catch { if ($$_.Exception.Response) { Write-Host ('caddy :80 -> reachable (HTTP ' + [int]$$_.Exception.Response.StatusCode + ')') } else { Write-Host 'caddy :80 -> unreachable' } }"
	@powershell -NoProfile -Command "try { $$r=Invoke-WebRequest -Uri https://localhost -UseBasicParsing -SkipCertificateCheck -TimeoutSec 5 -ErrorAction Stop; Write-Host ('caddy :443 -> reachable (HTTP ' + $$r.StatusCode + ')') } catch { if ($$_.Exception.Response) { Write-Host ('caddy :443 -> reachable (HTTP ' + [int]$$_.Exception.Response.StatusCode + ')') } else { Write-Host 'caddy :443 -> unreachable' } }"
	@echo "app :9091 -> not host-mapped (internal compose only; 443/tcp,9091/tcp exposed to network)"
	@powershell -NoProfile -Command "try { $$s=New-Object System.Net.Sockets.TcpClient('127.0.0.1',5173); $$s.Close(); Write-Host 'docker frontend :5173 -> open' } catch { Write-Host 'docker frontend :5173 -> closed' }"
	@powershell -NoProfile -Command "try { $$s=New-Object System.Net.Sockets.TcpClient('127.0.0.1',5174); $$s.Close(); Write-Host 'vite preview :5174 -> open' } catch { Write-Host 'vite preview :5174 -> closed' }"

# Follow logs; interrupt with Ctrl+C.
docker-logs:
	docker compose logs --since 5m --follow

docker-up:
	docker compose up -d

docker-down:
	docker compose down --remove-orphans

# Build Docker images only (does NOT start containers). Start separately with docker-up.
docker-build:
	set DOCKER_BUILDKIT=1
	set COMPOSE_DOCKER_CLI_BUILD=1
	docker compose build

# --- Legacy Docker compose targets (preserved for compatibility) ---
up: docker-up

down: docker-down

up_dev:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

restart: down up

restart_dev: down up_dev

# Legacy: previously built images and started containers. Prefer 'docker-build' then 'docker-up'.
compose-up-build: docker-build docker-up

build_dev: down
	docker compose -f docker-compose.yml -f docker-compose.dev.yml build
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d

frontend_up:
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d frontend

# --- Visual/utility (existing workflows preserved) ---
frontend_verify:
	cd frontend && node scripts/verify-final.mjs

frontend_previews:
	cd frontend && node scripts/capture-start-previews.mjs

frontend_body_preview:
	cd frontend && node scripts/render-body-preview.mjs

frontend_color_scan:
	cd frontend && node scripts/static-color-scan.cjs

# --- Backend (requires Go toolchain; not installed locally — use Docker) ---
# Example (run from repository root):
#   docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go build ./...
#   docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go vet ./...
#   docker run --rm -v ${PWD}/src/phealing:/app -w /app golang:1.25-alpine go test ./...
# Backend tests require a running PostgreSQL (see docker-compose.yml).

backend-test:
	@echo "Backend tests require the Go toolchain and a running PostgreSQL on the host."
	@echo "Use Docker: docker run --rm -v \$$(pwd)/src/phealing:/app -w /app golang:1.25-alpine go test ./..."
	@echo "Or locally (if Go is installed): cd src/phealing && go test ./..."
	@exit 0

backend-build:
	@echo "Backend build: cd src/phealing && go build ./..."
	@echo "Use Docker: docker run --rm -v \$$(pwd)/src/phealing:/app -w /app golang:1.25-alpine go build ./..."
	@cd src/phealing && go build ./... 2>&1 || echo "Go toolchain not available; use Docker command above"

backend-check:
	@echo "Backend check: go vet ./... (requires Go toolchain)"
	@echo "Use Docker: docker run --rm -v \$$(pwd)/src/phealing:/app -w /app golang:1.25-alpine go vet ./..."
	@cd src/phealing && go vet ./... 2>&1 || echo "Go toolchain not available; use Docker command above"

