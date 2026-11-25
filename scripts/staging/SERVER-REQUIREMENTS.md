# ORKOD Staging Deployment — Server Requirements

## Minimum Practical Staging Server

| Resource | Specification | Rationale |
|----------|---------------|-----------|
| **CPU** | 2 vCPU (minimum) | Runs: PostgreSQL, Go app, Caddy, Frontend, Backup, Monitoring |
| **RAM** | 4 GB (minimum) | PostgreSQL (1 GB) + App (1 GB) + Caddy (512 MB) + Frontend (512 MB) + Backup (512 MB) + OS overhead |
| **Storage** | 50 GB SSD (minimum) | See storage breakdown below |
| **OS** | Ubuntu 22.04 LTS or 24.04 LTS | Docker support, security updates |
| **Docker** | Docker Engine 24+ + Docker Compose v2 | Required for staging stack |
| **Network** | Public IPv4, optional IPv6 | For Let's Encrypt TLS and public access |
| **SSH** | Key-based access only | Security |
| **Firewall** | UFW or iptables | Ports 80, 443, 22 only |

## Storage Requirements Breakdown

| Component | Estimated Size | Notes |
|-----------|----------------|-------|
| **Docker Images** | ~3 GB | postgres:15-alpine (~200 MB), caddy:2-alpine (~50 MB), phealing-server:1.25 (~500 MB), frontend (~200 MB), monitoring stack (~2 GB) |
| **PostgreSQL Data** | 2-10 GB | Staging data + indexes + WAL |
| **Database Backups** | 1-5 GB | 14-day retention, ~136 MB/backup compressed |
| **Uploaded Documents** | 1-5 GB | User uploads, 50 MB/file limit |
| **Caddy Certificates/Logs** | 100-500 MB | TLS certs, access logs |
| **Application Logs** | 500 MB - 2 GB | JSON logs, rotation recommended |
| **Monitoring (Prometheus)** | 2-5 GB | 30-day retention default |
| **Grafana/Alertmanager** | 100-500 MB | Dashboards, alert state |
| **OS & Docker Overhead** | 5-10 GB | Container layers, package cache |
| **Total (with monitoring)** | **~15-30 GB** | 50 GB provides comfortable headroom |

## Recommended Production-Sizing (for reference)

| Resource | Staging | Production |
|----------|---------|------------|
| CPU | 2 vCPU | 4-8 vCPU |
| RAM | 4 GB | 16-32 GB |
| Storage | 50 GB SSD | 200 GB+ NVMe |
| Backups | Local + Off-site | Cross-region replication |

## Network & Firewall

| Port | Protocol | Purpose | Source |
|------|----------|---------|--------|
| 22 | TCP | SSH | Admin IPs only |
| 80 | TCP | HTTP → HTTPS redirect | Internet |
| 443 | TCP | HTTPS (Caddy) | Internet |
| 5432 | TCP | PostgreSQL | Internal (shared_network) only |
| 9091 | TCP | Go App | Internal (shared_network) only |
| 9090 | TCP | Prometheus | Admin IPs only (or VPN) |
| 9093 | TCP | Alertmanager | Admin IPs only (or VPN) |
| 3000 | TCP | Grafana | Admin IPs only (or VPN) |

## Deployment Architecture

```
Internet → [Firewall: 80,443] → Caddy (ports 80/443)
                              ├──→ Frontend (static files)
                              ├──→ /api/* → Go App (port 9091)
                              ├──→ /api/public/health → Go App
                              ├──→ /api/public/ready → Go App
                              └──→ /api/internal/metrics → Go App (METRICS_API_KEY)

Internal Network (shared_network):
  ├── Caddy
  ├── Go App
  ├── PostgreSQL (port 5432)
  ├── Frontend (build output only)
  ├── Backup Service
  └── Monitoring (Prometheus, Node Exporter, Postgres Exporter)
```

## Server Setup Checklist

- [ ] Provision VM with 2 vCPU, 4 GB RAM, 50 GB SSD
- [ ] Install Ubuntu 22.04/24.04 LTS
- [ ] Create non-root user with sudo access
- [ ] Configure SSH key authentication (disable password auth)
- [ ] Configure UFW: `ufw allow 22/tcp; ufw allow 80/tcp; ufw allow 443/tcp; ufw enable`
- [ ] Install Docker Engine: `curl -fsSL https://get.docker.com | sh`
- [ ] Install Docker Compose plugin (included in modern Docker)
- [ ] Add user to docker group: `usermod -aG docker $USER`
- [ ] Create `shared_network`: `docker network create shared_network`
- [ ] Clone repository: `git clone https://github.com/rezoroyone-dev/pranichealing.git`
- [ ] Checkout branch: `cd pranichealing && git checkout nature-green-final`