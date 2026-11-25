#!/bin/bash
# Staging Load Test for ORKOD
# Gradual load testing: 10 -> 25 -> 50 -> 100 concurrent users
# Usage: ./load-test.sh [--quick]
#
# Requires: hey (https://github.com/rakyll/hey) or vegeta

set -euo pipefail

QUICK=false
if [[ "${1:-}" == "--quick" ]]; then
    QUICK=true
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

BASE_URL="${STAGING_URL:-https://staging.orkodcenter.com}"
METRICS_KEY="${METRICS_API_KEY:-}"

# Check for load testing tool
check_tool() {
    if command -v hey &> /dev/null; then
        TOOL="hey"
        log_info "Using hey for load testing"
    elif command -v vegeta &> /dev/null; then
        TOOL="vegeta"
        log_info "Using vegeta for load testing"
    else
        log_error "No load testing tool found. Install 'hey' or 'vegeta'"
        log_info "  hey: go install github.com/rakyll/hey@latest"
        log_info "  vegeta: go install github.com/tsenart/vegeta@latest"
        exit 1
    fi
}

run_hey() {
    local url="$1"
    local concurrency="$2"
    local duration="${3:-30}"
    local headers="${4:-}"
    
    local cmd="hey -c $concurrency -z ${duration}s"
    if [[ -n "$headers" ]]; then
        cmd="$cmd $headers"
    fi
    cmd="$cmd '$url'"
    
    log_info "Running: $cmd"
    eval "$cmd"
}

run_vegeta() {
    local url="$1"
    local concurrency="$2"
    local duration="${3:-30}"
    local rate=$((concurrency * 2))  # approximate rate
    
    echo "GET $url" | vegeta attack -rate=$rate -duration=${duration}s -workers=$concurrency | vegeta report
}

run_load_test() {
    local name="$1"
    local url="$2"
    local concurrency="$2"
    local duration="${4:-30}"
    local headers="${5:-}"
    
    log_step "Load Test: $name (${concurrency} users, ${duration}s)"
    
    if [[ "$TOOL" == "hey" ]]; then
        run_hey "$url" "$concurrency" "$duration" "$headers"
    else
        run_vegeta "$url" "$concurrency" "$duration"
    fi
}

# Test endpoints
test_endpoints() {
    local concurrency="$1"
    local duration="${2:-30}"
    
    log_info "Testing endpoints at $concurrency concurrent users..."
    
    # Health endpoints (lightweight)
    run_load_test "Health" "$BASE_URL/api/public/health" "$concurrency" "$duration"
    
    # Frontend (static assets)
    run_load_test "Frontend" "$BASE_URL/" "$concurrency" "$duration"
    
    # API endpoints (require auth, will return 401 - that's OK)
    run_load_test "API Root" "$BASE_URL/api/" "$concurrency" "$duration"
    
    # Body Explorer API
    run_load_test "Body Regions" "$BASE_URL/api/body/regions" "$concurrency" "$duration"
    
    # Conditions API
    run_load_test "Conditions" "$BASE_URL/api/conditions" "$concurrency" "$duration"
    
    # Practitioners API
    run_load_test "Practitioners" "$BASE_URL/api/practitioners" "$concurrency" "$duration"
}

# Monitor system resources during test
monitor_resources() {
    local duration="$1"
    log_info "Monitoring system resources for ${duration}s..."
    
    for i in $(seq 1 $duration); do
        # Docker stats
        docker stats --no-stream --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.BlockIO}}" 2>/dev/null | head -10
        
        # Database connections
        docker exec phealing_db_staging psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT count(*) FROM pg_stat_activity;" 2>/dev/null | xargs -I {} echo "DB connections: {}"
        
        sleep 1
    done
}

# Main
echo "========================================="
echo "ORKOD Staging Load Test"
echo "Base URL: $BASE_URL"
echo "========================================="

check_tool

# Load test stages
stages=(
    "10 60"   # 10 users, 60s
    "25 60"   # 25 users, 60s
    "50 60"   # 50 users, 60s
    "100 60"  # 100 users, 60s
)

if [[ "$QUICK" == "true" ]]; then
    stages=(
        "10 15"
        "25 15"
        "50 15"
    )
    log_warn "Quick mode: reduced duration"
fi

for stage in "${stages[@]}"; do
    read -r concurrency duration <<< "$stage"
    
    log_step "=== Stage: $concurrency concurrent users ==="
    
    # Start resource monitoring in background
    monitor_resources "$duration" &
    MONITOR_PID=$!
    
    # Run load test
    test_endpoints "$concurrency" "$duration"
    
    # Wait for monitoring
    wait $MONITOR_PID
    
    # Check error rates from hey output (if using hey)
    if [[ "$TOOL" == "hey" ]]; then
        log_warn "Review hey output above for error rates and latency percentiles"
        log_warn "Stop if error rate > 5% or p99 latency > 5s"
    fi
    
    # Brief pause between stages
    if [[ "$concurrency" -lt 100 ]]; then
        log_info "Pausing 10s before next stage..."
        sleep 10
    fi
done

# Final metrics collection
log_step "Collecting final metrics..."

# Application metrics
if [[ -n "$METRICS_KEY" ]]; then
    log_info "Application metrics:"
    curl -s -H "X-Metrics-Key: $METRICS_KEY" "$BASE_URL/api/internal/metrics" | grep -E '(http_requests_total|http_request_duration_seconds|go_goroutines|go_memstats)' | head -20
fi

# Database stats
log_info "Database stats:"
docker exec phealing_db_staging psql -U "$DB_USER" -d "$DB_NAME" -c "
SELECT 
    datname,
    numbackends,
    xact_commit,
    xact_rollback,
    blks_read,
    blks_hit,
    tup_returned,
    tup_fetched,
    tup_inserted,
    tup_updated,
    tup_deleted
FROM pg_stat_database 
WHERE datname = '$DB_NAME';
" 2>/dev/null || log_warn "Could not fetch DB stats"

# Container resource usage
log_info "Final container resource usage:"
docker stats --no-stream --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}\t{{.NetIO}}\t{{.BlockIO}}"

echo "========================================="
log_info "Load test complete"
log_info "Review metrics above for:"
log_info "  - RPS (requests per second)"
log_info "  - p50, p95, p99 latency"
log_info "  - Error rate (should be < 1% for 2xx/4xx, 0% for 5xx)"
log_info "  - CPU/Memory usage per container"
log_info "  - Database connection count"
echo "========================================="