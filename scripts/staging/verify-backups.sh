#!/bin/bash
# Staging Backup Verification for ORKOD
# Verifies backup system is working correctly
# Usage: ./verify-backups.sh

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

FAILURES=0

check_backup_container() {
    log_info "Checking backup container..."
    if docker ps --format '{{.Names}}' | grep -q 'phealing_backup_staging'; then
        log_info "Backup container running"
    else
        log_error "Backup container not running"
        ((FAILURES++))
        return
    fi
    
    # Check cron is running
    if docker exec phealing_backup_staging pgrep crond >/dev/null 2>&1; then
        log_info "Cron daemon running"
    else
        log_error "Cron daemon not running"
        ((FAILURES++))
    fi
    
    # Check crontab
    local crontab=$(docker exec phealing_backup_staging crontab -l 2>/dev/null || echo "")
    if echo "$crontab" | grep -q "0 3 \* \* \*"; then
        log_info "Daily backup scheduled (03:00 UTC)"
    else
        log_error "Daily backup not scheduled correctly"
        ((FAILURES++))
    fi
}

check_backup_files() {
    log_info "Checking backup files..."
    local backup_dir="./volumes/backups_staging"
    
    if [[ ! -d "$backup_dir" ]]; then
        log_error "Backup directory not found: $backup_dir"
        ((FAILURES++))
        return
    fi
    
    local backups=($(ls -t "$backup_dir"/phealing_*.sql.gz 2>/dev/null | head -5))
    if [[ ${#backups[@]} -eq 0 ]]; then
        log_warn "No backup files found yet (first backup may be in progress)"
        return
    fi
    
    log_info "Found ${#backups[@]} backup(s)"
    
    for backup in "${backups[@]}"; do
        local basename=$(basename "$backup")
        local checksum_file="${backup}.sha256"
        
        # Check checksum file exists
        if [[ -f "$checksum_file" ]]; then
            log_info "Checksum file exists: $basename.sha256"
            
            # Verify checksum
            if (cd "$backup_dir" && sha256sum -c "$basename.sha256" >/dev/null 2>&1); then
                log_info "Checksum VERIFIED: $basename"
            else
                log_error "Checksum FAILED: $basename"
                ((FAILURES++))
            fi
        else
            log_warn "No checksum file for: $basename"
        fi
        
        # Check file permissions (should be 600)
        local perms=$(stat -c "%a" "$backup" 2>/dev/null || stat -f "%A" "$backup" 2>/dev/null)
        if [[ "$perms" == "600" ]]; then
            log_info "Permissions correct (600): $basename"
        else
            log_warn "Permissions not 600: $basename ($perms)"
        fi
        
        # Show backup size
        local size=$(du -h "$backup" | cut -f1)
        log_info "Backup size: $basename ($size)"
    done
    
    # Check latest symlink
    if [[ -L "$backup_dir/phealing_latest.sql.gz" ]]; then
        local target=$(readlink "$backup_dir/phealing_latest.sql.gz")
        log_info "Latest symlink points to: $target"
    else
        log_warn "Latest symlink not found"
    fi
}

check_restore_capability() {
    log_info "Checking restore capability (dry-run)..."
    
    # Find latest backup
    local latest=$(ls -t ./volumes/backups_staging/phealing_*.sql.gz 2>/dev/null | head -1)
    if [[ -z "$latest" ]]; then
        log_warn "No backup available for restore test"
        return
    fi
    
    log_info "Latest backup: $(basename "$latest")"
    log_info "Restore test would use: ./scripts/staging/test-restore.sh"
}

check_offsite_config() {
    log_info "Checking off-site backup configuration..."
    
    if [[ -f "./scripts/staging/offsite-backup.sh" ]]; then
        log_info "Off-site backup script exists"
    else
        log_warn "Off-site backup script not found (will be created separately)"
    fi
    
    # Check for rclone config
    if [[ -n "${RCLONE_CONFIG:-}" ]] || [[ -f "/root/.config/rclone/rclone.conf" ]]; then
        log_info "rclone configuration detected"
    else
        log_warn "rclone not configured (required for off-site backup)"
    fi
}

# Main
echo "========================================="
echo "ORKOD Staging Backup Verification"
echo "========================================="

check_backup_container
check_backup_files
check_restore_capability
check_offsite_config

echo "========================================="
if [[ $FAILURES -eq 0 ]]; then
    log_info "All backup checks PASSED"
    exit 0
else
    log_error "$FAILURES backup check(s) FAILED"
    exit 1
fi