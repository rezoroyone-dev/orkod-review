# ORKOD Credential Rotation Plan

## Overview
This document outlines the exact steps to rotate all credentials used in the ORKOD application. Three credential sets need rotation:

1. **PostgreSQL Database Credentials** (POSTGRES_PASSWORD)
2. **ORKO Admin Credentials** (ADMIN_PASSWORD)
3. **ZenAgenda Basic Auth Credentials** (ZENAGENDA_USER, ZENAGENDA_PASSWORD)

---

## 1. PostgreSQL Database Credentials Rotation

### Current State
- Database: PostgreSQL 16
- Port: 5433 (host) → 5432 (container)
- User: `postgres`
- Password: Stored in `POSTGRES_PASSWORD` environment variable
- Connection: ORKO backend (phealing) connects via internal Docker network

### Rotation Steps

#### Step 1: Generate New Password
```bash
# Generate secure password (32 chars, alphanumeric + symbols)
NEW_POSTGRES_PASSWORD=$(openssl rand -base64 48 | tr -d "=+/" | cut -c1-32)
echo "New PostgreSQL password: $NEW_POSTGRES_PASSWORD"
```

#### Step 2: Update PostgreSQL Password
```bash
# Connect to PostgreSQL container
docker exec -it postgres psql -U postgres

# Inside psql:
ALTER USER postgres WITH PASSWORD 'NEW_POSTGRES_PASSWORD';
\q
```

#### Step 3: Update Environment Variables
```bash
# Update .env files (untracked, local only)
# src/phealing/.env
POSTGRES_PASSWORD=NEW_POSTGRES_PASSWORD

# docker-compose.yml / docker-compose.prod.yml
environment:
  - POSTGRES_PASSWORD=NEW_POSTGRES_PASSWORD
```

#### Step 4: Restart Services
```bash
docker compose down
docker compose up -d
```

#### Step 5: Verify Connection
```bash
# Test backend health
curl https://orkodcenter.com/api/public/health
# Should return {"status":"ok"}

# Test database readiness
curl https://orkodcenter.com/api/public/ready
# Should return {"status":"ready"}
```

#### Step 6: Update CI/CD Secrets
- GitHub Actions: Update `POSTGRES_PASSWORD` secret
- GitLab CI: Update `POSTGRES_PASSWORD` variable
- Vercel: Update `POSTGRES_PASSWORD` environment variable (if used)

---

## 2. ORKO Admin Credentials Rotation

### Current State
- Admin user: `admin` (or configured admin email)
- Password: Stored in `ADMIN_PASSWORD` environment variable
- Used for: Initial admin login, JWT token generation
- JWT_SECRET: Separate secret for token signing (also needs rotation)

### Rotation Steps

#### Step 1: Generate New Admin Password
```bash
NEW_ADMIN_PASSWORD=$(openssl rand -base64 48 | tr -d "=+/" | cut -c1-32)
echo "New Admin password: $NEW_ADMIN_PASSWORD"
```

#### Step 2: Generate New JWT Secret
```bash
NEW_JWT_SECRET=$(openssl rand -base64 64 | tr -d "=+/" | cut -c1-64)
echo "New JWT Secret: $NEW_JWT_SECRET"
```

#### Step 3: Update Environment Variables
```bash
# src/phealing/.env
ADMIN_PASSWORD=NEW_ADMIN_PASSWORD
JWT_SECRET=NEW_JWT_SECRET

# .env.example (tracked - use placeholders)
ADMIN_PASSWORD=REPLACE_WITH_SECURE_PASSWORD
JWT_SECRET=REPLACE_WITH_SECURE_JWT_SECRET_64_CHARS_MIN
```

#### Step 4: Update Admin User in Database
```bash
# Option A: Via backend API (if admin endpoint exists)
# Option B: Direct database update
docker exec -it postgres psql -U postgres -d orko -c "
  UPDATE super_users 
  SET password_hash = crypt('NEW_ADMIN_PASSWORD', gen_salt('bf'))
  WHERE username = 'admin';
"
```

#### Step 5: Restart Backend
```bash
docker compose restart app
```

#### Step 6: Verify Login
```bash
# Test admin login
curl -X POST https://orkodcenter.com/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"NEW_ADMIN_PASSWORD"}'
# Should return JWT token
```

#### Step 7: Update CI/CD Secrets
- GitHub Actions: Update `ADMIN_PASSWORD`, `JWT_SECRET`
- GitLab CI: Update `ADMIN_PASSWORD`, `JWT_SECRET`
- Vercel: Update `ADMIN_PASSWORD`, `JWT_SECRET`

---

## 3. ZenAgenda Basic Auth Credentials Rotation

