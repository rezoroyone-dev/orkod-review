#!/bin/bash
# Staging Health Verification for ORKOD
# Validates all critical endpoints after deployment
# Usage: ./verify-health.sh

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

BASE_URL="${STAGING_URL:-https://staging.orkodcenter.com}"
METRICS_KEY="${METRICS_API_KEY:-}"

FAILURES=0

check_endpoint() {
    local name="$1"
    local url="$2"
    local expected_status="${3:-200}"
    local headers="${4:-}"
    
    log_info "Checking $name: $url"
    
    local cmd="curl -s -o /dev/null -w '%{http_code}' --max-time 10"
    if [[ -n "$headers" ]]; then
        cmd="$cmd $headers"
    fi
    cmd="$cmd '$url'"
    
    local status
    status=$(eval "$cmd" 2>/dev/null || echo "000")
    
    if [[ "$status" == "$expected_status" ]]; then
        log_info "$name: HTTP $status ✓"
        return 0
    else
        log_error "$name: HTTP $status (expected $expected_status)"
        ((FAILURES++))
        return 1
    fi
}

# Check HTTPS and certificates
check_https() {
    log_info "Checking HTTPS certificate..."
    local cert_info
    cert_info=$(echo | openssl s_client -connect staging.orkodcenter.com:443 -servername staging.orkodcenter.com 2>/dev/null | openssl x509 -noout -subject -issuer -dates 2>/dev/null || echo "FAILED")
    if [[ "$cert_info" != "FAILED" ]]; then
        log_info "Certificate valid:"
        echo "$cert_info" | while IFS= read -r line; do
            log_info "  $line"
        done
    else
        log_error "Certificate check failed"
        ((FAILURES++))
    fi
}

# Main checks
echo "========================================="
echo "ORKOD Staging Health Verification"
echo "Base URL: $BASE_URL"
echo "========================================="

# Frontend loads
check_endpoint "Frontend" "$BASE_URL/" 200

# Health endpoints
check_endpoint "Liveness (/api/public/health)" "$BASE_URL/api/public/health" 200
check_endpoint "Readiness (/api/public/ready)" "$BASE_URL/api/public/ready" 200

# API proxy works (should return 401/403 for unauthenticated, not 502/503)
check_endpoint "API root (/api/)" "$BASE_URL/api/" 401

# Internal metrics - protected
if [[ -n "$METRICS_KEY" ]]; then
    check_endpoint "Metrics (with key)" "$BASE_URL/api/internal/metrics" 200 "-H \"X-Metrics-Key: $METRICS_KEY\""
    check_endpoint "Metrics (without key)" "$BASE_URL/api/internal/metrics" 401
else
    log_warn "METRICS_API_KEY not provided, skipping metrics check"
fi

# PWA files
check_endpoint "Service Worker" "$BASE_URL/sw.js" 200
check_endpoint "Manifest" "$BASE_URL/manifest.webmanifest" 200

# HTTPS certificate
check_https

# Caddy admin should be off
check_endpoint "Caddy admin (should be 404)" "$BASE_URL:2019/" 404

# Security headers check
log_info "Checking security headers..."
HEADERS=$(curl -s -I --max-time 10 "$BASE_URL/" 2>/dev/null || echo "")
for header in "Strict-Transport-Security" "X-Content-Type-Options" "X-Frame-Options" "Content-Security-Policy" "Referrer-Policy" "Permissions-Policy"; do
    if echo "$HEADERS" | grep -qi "$header"; then
        log_info "Header present: $header"
    else
        log_warn "Header missing: $header"
    fi
done

echo "========================================="
if [[ $FAILURES -eq 0 ]]; then
    log_info "All health checks PASSED"
    exit 0
else
    log_error "$FAILURES health check(s) FAILED"
    exit 1
fi