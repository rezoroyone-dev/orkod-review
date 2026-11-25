#!/bin/bash
# Staging Rollback Script for ORKOD
# Rolls back to the previous application version
# Usage: ./rollback-staging.sh [--confirm]

set -euo pipefail

CONFIRM=false
if [[ "${1:-}" == "--confirm" ]]; then
    CONFIRM=true
fi

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

# Check for previous image tag
PREVIOUS_IMAGE="${PREVIOUS_IMAGE:-phealing-server:previous}"

log_info "Staging Rollback for ORKOD"
log_info "Target image: $PREVIOUS_IMAGE"

if [[ "$CONFIRM" != "true" ]]; then
    log_warn "This will rollback the application to the previous version."
    log_warn "Database will NOT be rolled back (only application code)."
    log_warn "Run with --confirm to proceed."
    exit 1
fi

# Check if previous image exists
if ! docker image inspect "$PREVIOUS_IMAGE" >/dev/null 2>&1; then
    log_error "Previous image not found: $PREVIOUS_IMAGE"
    log_info "Available images:"
    docker images phealing-server --format "table {{.Repository}}\t{{.Tag}}\t{{.CreatedAt}}\t{{.Size}}"
    exit 1
fi

log_info "Rolling back to $PREVIOUS_IMAGE..."

# Tag current as backup
CURRENT_IMAGE=$(docker compose -f docker-compose.staging.yml images --format "{{.Repository}}:{{.Tag}}" app 2>/dev/null | head -1 || echo "phealing-server:1.25")
if [[ "$CURRENT_IMAGE" != "$PREVIOUS_IMAGE" ]]; then
    docker tag "$CURRENT_IMAGE" "phealing-server:rollback-backup-$(date +%s)" 2>/dev/null || true
    log_info "Current image tagged as backup"
fi

# Update compose to use previous image
# We'll use docker compose with an override
cat > docker-compose.rollback.yml <<EOF
services:
  app:
    image: $PREVIOUS_IMAGE
EOF

log_info "Stopping current app..."
docker compose -f docker-compose.staging.yml stop app

log_info "Starting app with previous image..."
docker compose -f docker-compose.staging.yml -f docker-compose.rollback.yml up -d app

# Clean up rollback compose file
rm -f docker-compose.rollback.yml

# Wait for health check
log_info "Waiting for health check..."
for i in {1..30}; do
    if docker compose -f docker-compose.staging.yml ps app | grep -q "healthy"; then
        log_info "Application healthy after rollback"
        break
    fi
    sleep 2
    if [[ $i -eq 30 ]]; then
        log_error "Health check timeout after rollback"
        exit 1
    fi
done

# Verify health
./scripts/staging/verify-health.sh

log_info "Rollback complete"
log_info "Previous version restored: $PREVIOUS_IMAGE"