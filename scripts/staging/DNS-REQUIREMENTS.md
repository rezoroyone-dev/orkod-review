# ORKOD Staging — DNS and HTTPS Requirements

## Required DNS Records

### Mandatory: A Record
| Type | Name | Value | TTL | Purpose |
|------|------|-------|-----|---------|
| A | staging.orkodcenter.com | `<SERVER_PUBLIC_IPv4>` | 300 (5 min) | IPv4 resolution for staging |

### Optional: AAAA Record
| Type | Name | Value | TTL | Purpose |
|------|------|-------|-----|---------|
| AAAA | staging.orkodcenter.com | `<SERVER_PUBLIC_IPv6>` | 300 (5 min) | IPv6 resolution (if server has IPv6) |

### Optional: CAA Record (recommended)
| Type | Name | Value | Purpose |
|------|------|-------|---------|
| CAA | staging.orkodcenter.com | 0 issue "letsencrypt.org" | Restrict certificate issuance to Let's Encrypt |

## DNS Propagation Verification

```bash
# Check A record
dig +short staging.orkodcenter.com A

# Check from multiple locations
dig @8.8.8.8 +short staging.orkodcenter.com A
dig @1.1.1.1 +short staging.orkodcenter.com A

# Verify global propagation
# Use: https://dnschecker.org/#A/staging.orkodcenter.com
```

**Wait for propagation** before deploying (typically 5-30 minutes with 300s TTL).

## Firewall Ports Required

| Port | Protocol | Direction | Purpose |
|------|----------|-----------|---------|
| 80 | TCP | Inbound | HTTP challenge (Let's Encrypt), redirect to HTTPS |
| 443 | TCP | Inbound | HTTPS (Caddy), TLS-ALPN challenge |
| 22 | TCP | Inbound | SSH (admin only, restrict by IP) |

**No other ports** should be open to the internet.

## Caddy Let's Encrypt Configuration

The `Caddyfile.staging` uses Let's Encrypt **staging** CA:

```caddyfile
staging.orkodcenter.com:443 {
    import siteConfig
    tls {
        ca https://acme-staging-v02.api.letsencrypt.org/directory
    }
}
```

### Staging vs Production CA

| Environment | CA URL | Certificate Trust | Rate Limits |
|-------------|--------|-------------------|-------------|
| **Staging** | `acme-staging-v02.api.letsencrypt.org/directory` | ❌ Not trusted by browsers (self-signed chain) | Very high (no practical limits) |
| **Production** | `acme-v02.api.letsencrypt.org/directory` (default) | ✅ Trusted by all browsers | 50 certs/week per domain |

### For Production Deployment

Change `Caddyfile` (not staging) to use production CA (default, no `tls.ca` needed):

```caddyfile
orkodcenter.com:443, www.orkodcenter.com:443 {
    import siteConfig
    # No tls.ca directive = production Let's Encrypt
}
```

## HTTPS Verification Steps

### 1. After DNS Propagation
```bash
# Test HTTP → HTTPS redirect
curl -I http://staging.orkodcenter.com
# Should return 301/308 to https://staging.orkodcenter.com/

# Test HTTPS (staging cert - browser will warn)
curl -I https://staging.orkodcenter.com
```

### 2. Certificate Details
```bash
# View certificate
echo | openssl s_client -connect staging.orkodcenter.com:443 -servername staging.orkodcenter.com 2>/dev/null | openssl x509 -noout -subject -issuer -dates -fingerprint

# Expected (staging):
# Issuer: CN = (STAGING) Artificial Apricot R3
# Subject: CN = staging.orkodcenter.com
```

### 3. Security Headers Verification
```bash
curl -I https://staging.orkodcenter.com/
# Should include:
# Strict-Transport-Security: max-age=31536000; includeSubDomains; preload
# X-Content-Type-Options: nosniff
# X-Frame-Options: DENY
# Content-Security-Policy: ...
# Referrer-Policy: strict-origin-when-cross-origin
# Permissions-Policy: ...
```

### 4. Health Endpoints
```bash
curl https://staging.orkodcenter.com/api/public/health
# {"status":"ok","timestamp":"..."}

curl https://staging.orkodcenter.com/api/public/ready
# {"status":"ready","database":"connected","timestamp":"..."}

curl -H "X-Metrics-Key: $METRICS_API_KEY" https://staging.orkodcenter.com/api/internal/metrics
# Prometheus-format metrics
```

## Production DNS (Reference - Do Not Modify)

| Type | Name | Value | Status |
|------|------|-------|--------|
| A | orkodcenter.com | 185.250.37.113 | ✅ Exists |
| A | www.orkodcenter.com | 185.250.37.113 | ✅ Exists |

**Do not modify production DNS records.**

## Let's Encrypt Rate Limits (Production)

| Limit | Value |
|-------|-------|
| Certificates per registered domain | 50/week |
| Duplicate certificates | 5/week |
| Failed validations | 5/hour |
| Accounts per IP | 10/3 hours |
| Pending authorizations | 300/account |

Staging CA has no practical limits.

## Troubleshooting

| Issue | Cause | Solution |
|-------|-------|----------|
| `SERVFAIL` / `NXDOMAIN` | DNS not propagated | Wait, check TTL, verify zone |
| `Connection refused` port 80/443 | Firewall blocking | Open ports in UFW/security groups |
| `TLS handshake error` | Caddy not running / wrong config | Check `docker logs caddy_staging` |
| Certificate not trusted (browser) | Using staging CA | Expected for staging; use production CA for prod |
| Rate limited | Too many cert requests | Wait, use staging CA for testing |

## Deployment Order

1. ✅ Provision server
2. ✅ Configure DNS A record → server IP
3. ✅ Wait for DNS propagation (verify with `dig`)
4. ✅ Deploy staging stack (`./scripts/staging/deploy-staging.sh`)
5. ✅ Verify HTTPS and health endpoints
6. ✅ Run smoke tests (`./scripts/staging/smoke-tests.sh`)
7. ✅ Run load tests (`./scripts/staging/load-test.sh --quick`)