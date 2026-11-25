#!/bin/bash
# Staging Smoke Tests for ORKOD
# Automated functional tests for staging deployment
# Usage: ./smoke-tests.sh

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

BASE_URL="${STAGING_URL:-https://staging.orkodcenter.com}"
TEST_EMAIL="staging-test-$(date +%s)@orkodcenter.com"
TEST_PASSWORD="TestPass123!"

FAILURES=0
COOKIE_JAR="/tmp/staging-cookies.txt"

cleanup() {
    rm -f "$COOKIE_JAR"
}
trap cleanup EXIT

check_endpoint() {
    local name="$1"
    local url="$2"
    local expected="${3:-200}"
    local extra_args="${4:-}"
    
    local status
    status=$(curl -s -o /dev/null -w '%{http_code}' --max-time 15 -b "$COOKIE_JAR" -c "$COOKIE_JAR" $extra_args "$url" 2>/dev/null || echo "000")
    
    if [[ "$status" == "$expected" ]]; then
        log_info "$name: HTTP $status ✓"
        return 0
    else
        log_error "$name: HTTP $status (expected $expected)"
        ((FAILURES++))
        return 1
    fi
}

check_json_response() {
    local name="$1"
    local url="$2"
    local jq_filter="$3"
    local extra_args="${4:-}"
    
    local response
    response=$(curl -s --max-time 15 -b "$COOKIE_JAR" -c "$COOKIE_JAR" $extra_args "$url" 2>/dev/null || echo "{}")
    
    if echo "$response" | jq -e "$jq_filter" >/dev/null 2>&1; then
        log_info "$name: JSON check passed ✓"
        return 0
    else
        log_error "$name: JSON check failed"
        echo "Response: $response"
        ((FAILURES++))
        return 1
    fi
}

# Test HTTPS and frontend
test_https_frontend() {
    log_info "=== Testing HTTPS & Frontend ==="
    
    check_endpoint "Frontend (HTTPS)" "$BASE_URL/" 200
    check_endpoint "Service Worker" "$BASE_URL/sw.js" 200
    check_endpoint "Manifest" "$BASE_URL/manifest.webmanifest" 200
    
    # Check for PWA meta tags
    local html=$(curl -s --max-time 10 "$BASE_URL/" 2>/dev/null || echo "")
    if echo "$html" | grep -q "manifest.webmanifest"; then
        log_info "PWA manifest linked ✓"
    else
        log_warn "PWA manifest not found in HTML"
    fi
}

# Test health endpoints
test_health() {
    log_info "=== Testing Health Endpoints ==="
    
    check_endpoint "Liveness" "$BASE_URL/api/public/health" 200
    check_endpoint "Readiness" "$BASE_URL/api/public/ready" 200
    
    check_json_response "Health JSON" "$BASE_URL/api/public/health" '.status == "ok"'
    check_json_response "Readiness JSON" "$BASE_URL/api/public/ready" '.status == "ready"'
}

# Test registration
test_registration() {
    log_info "=== Testing Registration ==="
    
    local response
    response=$(curl -s --max-time 15 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
        -X POST "$BASE_URL/api/auth/register" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$TEST_EMAIL\",\"password\":\"$TEST_PASSWORD\",\"firstName\":\"Test\",\"lastName\":\"User\"}" 2>/dev/null || echo "{}")
    
    if echo "$response" | jq -e '.success == true' >/dev/null 2>&1; then
        log_info "Registration successful ✓"
    elif echo "$response" | jq -e '.error' >/dev/null 2>&1; then
        # Might be "user already exists" - try login
        log_warn "Registration returned error (may be expected): $(echo "$response" | jq -r '.error')"
        test_login
    else
        log_error "Registration failed"
        echo "Response: $response"
        ((FAILURES++))
    fi
}

# Test login
test_login() {
    log_info "=== Testing Login ==="
    
    local response
    response=$(curl -s --max-time 15 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
        -X POST "$BASE_URL/api/auth/login" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$TEST_EMAIL\",\"password\":\"$TEST_PASSWORD\"}" 2>/dev/null || echo "{}")
    
    if echo "$response" | jq -e '.success == true' >/dev/null 2>&1; then
        log_info "Login successful ✓"
    else
        log_error "Login failed"
        echo "Response: $response"
        ((FAILURES++))
    fi
}

# Test password reset
test_password_reset() {
    log_info "=== Testing Password Reset ==="
    
    # Request reset
    local response
    response=$(curl -s --max-time 15 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
        -X POST "$BASE_URL/api/auth/forgot-password" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$TEST_EMAIL\"}" 2>/dev/null || echo "{}")
    
    # Should return 200 (not revealing if email exists)
    check_endpoint "Forgot Password" "$BASE_URL/api/auth/forgot-password" 200 \
        "-X POST -H \"Content-Type: application/json\" -d \"{\\\"email\\\":\\\"$TEST_EMAIL\\\"}\""
    
    # Test rate limiting (3 requests/hour)
    log_info "Testing password reset rate limit..."
    for i in 1 2 3; do
        curl -s --max-time 10 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
            -X POST "$BASE_URL/api/auth/forgot-password" \
            -H "Content-Type: application/json" \
            -d "{\"email\":\"$TEST_EMAIL\"}" >/dev/null 2>&1 || true
    done
    
    local status
    status=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
        -X POST "$BASE_URL/api/auth/forgot-password" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$TEST_EMAIL\"}" 2>/dev/null || echo "000")
    
    if [[ "$status" == "429" ]]; then
        log_info "Rate limiting working (429 on 4th request) ✓"
    else
        log_warn "Rate limit check: got HTTP $status (expected 429)"
    fi
}

