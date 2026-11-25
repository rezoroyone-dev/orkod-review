# ORKOD Staging — Monitoring Setup

## Monitoring Stack Components

| Component | Purpose | Port | Access |
|-----------|---------|------|--------|
| **Prometheus** | Metrics collection & storage | 9090 | Admin only (VPN/firewall) |
| **Alertmanager** | Alert routing & deduplication | 9093 | Admin only |
| **Grafana** | Dashboards & visualization | 3000 | Admin only |
| **Node Exporter** | Host metrics (CPU, RAM, disk, net) | 9100 | Internal |
| **Postgres Exporter** | PostgreSQL metrics | 9187 | Internal |

## Deployment

```bash
# Run setup script (creates configs in ./monitoring/)
./scripts/staging/setup-monitoring.sh

# Deploy monitoring stack
cd monitoring
docker compose -f docker-compose.monitoring.yml up -d

# Verify
docker compose -f docker-compose.monitoring.yml ps
```

## Metrics Collected

### Application Metrics (ORKOD Go App)
**Endpoint**: `https://staging.orkodcenter.com/api/internal/metrics`
**Auth**: `METRICS_API_KEY` via `X-Metrics-Key` header or `?key=` query param

| Metric | Type | Description |
|--------|------|-------------|
| `http_requests_total` | Counter | Total HTTP requests by method, path, status |
| `http_request_duration_seconds` | Histogram | Request latency (p50, p95, p99) |
| `http_request_size_bytes` | Histogram | Request body size |
| `http_response_size_bytes` | Histogram | Response body size |
| `go_goroutines` | Gauge | Active goroutines |
| `go_memstats_alloc_bytes` | Gauge | Heap allocated |
| `go_memstats_sys_bytes` | Gauge | Total memory from OS |
| `go_gc_duration_seconds` | Summary | GC pause times |
| `db_pool_open_connections` | Gauge | Active DB connections |
| `db_pool_idle_connections` | Gauge | Idle DB connections |
| `db_pool_wait_count` | Counter | Connection wait events |
| `db_pool_wait_duration_seconds` | Histogram | Connection wait time |

### Infrastructure Metrics (Node Exporter)

| Metric | Description |
|--------|-------------|
| `node_cpu_seconds_total` | CPU time by mode |
| `node_memory_*` | Memory usage (available, used, buffers, cache) |
| `node_filesystem_*` | Disk usage (size, free, avail) |
| `node_network_*` | Network I/O (bytes, packets, errors) |
| `node_load1/5/15` | Load averages |
| `node_disk_*` | Disk I/O (reads, writes, latency) |

### PostgreSQL Metrics (Postgres Exporter)

| Metric | Description |
|--------|-------------|
| `pg_stat_database_*` | Per-database stats (commits, rollbacks, rows) |
| `pg_stat_activity_count` | Active connections |
| `pg_database_size_bytes` | Database size |
| `pg_table_size_bytes` | Table sizes |
| `pg_index_size_bytes` | Index sizes |
| `pg_locks_*` | Lock statistics |
| `pg_replication_*` | Replication lag (if applicable) |

## Prometheus Configuration

### Scrape Targets

```yaml
# monitoring/prometheus.yml
scrape_configs:
  - job_name: 'orkod-app'
    metrics_path: '/api/internal/metrics'
    scheme: 'https'
    static_configs:
      - targets: ['staging.orkodcenter.com']
    # Auth via query param (Prometheus 2.45+)
    params:
      key: ['${METRICS_API_KEY}']

  - job_name: 'node'
    static_configs:
      - targets: ['node-exporter:9100']

  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-exporter:9187']
```

### Internal Metrics Protection

The `/api/internal/metrics` endpoint **requires** `METRICS_API_KEY`:
- Returns **503** if `METRICS_API_KEY` not configured (fail-closed)
- Returns **401** if key missing or invalid
- Returns **200** with Prometheus metrics if valid

**Never expose this endpoint publicly** — only Prometheus (internal) should scrape it.

## Alert Rules

Created in `monitoring/alerts.yml`:

| Alert | Condition | Severity | Duration |
|-------|-----------|----------|----------|
| `ApplicationDown` | `up{job="orkod-app"} == 0` | Critical | 2m |
| `HighErrorRate` | 5xx rate > 5% | Warning | 5m |
| `HighApiLatency` | p95 > 2s | Warning | 5m |
| `DatabaseConnectionsHigh` | > 80% of max | Warning | 5m |
| `DiskSpaceLow` | < 15% free | Warning | 5m |
| `BackupFailed` | No success in 24h | Critical | 1h |
| `HighMemoryUsage` | Container > 85% | Warning | 10m |
| `HighCpuUsage` | Container > 80% | Warning | 10m |

