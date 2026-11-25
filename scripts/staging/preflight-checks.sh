#!/bin/bash
# Staging Preflight Checks for ORKOD
# Validates all prerequisites before deployment
# Usage: ./preflight-checks.sh

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

FAILURES=0

check_docker() {
    log_info "Checking Docker availability..."
    if ! command -v docker &> /dev/null; then
        log_error "Docker not installed"
        ((FAILURES++))
        return
    fi
    if ! docker info &> /dev/null; then
        log_error "Docker daemon not running"
        ((FAILURES++))
        return
    fi
    local version=$(docker version --format '{{.Server.Version}}' 2>/dev/null || echo "unknown")
    log_info "Docker version: $version"
}

check_docker_compose() {
    log_info "Checking Docker Compose availability..."
    if ! command -v docker &> /dev/null || ! docker compose version &> /dev/null; then
        log_error "Docker Compose not available"
        ((FAILURES++))
        return
    fi
    local version=$(docker compose version --short 2>/dev/null || echo "unknown")
    log_info "Docker Compose version: $version"
}

check_env_file() {
    log_info "Checking .env.staging..."
    if [[ ! -f ".env.staging" ]]; then
        log_error ".env.staging not found. Copy .env.staging.example and fill in secrets."
        ((FAILURES++))
        return
    fi
    
    # Source the env file to check values
    set -a
    source .env.staging
    set +a
    
    local placeholders=(
        "JWT_SECRET:REPLACE_WITH_SECURE_256_BIT_SECRET"
        "DB_PASSWORD:REPLACE_WITH_SECURE_PASSWORD"
        "ADMIN_PASSWORD:REPLACE_WITH_SECURE_ADMIN_PASSWORD"
        "METRICS_API_KEY:REPLACE_WITH_SECURE_METRICS_KEY"
    )
    
    for ph in "${placeholders[@]}"; do
        local var="${ph%%:*}"
        local placeholder="${ph##*:}"
        if [[ "${!var}" == "$placeholder" ]]; then
            log_error "$var still contains placeholder value"
            ((FAILURES++))
        else
            log_info "$var: configured"
        fi
    done
    
    # Check JWT_SECRET length (should be at least 32 chars for 256-bit)
    if [[ ${#JWT_SECRET} -lt 32 ]]; then
        log_error "JWT_SECRET too short (minimum 32 characters)"
        ((FAILURES++))
    fi
    
    # Check required variables
    local required=("DB_USER" "DB_NAME" "DB_HOST" "DB_PORT" "CORS_ALLOWED_ORIGINS" "TRUSTED_PROXY_CIDRS")
    for var in "${required[@]}"; do
        if [[ -z "${!var:-}" ]]; then
            log_error "$var is not set"
            ((FAILURES++))
        fi
    done
}

check_frontend_env() {
    log_info "Checking frontend/.env.staging..."
    if [[ ! -f "frontend/.env.staging" ]]; then
        log_error "frontend/.env.staging not found"
        ((FAILURES++))
        return
    fi
    
    set -a
    source frontend/.env.staging
    set +a
    
    if [[ -z "${VITE_API_BASE_URL:-}" ]]; then
        log_error "VITE_API_BASE_URL not set in frontend/.env.staging"
        ((FAILURES++))
    elif [[ "$VITE_API_BASE_URL" != https://* ]]; then
        log_warn "VITE_API_BASE_URL should use HTTPS"
    fi
}

check_dns() {
    log_info "Checking DNS for staging.orkodcenter.com..."
    if command -v dig &> /dev/null; then
        if dig +short staging.orkodcenter.com A | grep -q '^[0-9]'; then
            local ip=$(dig +short staging.orkodcenter.com A | head -1)
            log_info "A record found: $ip"
        else
            log_error "staging.orkodcenter.com A record not found"
            ((FAILURES++))
        fi
    elif command -v nslookup &> /dev/null; then
        if nslookup staging.orkodcenter.com 2>/dev/null | grep -q 'Address:'; then
            local ip=$(nslookup staging.orkodcenter.com 2>/dev/null | grep 'Address:' | tail -1 | awk '{print $2}')
            log_info "A record found: $ip"
        else
            log_error "staging.orkodcenter.com A record not found"
            ((FAILURES++))
        fi
    else
        log_warn "dig/nslookup not available, skipping DNS check"
    fi
}

check_ports() {
    log_info "Checking required ports (80, 443)..."
    for port in 80 443; do
        if ss -tuln 2>/dev/null | grep -q ":$port "; then
            log_warn "Port $port already in use"
        else
            log_info "Port $port available"
        fi
    done
}

check_shared_network() {
    log_info "Checking Docker shared_network..."
    if docker network ls --format '{{.Name}}' | grep -q '^shared_network$'; then
        log_info "shared_network exists"
    else
        log_warn "shared_network not found, will be created on deploy"
    fi
}

check_volumes() {
    log_info "Checking volume directories..."
    local dirs=(
        "./volumes/data/db_staging"
        "./volumes/backups_staging"
        "./volumes/pranicHealing/dataRoot"
        "./volumes/sites"
        "./volumes/caddy/data"
        "./volumes/caddy/config"
        "./volumes/caddy/logs"
        "./frontend/dist"
    )
    for dir in "${dirs[@]}"; do
        if [[ -d "$dir" ]]; then
            log_info "Directory exists: $dir"
        else
            log_warn "Directory missing (will be created): $dir"
        fi
    done
}

check_compose_config() {
    log_info "Validating Docker Compose configuration..."
    if docker compose -f docker-compose.staging.yml config > /dev/null 2>&1; then
        log_info "Compose configuration valid"
    else
        log_error "Compose configuration invalid"
        docker compose -f docker-compose.staging.yml config 2>&1 | head -20
        ((FAILURES++))
    fi
}

check_caddy_config() {
    log_info "Checking Caddyfile.staging syntax..."
    if [[ -f "./volumes/caddy/Caddyfile.staging" ]]; then
        log_info "Caddyfile.staging found"
    else
        log_error "Caddyfile.staging not found"
        ((FAILURES++))
    fi
}

# Main
echo "========================================="
echo "ORKOD Staging Preflight Checks"
echo "========================================="

check_docker
check_docker_compose
check_env_file
check_frontend_env
check_dns
check_ports
check_shared_network
check_volumes
check_compose_config
check_caddy_config

echo "========================================="
if [[ $FAILURES -eq 0 ]]; then
    log_info "All preflight checks PASSED"
    exit 0
else
    log_error "$FAILURES preflight check(s) FAILED"
    exit 1
fi