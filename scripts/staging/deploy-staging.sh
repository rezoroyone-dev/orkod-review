#!/bin/bash
# Staging Deployment Script for ORKOD
# Deploys staging stack with validation
# Usage: ./deploy-staging.sh [--dry-run]

set -euo pipefail

DRY_RUN=false
if [[ "${1:-}" == "--dry-run" ]]; then
    DRY_RUN=true
fi

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }
log_step() { echo -e "${BLUE}[STEP]${NC} $*"; }

# Run preflight checks first
log_step "Running preflight checks..."
if ! ./scripts/staging/preflight-checks.sh; then
    log_error "Preflight checks failed. Aborting deployment."
    exit 1
fi

# Create required directories
log_step "Creating required directories..."
mkdir -p ./volumes/data/db_staging \
    ./volumes/backups_staging \
    ./volumes/pranicHealing/dataRoot \
    ./volumes/sites \
    ./volumes/caddy/data \
    ./volumes/caddy/config \
    ./volumes/caddy/logs

# Ensure shared network exists
log_step "Ensuring shared_network exists..."
if ! docker network ls --format '{{.Name}}' | grep -q '^shared_network$'; then
    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY-RUN] Would create shared_network"
    else
        docker network create shared_network
        log_info "Created shared_network"
    fi
fi

# Build images
log_step "Building Docker images..."
if [[ "$DRY_RUN" == "true" ]]; then
    log_info "[DRY-RUN] Would build: phealing-server:1.25 and frontend"
else
    docker compose -f docker-compose.staging.yml build --no-cache
    log_info "Images built successfully"
fi

# Deploy stack
log_step "Deploying staging stack..."
if [[ "$DRY_RUN" == "true" ]]; then
    log_info "[DRY-RUN] Would run: docker compose -f docker-compose.staging.yml up -d"
else
    docker compose -f docker-compose.staging.yml up -d
    log_info "Stack deployed"
fi

# Wait for health checks
log_step "Waiting for services to become healthy..."
if [[ "$DRY_RUN" == "true" ]]; then
    log_info "[DRY-RUN] Would wait for health checks"
else
    # Wait for db
    log_info "Waiting for database..."
    for i in {1..30}; do
        if docker compose -f docker-compose.staging.yml ps db | grep -q "healthy"; then
            log_info "Database healthy"
            break
        fi
        sleep 2
        if [[ $i -eq 30 ]]; then
            log_error "Database health check timeout"
            exit 1
        fi
    done
    
    # Wait for app
    log_info "Waiting for application..."
    for i in {1..30}; do
        if docker compose -f docker-compose.staging.yml ps app | grep -q "healthy"; then
            log_info "Application healthy"
            break
        fi
        sleep 2
        if [[ $i -eq 30 ]]; then
            log_error "Application health check timeout"
            exit 1
        fi
    done
    
    # Wait for caddy
    log_info "Waiting for Caddy..."
    sleep 10
    if docker compose -f docker-compose.staging.yml ps caddy | grep -q "Up"; then
        log_info "Caddy running"
    else
        log_warn "Caddy may still be starting"
    fi
fi

# Run health verification
log_step "Running health verification..."
if [[ "$DRY_RUN" == "true" ]]; then
    log_info "[DRY-RUN] Would run health verification"
else
    ./scripts/staging/verify-health.sh
fi

log_info "========================================="
log_info "Staging deployment complete"
log_info "========================================="
log_info "Staging URL: https://staging.orkodcenter.com"
log_info "Health check: https://staging.orkodcenter.com/api/public/health"
log_info "Readiness: https://staging.orkodcenter.com/api/public/ready"
log_info "Metrics (internal): https://staging.orkodcenter.com/api/internal/metrics"