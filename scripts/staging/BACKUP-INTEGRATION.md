# ORKOD Staging — Encrypted Off-Site Backup Integration

## Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────────┐
│  PostgreSQL     │────▶│  Local Backup    │────▶│  Off-Site Storage   │
│  (staging)      │     │  (cron, 03:00)   │     │  (S3-compatible)    │
└─────────────────┘     └──────────────────┘     └─────────────────────┘
                              │                          │
                              ▼                          ▼
                        ┌──────────────┐           ┌──────────────┐
                        │  SHA256      │           │  Encrypted   │
                        │  Checksums   │           │  (AES-256)   │
                        │  14-day      │           │  90-day      │
                        │  Retention   │           │  Retention   │
                        └──────────────┘           └──────────────┘
```

## Local Backup (Already Implemented)

| Component | Configuration |
|-----------|---------------|
| **Schedule** | Daily 03:00 UTC (cron) |
| **Format** | `pg_dump -Fc` (custom) + `gzip` |
| **Location** | `./volumes/backups_staging/` |
| **Naming** | `phealing_YYYYMMDD_HHMMSS.sql.gz` |
| **Checksums** | SHA256 (`.sha256` files) |
| **Permissions** | Dir 700, Files 600 |
| **Retention** | 14 days (staging) |
| **Latest Symlink** | `phealing_latest.sql.gz` → latest backup |
| **Verification** | `restore_latest.sh` tested |

## Off-Site Backup Requirements

### Storage Backend (S3-Compatible)

| Provider | Example Endpoint | Notes |
|----------|------------------|-------|
| AWS S3 | `s3.amazonaws.com` | Native |
| MinIO | `https://minio.example.com` | Self-hosted |
| DigitalOcean Spaces | `https://nyc3.digitaloceanspaces.com` | S3-compatible |
| Backblaze B2 | `https://s3.us-west-000.backblazeb2.com` | S3-compatible |
| Wasabi | `https://s3.wasabisys.com` | S3-compatible |
| Google Cloud Storage | `https://storage.googleapis.com` | S3-compatible (HMAC) |

### Encryption

| Layer | Algorithm | Key Management |
|-------|-----------|----------------|
| **Transport** | TLS 1.2+ | HTTPS endpoint |
| **At Rest (rclone crypt)** | AES-256 (XChaCha20-Poly1305) | `RCLONE_CRYPT_PASSWORD` env var |
| **File Names** | Encrypted | Obfuscated in remote |

### rclone Configuration

```bash
# On staging server
rclone config
# 1. New remote → name: offsite-backup
# 2. Type: s3 (or provider-specific)
# 3. Enter credentials (access_key_id, secret_access_key)
# 4. Region, endpoint as needed
# 5. **Advanced config → crypt**
#    - Remote: offsite-backup:orkod/staging/backups
#    - Password: generate strong (RCLONE_CRYPT_PASSWORD)
#    - Password2: (optional, for file names)
# 6. Name crypt remote: offsite-backup-crypt
```

**Result**: Use `offsite-backup-crypt:` as the encrypted remote.

## Off-Site Backup Script

Created: `scripts/staging/offsite-backup.sh`

### Prerequisites

```bash
# Install rclone
curl https://rclone.org/install.sh | sudo bash

# Configure (one-time)
rclone config
# Creates ~/.config/rclone/rclone.conf

# Set encryption password (persist in /etc/environment or systemd)
echo 'RCLONE_CRYPT_PASSWORD="your-strong-encryption-password"' | sudo tee -a /etc/environment
source /etc/environment
```

### Usage

```bash
# Dry run (safe)
./scripts/staging/offsite-backup.sh --dry-run

# Actual upload
./scripts/staging/offsite-backup.sh

# Schedule via cron (daily after local backup)
# 0 4 * * * /path/to/pranichealing/scripts/staging/offsite-backup.sh >> /var/log/offsite-backup.log 2>&1
```

### Script Behavior

1. **Lists local backups** (`phealing_*.sql.gz`)
2. **Checks remote** for existing files (avoids re-upload)
3. **Uploads new backups** + checksums to encrypted remote
4. **Cleans remote** files older than `RETENTION_DAYS` (default 90)
5. **Verifies** remote count ≥ local count

## Monitoring & Alerts

### Success Metrics

| Metric | Check |
|--------|-------|
| Last upload timestamp | `backup_last_success_timestamp` (Prometheus) |
| Remote file count | `rclone lsf offsite-backup-crypt:orkod/staging/backups/ \| wc -l` |
| Checksum verification | `sha256sum -c` on download |

### Failure Alerts (Alertmanager)

```yaml
# alerts.yml
- alert: BackupOffsiteFailed
  expr: time() - backup_offsite_last_success_timestamp > 86400
  for: 1h
  labels:
    severity: critical
  annotations:
    summary: "Off-site backup failed for 24h"
```

### Manual Verification

```bash
# List remote backups
rclone lsf offsite-backup-crypt:orkod/staging/backups/

# Download and verify one
rclone copy offsite-backup-crypt:orkod/staging/backups/phealing_20261116_030000.sql.gz /tmp/
rclone copy offsite-backup-crypt:orkod/staging/backups/phealing_20261116_030000.sql.gz.sha256 /tmp/
cd /tmp && sha256sum -c phealing_20261116_030000.sql.gz.sha256
```

## Restoration from Off-Site

```bash
# 1. Download latest backup
rclone copy offsite-backup-crypt:orkod/staging/backups/ ./volumes/backups_restore/ --include "phealing_*.sql.gz" --include "*.sha256" --max-age 1d

# 2. Verify checksums
cd ./volumes/backups_restore && sha256sum -c *.sha256

# 3. Restore to isolated DB
./scripts/staging/test-restore.sh ./volumes/backups_restore/phealing_latest.sql.gz phealing_restore_test

# 4. Verify
./scripts/staging/verify-restore.sh phealing_restore_test
```

## Cost Estimation (Monthly)

| Storage Class | 10 GB | 50 GB | 100 GB |
|---------------|-------|-------|--------|
| **AWS S3 Standard** | $0.23 | $1.15 | $2.30 |
| **AWS S3 Glacier IR** | $0.10 | $0.50 | $1.00 |
| **Backblaze B2** | $0.50 | $2.50 | $5.00 |
| **Wasabi** | $0.69 (min 1TB) | — | — |
| **MinIO (self-hosted)** | Hardware only | Hardware only | Hardware only |

**Staging estimate**: ~2-5 GB/month → **<$1/month** on most providers.

## Security Checklist

- [ ] rclone config uses **crypt** remote (encryption at rest)
- [ ] `RCLONE_CRYPT_PASSWORD` is **strong** (32+ chars, not in repo)
- [ ] Storage credentials have **minimal permissions** (write-only to backup prefix)
- [ ] TLS enforced on storage endpoint
- [ ] Backup files **verified** after upload (checksums)
- [ ] **Retention policy** enforced on remote
- [ ] **Restoration tested** quarterly
- [ ] Access to backup storage **logged and monitored**

## Do Not

- ❌ Upload without authorized credentials
- ❌ Store encryption password in repository
- ❌ Use unencrypted remote for production data
- ❌ Skip checksum verification
- ❌ Set retention < 30 days for staging