#!/bin/bash
# Staging Restore Test for ORKOD
# Restores backup to isolated test database and verifies
# Usage: ./test-restore.sh [backup_file] [target_db]

set -euo pipefail

BACKUP_FILE="${1:-}"
TARGET_DB="${2:-phealing_staging_test}"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

# Find latest backup if not specified
if [[ -z "$BACKUP_FILE" ]]; then
    BACKUP_FILE=$(ls -t ./volumes/backups_staging/phealing_*.sql.gz 2>/dev/null | head -1)
    if [[ -z "$BACKUP_FILE" ]]; then
        log_error "No backup files found in ./volumes/backups_staging/"
        exit 1
    fi
    log_info "Using latest backup: $(basename "$BACKUP_FILE")"
fi

# Verify backup exists
if [[ ! -f "$BACKUP_FILE" ]]; then
    log_error "Backup file not found: $BACKUP_FILE"
    exit 1
fi

# Verify checksum
CHECKSUM_FILE="${BACKUP_FILE}.sha256"
if [[ -f "$CHECKSUM_FILE" ]]; then
    log_info "Verifying checksum..."
    if ! (cd "$(dirname "$BACKUP_FILE")" && sha256sum -c "$(basename "$CHECKSUM_FILE")" >/dev/null 2>&1); then
        log_error "Checksum verification failed!"
        exit 1
    fi
    log_info "Checksum verified ✓"
else
    log_warn "No checksum file found, skipping verification"
fi

# Load environment
if [[ -f ".env.staging" ]]; then
    set -a
    source .env.staging
    set +a
fi

DB_HOST="${DB_HOST:-db}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-phealing_staging_user}"
DB_PASSWORD="${DB_PASSWORD:-}"

export PGPASSWORD="$DB_PASSWORD"

log_info "Restoring $BACKUP_FILE to $TARGET_DB..."

# Drop and create target database
log_info "Dropping existing $TARGET_DB if exists..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "DROP DATABASE IF EXISTS $TARGET_DB;" >/dev/null 2>&1 || true

log_info "Creating $TARGET_DB..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "CREATE DATABASE $TARGET_DB;" >/dev/null

# Restore
log_info "Restoring backup (this may take a moment)..."
if gunzip -c "$BACKUP_FILE" | pg_restore -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$TARGET_DB" --no-owner --no-privileges -j 2; then
    log_info "Restore completed successfully"
else
    log_error "pg_restore failed"
    exit 1
fi

# Verify
log_info "Verifying restore..."

# Table count
TABLE_COUNT=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$TARGET_DB" -t -c "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public';" | xargs)
log_info "Tables restored: $TABLE_COUNT"

# Key table counts
log_info "Key table row counts:"
for table in persons patients treatments healers doctors schedules documents; do
    COUNT=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$TARGET_DB" -t -c "SELECT count(*) FROM $table;" 2>/dev/null | xargs || echo "N/A")
    log_info "  $table: $COUNT"
done

# Test query
log_info "Testing sample query..."
psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$TARGET_DB" -c "
    SELECT 
        (SELECT count(*) FROM persons) as persons,
        (SELECT count(*) FROM patients) as patients,
        (SELECT count(*) FROM treatments) as treatments,
        (SELECT count(*) FROM healers) as healers,
        (SELECT count(*) FROM doctors) as doctors;
"

log_info "Restore test PASSED for $TARGET_DB"