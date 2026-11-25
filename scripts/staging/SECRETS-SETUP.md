# ORKOD Staging — Secrets Setup Procedure

## Required Backend Secrets (Variable Names Only)

| Variable | Description | Generation Method | Min Length |
|----------|-------------|-------------------|------------|
| `JWT_SECRET` | JWT signing key (HS256) | `openssl rand -base64 32` | 32 chars (256-bit) |
| `DB_PASSWORD` | PostgreSQL password | `openssl rand -base64 24` | 16+ chars |
| `ADMIN_PASSWORD` | Admin user password | `openssl rand -base64 24` | 16+ chars |
| `METRICS_API_KEY` | Internal metrics access | `openssl rand -base64 32` | 32 chars |
| `DB_USER` | PostgreSQL username | Fixed: `phealing_staging_user` | — |
| `DB_NAME` | Database name | Fixed: `phealing_staging` | — |
| `DB_HOST` | Database host | Fixed: `db` (internal DNS) | — |
| `DB_PORT` | Database port | Fixed: `5432` | — |

## Frontend Public Variables (No Secrets)

| Variable | Value | Purpose |
|----------|-------|---------|
| `VITE_API_BASE_URL` | `https://staging.orkodcenter.com` | API endpoint for frontend |
| `VITE_I18N_LOCALE` | `fr` | Default locale |
| `VITE_I18N_FALLBACK_LOCALE` | `en` | Fallback locale |
| `VITE_APP_ENV` | `staging` | Environment identifier |
| `VITE_PWA_ENABLED` | `true` | Enable PWA features |

**Never put secrets in `VITE_*` variables** — they are embedded in the frontend bundle.

## Secure Server-Side Environment Injection

### Method 1: `.env.staging` File (Recommended for Staging)

1. **On the staging server**, create the file:
```bash
cd /path/to/pranichealing
cp .env.staging.example .env.staging
```

2. **Edit with real values** (use `vim`/`nano`, never echo secrets):
```bash
vim .env.staging
```

3. **Set secure permissions**:
```bash
chmod 600 .env.staging
chown $USER:$USER .env.staging
```

4. **Frontend env**:
```bash
cp frontend/.env.staging.example frontend/.env.staging
# Edit if needed (usually no changes required)
chmod 644 frontend/.env.staging
```

### Method 2: Docker Secrets (More Secure)

```bash
# Create secrets
echo "your-jwt-secret" | docker secret create jwt_secret -
echo "your-db-password" | docker secret create db_password -
echo "your-admin-password" | docker secret create admin_password -
echo "your-metrics-key" | docker secret create metrics_api_key -

# Reference in docker-compose.yml:
# secrets:
#   jwt_secret:
#     external: true
# environment:
#   - JWT_SECRET_FILE=/run/secrets/jwt_secret
```

### Method 3: Environment Variables at Deploy Time

```bash
# Export before deploy (not persisted to disk)
export JWT_SECRET="$(openssl rand -base64 32)"
export DB_PASSWORD="$(openssl rand -base64 24)"
export ADMIN_PASSWORD="$(openssl rand -base64 24)"
export METRICS_API_KEY="$(openssl rand -base64 32)"

./scripts/staging/deploy-staging.sh
```

**Docker Compose will pick up exported variables** and substitute in `.env.staging` placeholders.

## Secret Validation (Automated)

The `preflight-checks.sh` script validates:
- No placeholder values remain (`REPLACE_WITH_*`)
- `JWT_SECRET` ≥ 32 characters
- All required variables set
- Frontend `.env.staging` has `VITE_API_BASE_URL`

```bash
./scripts/staging/preflight-checks.sh
# Fails if any placeholder detected
```

## Generation Commands Reference

```bash
# JWT_SECRET (256-bit for HS256)
openssl rand -base64 32

# Database password (strong, URL-safe)
openssl rand -base64 24 | tr -d '=+/' | cut -c1-32

# Admin password (memorable but strong)
openssl rand -base64 24 | tr -d '=+/' | cut -c1-24

# Metrics API key
openssl rand -base64 32

# All at once (for copy-paste to .env.staging)
cat <<'EOF'
JWT_SECRET=$(openssl rand -base64 32)
DB_PASSWORD=$(openssl rand -base64 24 | tr -d '=+/' | cut -c1-32)
ADMIN_PASSWORD=$(openssl rand -base64 24 | tr -d '=+/' | cut -c1-24)
METRICS_API_KEY=$(openssl rand -base64 32)
EOF
```

## Security Rules

| Rule | Enforcement |
|------|-------------|
| No secrets in Git | `.gitignore` excludes `.env.staging`, `frontend/.env.staging` |
| No secrets in frontend bundle | `VITE_*` only public config; verified by `grep` in build |
| No secrets in Docker images | Build args not used for secrets; runtime env only |
| No secrets in logs | Application code redacts sensitive fields |
| Minimum key lengths | Enforced by `preflight-checks.sh` |
| Unique per environment | Separate `.env.staging` vs `.env.production` |

## Rotation Procedure

```bash
# 1. Generate new secrets
NEW_JWT=$(openssl rand -base64 32)
NEW_METRICS=$(openssl rand -base64 32)

# 2. Update .env.staging
sed -i "s/^JWT_SECRET=.*/JWT_SECRET=$NEW_JWT/" .env.staging
sed -i "s/^METRICS_API_KEY=.*/METRICS_API_KEY=$NEW_METRICS/" .env.staging

# 3. Restart affected services
docker compose -f docker-compose.yml -f docker-compose.staging.yml up -d --force-recreate app caddy

# 4. Verify
./scripts/staging/verify-health.sh
```

## Emergency: Compromised Secret

1. **Immediately rotate** the compromised secret
2. **Invalidate all sessions** (change `JWT_SECRET` logs out all users)
3. **Check access logs** for suspicious activity
4. **Rotate database password** if `DB_PASSWORD` compromised:
   ```bash
   # In PostgreSQL
   ALTER USER phealing_staging_user WITH PASSWORD 'new-password';
   # Update .env.staging and restart app + backup
   ```