## Grafana Dashboards

### Pre-configured Data Source
- **Prometheus** at `http://prometheus:9090` (auto-provisioned)

### Recommended Dashboards (import IDs)

| Dashboard | Grafana ID | Description |
|-----------|------------|-------------|
| Node Exporter Full | 1860 | Host system metrics |
| PostgreSQL Overview | 9628 | Database metrics |
| Docker Container Metrics | 893 | Per-container resources |
| Go Application Metrics | Custom | ORKOD-specific |

### Custom ORKOD Dashboard Panels

```json
{
  "panels": [
    {"title": "RPS", "targets": [{"expr": "sum(rate(http_requests_total[1m]))"}]},
    {"title": "Error Rate", "targets": [{"expr": "sum(rate(http_requests_total{status=~\"5..\"}[5m])) / sum(rate(http_requests_total[5m]))"}]},
    {"title": "p50 Latency", "targets": [{"expr": "histogram_quantile(0.50, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))"}]},
    {"title": "p95 Latency", "targets": [{"expr": "histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))"}]},
    {"title": "p99 Latency", "targets": [{"expr": "histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))"}]},
    {"title": "Active Goroutines", "targets": [{"expr": "go_goroutines"}]},
    {"title": "Heap Alloc (MB)", "targets": [{"expr": "go_memstats_alloc_bytes / 1024 / 1024"}]},
    {"title": "DB Connections", "targets": [{"expr": "db_pool_open_connections"}, {"expr": "db_pool_idle_connections"}]}
  ]
}
```

## Alertmanager Configuration

```yaml
# monitoring/alertmanager.yml
route:
  group_by: ['alertname', 'job']
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 4h
  receiver: 'default'

receivers:
  - name: 'default'
    # Configure ONE of:
    email_configs:
      - to: 'alerts@orkodcenter.com'
        from: 'alertmanager@orkodcenter.com'
        smarthost: 'smtp.example.com:587'
        auth_username: 'alerts@orkodcenter.com'
        auth_password: '${EMAIL_PASSWORD}'
    # OR Slack:
    # slack_configs:
    #   - api_url: '${SLACK_WEBHOOK_URL}'
    #     channel: '#orkod-alerts'
    # OR PagerDuty:
    # pagerduty_configs:
    #   - service_key: '${PAGERDUTY_KEY}'
```

## Access Control

| Service | Port | Access Method |
|---------|------|---------------|
| Prometheus | 9090 | SSH tunnel or VPN only |
| Alertmanager | 9093 | SSH tunnel or VPN only |
| Grafana | 3000 | SSH tunnel or VPN only |

**Do not expose monitoring ports to the internet.**

### SSH Tunnel Access

```bash
# From admin machine
ssh -L 9090:localhost:9090 -L 9093:localhost:9093 -L 3000:localhost:3000 user@staging-server

# Then access:
# Prometheus: http://localhost:9090
# Alertmanager: http://localhost:9093
# Grafana: http://localhost:3000 (admin / GRAFANA_ADMIN_PASSWORD)
```

## Log Monitoring

### Quick Log Check

```bash
# Created by setup-monitoring.sh
./monitoring/check-logs.sh app 100
./monitoring/check-logs.sh db 50
./monitoring/check-logs.sh caddy 50
```

### Structured Logs (Application)

The Go app outputs JSON logs. Key fields:
```json
{
  "level": "info|warn|error",
  "timestamp": "2026-11-16T07:00:00Z",
  "message": "request completed",
  "method": "GET",
  "path": "/api/conditions",
  "status": 200,
  "latency_ms": 45,
  "user_id": 123
}
```

## Health Check Integration

Monitoring stack also checks:
- `GET /api/public/health` → liveness
- `GET /api/public/ready` → readiness (includes DB connectivity)

## Backup Monitoring

The backup service exports:
- `backup_last_success_timestamp` (Unix epoch)
- `backup_last_size_bytes`
- `backup_offsite_last_success_timestamp`

Alert if `time() - backup_last_success_timestamp > 86400` (24h).

## Maintenance

| Task | Frequency |
|------|-----------|
| Check Prometheus storage | Weekly |
| Verify alert delivery | Weekly |
| Review dashboard relevance | Monthly |
| Update Grafana/plugins | Monthly |
| Test alert rules | Quarterly |
| Backup Prometheus data | Before upgrades |

## Security Notes

- **Grafana admin password**: Set via `GRAFANA_ADMIN_PASSWORD` env var
- **Prometheus/Alertmanager**: No auth by default — restrict by firewall/VPN
- **Metrics endpoint**: Protected by `METRICS_API_KEY` at application level
- **Exporters**: Bind to internal network only (`shared_network`)