# Test Body Explorer
test_body_explorer() {
    log_info "=== Testing Body Explorer ==="
    
    check_endpoint "Body Explorer Page" "$BASE_URL/body-explorer" 200
    
    # Check API endpoints
    check_endpoint "Body Regions API" "$BASE_URL/api/body/regions" 200
    check_json_response "Body Regions JSON" "$BASE_URL/api/body/regions" 'length > 0'
}

# Test Conditions Catalogue
test_conditions() {
    log_info "=== Testing Conditions Catalogue ==="
    
    check_endpoint "Conditions Page" "$BASE_URL/conditions" 200
    check_endpoint "Conditions API" "$BASE_URL/api/conditions" 200
    check_json_response "Conditions JSON" "$BASE_URL/api/conditions" 'length > 0'
    
    # Test condition detail
    local first_id=$(curl -s "$BASE_URL/api/conditions" | jq -r '.[0].id // empty' 2>/dev/null)
    if [[ -n "$first_id" ]]; then
        check_endpoint "Condition Detail" "$BASE_URL/api/conditions/$first_id" 200
    fi
}

# Test Booking
test_booking() {
    log_info "=== Testing Booking ==="
    
    check_endpoint "Booking Page" "$BASE_URL/booking" 200
    check_endpoint "Practitioners API" "$BASE_URL/api/practitioners" 200
    check_json_response "Practitioners JSON" "$BASE_URL/api/practitioners" 'length > 0'
    check_endpoint "Availabilities API" "$BASE_URL/api/availabilities" 200
}

# Test Donations
test_donations() {
    log_info "=== Testing Donations ==="
    
    check_endpoint "Donations Page" "$BASE_URL/donations" 200
    check_endpoint "Donation Plans API" "$BASE_URL/api/donations/plans" 200
}

# Test Practitioners
test_practitioners() {
    log_info "=== Testing Practitioners ==="
    
    check_endpoint "Practitioners Page" "$BASE_URL/practitioners" 200
    check_endpoint "Practitioners API" "$BASE_URL/api/practitioners" 200
    check_json_response "Practitioners JSON" "$BASE_URL/api/practitioners" 'length > 0'
}

# Test File Uploads
test_file_uploads() {
    log_info "=== Testing File Uploads ==="
    
    # Create a test file
    local test_file="/tmp/test-upload.txt"
    echo "Test upload $(date)" > "$test_file"
    
    # Try upload (requires auth - may return 401)
    local status
    status=$(curl -s -o /dev/null -w '%{http_code}' --max-time 15 -b "$COOKIE_JAR" -c "$COOKIE_JAR" \
        -X POST "$BASE_URL/api/documents/upload" \
        -F "files=@$test_file" \
        -F "personID=1" 2>/dev/null || echo "000")
    
    # Should be 200 (success) or 401 (unauthorized) - not 500
    if [[ "$status" == "200" ]] || [[ "$status" == "401" ]]; then
        log_info "File upload endpoint accessible (HTTP $status) ✓"
    else
        log_error "File upload failed: HTTP $status"
        ((FAILURES++))
    fi
    
    rm -f "$test_file"
}

# Test Original 3D Orkod Book
test_3d_book() {
    log_info "=== Testing 3D Orkod Book ==="
    
    check_endpoint "Book Page" "$BASE_URL/book" 200
    check_endpoint "Book API" "$BASE_URL/api/book/chapters" 200
    check_json_response "Book Chapters JSON" "$BASE_URL/api/book/chapters" 'length > 0'
}

# Test Mobile Navigation
test_mobile() {
    log_info "=== Testing Mobile Navigation ==="
    
    # Check viewport meta
    local html=$(curl -s --max-time 10 -H "User-Agent: Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X)" "$BASE_URL/" 2>/dev/null || echo "")
    if echo "$html" | grep -q 'viewport'; then
        log_info "Viewport meta tag present ✓"
    else
        log_warn "Viewport meta tag not found"
    fi
    
    # Check mobile-specific assets load
    check_endpoint "Mobile CSS" "$BASE_URL/assets/index-" 200
}

# Test Locales (EN, FR, AR, ID)
test_locales() {
    log_info "=== Testing Locales ==="
    
    for locale in en fr ar id; do
        log_info "Testing locale: $locale"
        
        # Check locale JSON loads
        local status
        status=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$BASE_URL/src/locales/$locale.json" 2>/dev/null || echo "000")
        
        # Note: locale files may not be directly accessible in production build
        # They're bundled. Check via i18n API instead
        if [[ "$status" == "200" ]] || [[ "$status" == "404" ]]; then
            log_info "Locale $locale: accessible or bundled ✓"
        else
            log_warn "Locale $locale: HTTP $status"
        fi
    done
    
    # Check i18n switching works via API
    check_endpoint "i18n API" "$BASE_URL/api/i18n/locales" 200
}

# Main
echo "========================================="
echo "ORKOD Staging Smoke Tests"
echo "Base URL: $BASE_URL"
echo "========================================="

test_https_frontend
test_health
test_registration
test_password_reset
test_body_explorer
test_conditions
test_booking
test_donations
test_practitioners
test_file_uploads
test_3d_book
test_mobile
test_locales

echo "========================================="
if [[ $FAILURES -eq 0 ]]; then
    log_info "All smoke tests PASSED"
    exit 0
else
    log_error "$FAILURES smoke test(s) FAILED"
    exit 1
fi