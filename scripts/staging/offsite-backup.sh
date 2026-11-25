#!/bin/bash
# Off-Site Encrypted Backup Upload for ORKOD
# Uploads backups to S3-compatible storage with encryption
# Usage: ./offsite-backup.sh [--dry-run]
#
# Requires:
# - rclone configured with remote named 'offsite-backup'
# - Encryption password in RCLONE_CRYPT_PASSWORD env var
# - Authorized storage credentials

set -euo pipefail

DRY_RUN=false
if [[ "${1:-}" == "--dry-run" ]]; then
    DRY_RUN=true
fi

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./volumes/backups_staging}"
RCLONE_REMOTE="${RCLONE_REMOTE:-offsite-backup}"
RCLONE_PATH="${RCLONE_PATH:-orkod/staging/backups}"
RETENTION_DAYS="${RETENTION_DAYS:-90}"

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    if ! command -v rclone &> /dev/null; then
        log_error "rclone not installed"
        return 1
    fi
    
    if ! rclone listremotes | grep -q "^${RCLONE_REMOTE}:$"; then
        log_error "rclone remote '$RCLONE_REMOTE' not configured"
        log_info "Run: rclone config (create encrypted remote with name '$RCLONE_REMOTE')"
        return 1
    fi
    
    if [[ -z "${RCLONE_CRYPT_PASSWORD:-}" ]]; then
        log_error "RCLONE_CRYPT_PASSWORD not set"
        log_info "Set encryption password: export RCLONE_CRYPT_PASSWORD='your-strong-password'"
        return 1
    fi
    
    log_info "Prerequisites OK"
    return 0
}

upload_backups() {
    log_info "Uploading backups to $RCLONE_REMOTE:$RCLONE_PATH..."
    
    local backups=($(ls -t "$BACKUP_DIR"/phealing_*.sql.gz 2>/dev/null))
    if [[ ${#backups[@]} -eq 0 ]]; then
        log_warn "No backup files to upload"
        return 0
    fi
    
    local uploaded=0
    for backup in "${backups[@]}"; do
        local basename=$(basename "$backup")
        local checksum="${backup}.sha256"
        
        # Check if already uploaded (by checking remote)
        if rclone lsf "$RCLONE_REMOTE:$RCLONE_PATH/" 2>/dev/null | grep -q "^${basename}$"; then
            log_info "Already uploaded: $basename"
            continue
        fi
        
        log_info "Uploading: $basename"
        if [[ "$DRY_RUN" == "true" ]]; then
            log_info "[DRY-RUN] Would upload: $backup"
            log_info "[DRY-RUN] Would upload: $checksum"
        else
            rclone copy "$backup" "$RCLONE_REMOTE:$RCLONE_PATH/" --progress
            rclone copy "$checksum" "$RCLONE_REMOTE:$RCLONE_PATH/" --progress
            log_info "Uploaded: $basename"
        fi
        ((uploaded++))
    done
    
    log_info "Uploaded $uploaded new backup(s)"
}

cleanup_remote() {
    log_info "Cleaning up remote backups older than $RETENTION_DAYS days..."
    
    if [[ "$DRY_RUN" == "true" ]]; then
        log_info "[DRY-RUN] Would run: rclone delete --min-age ${RETENTION_DAYS}d $RCLONE_REMOTE:$RCLONE_PATH/"
    else
        rclone delete --min-age "${RETENTION_DAYS}d" "$RCLONE_REMOTE:$RCLONE_PATH/" --progress
    fi
}

verify_upload() {
    log_info "Verifying uploaded backups..."
    
    local remote_files=$(rclone lsf "$RCLONE_REMOTE:$RCLONE_PATH/" 2>/dev/null | grep '\.sql\.gz$' | wc -l)
    local local_files=$(ls "$BACKUP_DIR"/phealing_*.sql.gz 2>/dev/null | wc -l)
    
    log_info "Remote backups: $remote_files"
    log_info "Local backups: $local_files"
    
    if [[ $remote_files -ge $local_files ]]; then
        log_info "All local backups present on remote"
    else
        log_warn "Some backups may be missing on remote"
    fi
}

# Main
echo "========================================="
echo "ORKOD Off-Site Backup Upload"
echo "========================================="

if ! check_prerequisites; then
    exit 1
fi

upload_backups
cleanup_remote
verify_upload

log_info "Off-site backup complete"