### Current State
- ZenAgenda backend: Separate Go service on port 9091
- Basic Auth credentials: `ZENAGENDA_USER`, `ZENAGENDA_PASSWORD`
- Used by: ORKO backend proxy (`GenerateAgendaProxy` handler)
- Frontend: No longer uses these credentials (uses JWT via ORKO proxy)

### Rotation Steps

#### Step 1: Generate New Credentials
```bash
NEW_ZENAGENDA_USER=$(openssl rand -base64 24 | tr -d "=+/" | cut -c1-24)
NEW_ZENAGENDA_PASSWORD=$(openssl rand -base64 48 | tr -d "=+/" | cut -c1-32)
echo "New ZenAgenda User: $NEW_ZENAGENDA_USER"
echo "New ZenAgenda Password: $NEW_ZENAGENDA_PASSWORD"
```

#### Step 2: Update ZenAgenda Backend Configuration
```bash
# ZenAgenda backend config (if file-based)
# src/zenAgenda/config.json or environment
ZENAGENDA_USER=NEW_ZENAGENDA_USER
ZENAGENDA_PASSWORD=NEW_ZENAGENDA_PASSWORD
```

#### Step 3: Update ORKO Backend Environment
```bash
# src/phealing/.env
ZENAGENDA_USER=NEW_ZENAGENDA_USER
ZENAGENDA_PASSWORD=NEW_ZENAGENDA_PASSWORD
ZENAGENDA_URL=http://zenAgenda:9091

# .env.example (tracked - use placeholders)
ZENAGENDA_USER=REPLACE_WITH_ZENAGENDA_USER
ZENAGENDA_PASSWORD=REPLACE_WITH_SECURE_PASSWORD
ZENAGENDA_URL=http://zenAgenda:9091
```

#### Step 4: Restart Both Services
```bash
docker compose restart app zenAgenda
```

#### Step 5: Verify Proxy Works
```bash
# Test via ORKO backend proxy (requires valid JWT)
# First login to get token
TOKEN=$(curl -s -X POST https://orkodcenter.com/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"NEW_ADMIN_PASSWORD"}' | jq -r .token)

# Test agenda generation
curl -X POST https://orkodcenter.com/api/zenAgenda/generateAgenda \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"birthDate":"01-01-1990","year":2024,"language":"en"}' \
  --output test_agenda.pdf

# Verify PDF generated
file test_agenda.pdf
# Should output: PDF document
```

#### Step 6: Verify Direct ZenAgenda Access Blocked
```bash
# This should FAIL (401 or 404) - direct access blocked by Caddy
curl -X POST https://orkodcenter.com/ZenAgenda/api/generateAgenda \
  -H "Content-Type: application/json" \
  -d '{"birthDate":"01-01-1990","year":2024,"language":"en"}'
# Should NOT return PDF - route removed from Caddyfile
```

#### Step 7: Update CI/CD Secrets
- GitHub Actions: Update `ZENAGENDA_USER`, `ZENAGENDA_PASSWORD`
- GitLab CI: Update `ZENAGENDA_USER`, `ZENAGENDA_PASSWORD`
- Vercel: Update `ZENAGENDA_USER`, `ZENAGENDA_PASSWORD`

---

## Rotation Checklist

### Pre-Rotation
- [ ] Schedule maintenance window
- [ ] Notify stakeholders
- [ ] Backup current credentials (password manager)
- [ ] Generate all new credentials

### During Rotation
- [ ] Rotate PostgreSQL password
- [ ] Rotate Admin password + JWT_SECRET
- [ ] Rotate ZenAgenda Basic Auth credentials
- [ ] Update all .env files
- [ ] Update all CI/CD secrets
- [ ] Restart services in order: postgres → app → zenAgenda
- [ ] Verify all health endpoints
- [ ] Verify ZenAgenda proxy integration
- [ ] Verify direct ZenAgenda API is blocked

### Post-Rotation
- [ ] Test all critical user flows
- [ ] Update password manager
- [ ] Document rotation in changelog
- [ ] Schedule next rotation (90 days recommended)

---

## Emergency Rollback

If any rotation causes issues:

1. **PostgreSQL**: Restore previous password in both PostgreSQL and .env, restart app
2. **Admin/JWT**: Restore previous ADMIN_PASSWORD and JWT_SECRET, restart app
3. **ZenAgenda**: Restore previous ZENAGENDA_USER/PASSWORD in both zenAgenda and ORKO backend, restart both

All rollback steps are reversible within 5 minutes.

---

## Security Notes

- **Never commit real credentials** to any git repository
- **Use `.env.example` with placeholders** for tracked files
- **Local `.env` files are gitignored** and never committed
- **CI/CD secrets** should be stored in platform secret stores (GitHub Actions secrets, GitLab CI variables, Vercel environment variables)
- **Rotate every 90 days** or after any security incident
- **Use unique passwords** for each service - never reuse