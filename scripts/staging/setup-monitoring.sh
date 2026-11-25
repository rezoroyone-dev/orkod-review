#!/bin/bash
# Staging Monitoring Setup for ORKOD
# Configures basic monitoring for staging environment
# Usage: ./setup-monitoring.sh

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() { echo -e "${GREEN}[INFO]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

MONITORING_DIR="./monitoring"
mkdir -p "$MONITORING_DIR"

create_prometheus_config() {
    log_info "Creating Prometheus configuration..."
    
    cat > "$MONITORING_DIR/prometheus.yml" <<'EOF'
global:
  scrape_interval: 30s
  evaluation_interval: 30s

scrape_configs:
  # ORKOD Application Metrics (internal, protected)
  - job_name: 'orkod-app'
    metrics_path: '/api/internal/metrics'
    scheme: 'https'
    static_configs:
      - targets: ['staging.orkodcenter.com']
    # API key passed via header - requires custom setup or use query param
    # For staging, can use query param: ?key=METRICS_API_KEY
    # This requires Prometheus 2.45+ with headers support

  # Caddy metrics (if enabled)
  - job_name: 'caddy'
    static_configs:
      - targets: ['caddy:2019']
    # Note: Caddy admin API is disabled in staging (admin off)

  # Node Exporter for host metrics
  - job_name: 'node'
    static_configs:
      - targets: ['node-exporter:9100']

  # PostgreSQL Exporter
  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-exporter:9187']
EOF
    
    log_info "Created $MONITORING_DIR/prometheus.yml"
}

create_alert_rules() {
    log_info "Creating alert rules..."
    
    cat > "$MONITORING_DIR/alerts.yml" <<'EOF'
groups:
  - name: orkod-staging
    rules:
      # Application uptime
      - alert: ApplicationDown
        expr: up{job="orkod-app"} == 0
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "ORKOD Staging application is down"
          
      # High HTTP error rate
      - alert: HighErrorRate
        expr: |
          sum(rate(http_requests_total{job="orkod-app",status=~"5.."}[5m])) 
          / 
          sum(rate(http_requests_total{job="orkod-app"}[5m])) > 0.05
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High HTTP 5xx error rate on staging"
          
      # High API latency
      - alert: HighApiLatency
        expr: |
          histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket{job="orkod-app"}[5m])) by (le)) > 2
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High API p95 latency on staging"
          
      # Database connections high
      - alert: DatabaseConnectionsHigh
        expr: |
          pg_stat_database_numbackends / pg_settings_max_connections > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "PostgreSQL connections > 80% on staging"
          
      # Disk space low
      - alert: DiskSpaceLow
        expr: |
          (node_filesystem_avail_bytes{mountpoint="/"} / node_filesystem_size_bytes{mountpoint="/"}) < 0.15
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Disk space < 15% on staging host"
          
      # Backup failure
      - alert: BackupFailed
        expr: |
          time() - backup_last_success_timestamp > 86400
        for: 1h
        labels:
          severity: critical
        annotations:
          summary: "Staging backup has not succeeded in 24 hours"
          
      # Memory usage high
      - alert: HighMemoryUsage
        expr: |
          (container_memory_usage_bytes / container_spec_memory_limit_bytes) > 0.85
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Container memory usage > 85% on staging"
          
      # CPU usage high
      - alert: HighCpuUsage
        expr: |
          sum(rate(container_cpu_usage_seconds_total[5m])) by (container) > 0.8
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Container CPU usage > 80% on staging"
EOF
    
    log_info "Created $MONITORING_DIR/alerts.yml"
}

create_docker_compose_monitoring() {
    log_info "Creating monitoring docker-compose..."
    
    cat > "$MONITORING_DIR/docker-compose.monitoring.yml" <<'EOF'
# Monitoring stack for ORKOD Staging
# Usage: docker compose -f docker-compose.monitoring.yml up -d

services:
  prometheus:
    image: prom/prometheus:v2.47.0
    container_name: prometheus_staging
    restart: unless-stopped
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - ./alerts.yml:/etc/prometheus/alerts.yml:ro
      - prometheus_data:/prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--storage.tsdb.retention.time=30d'
      - '--web.enable-lifecycle'
    ports:
      - "9090:9090"
    networks:
      - monitoring
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 1G

  alertmanager:
    image: prom/alertmanager:v0.26.0
    container_name: alertmanager_staging
    restart: unless-stopped
    volumes:
      - ./alertmanager.yml:/etc/alertmanager/alertmanager.yml:ro
      - alertmanager_data:/alertmanager
    ports:
      - "9093:9093"
    networks:
      - monitoring
    deploy:
      resources:
        limits:
          cpus: '0.25'
          memory: 256M

  node-exporter:
    image: prom/node-exporter:v1.6.1
    container_name: node_exporter_staging
    restart: unless-stopped
    pid: host
    network_mode: host
    volumes:
      - /:/host:ro,rslave
    command:
      - '--path.rootfs=/host'
    networks:
      - monitoring
    deploy:
      resources:
        limits:
          cpus: '0.1'
          memory: 128M

  postgres-exporter:
    image: prometheuscommunity/postgres-exporter:v0.14.0
    container_name: postgres_exporter_staging
    restart: unless-stopped
    environment:
      DATA_SOURCE_NAME: "postgresql://${DB_USER}:${DB_PASSWORD}@db:5432/${DB_NAME}?sslmode=disable"
    ports:
      - "9187:9187"
    depends_on:
      - db
    networks:
      - monitoring
      - shared_network
    deploy:
      resources:
        limits:
          cpus: '0.25'
          memory: 256M

  # Grafana (optional, for visualization)
  grafana:
    image: grafana/grafana:10.1.0
    container_name: grafana_staging
    restart: unless-stopped
    environment:
      GF_SECURITY_ADMIN_USER: admin
      GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_ADMIN_PASSWORD:-changeme}
      GF_INSTALL_PLUGINS: ""
    volumes:
      - grafana_data:/var/lib/grafana
      - ./grafana-datasources.yml:/etc/grafana/provisioning/datasources/datasources.yml:ro
    ports:
      - "3000:3000"
    networks:
      - monitoring
    deploy:
      resources:
        limits:
          cpus: '0.25'
          memory: 512M

networks:
  monitoring:
    driver: bridge
  shared_network:
    external: true

volumes:
  prometheus_data:
  alertmanager_data:
  grafana_data:
EOF
    
    log_info "Created $MONITORING_DIR/docker-compose.monitoring.yml"
}

create_alertmanager_config() {
    log_info "Creating Alertmanager configuration..."
    
    cat > "$MONITORING_DIR/alertmanager.yml" <<'EOF'
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'job']
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 4h
  receiver: 'default'

receivers:
  - name: 'default'
    # Configure notification channels here (email, Slack, PagerDuty, etc.)
    # Example for email:
    # email_configs:
    #   - to: 'alerts@orkodcenter.com'
    #     from: 'alertmanager@orkodcenter.com'
    #     smarthost: 'smtp.gmail.com:587'
    #     auth_username: 'alerts@orkodcenter.com'
    #     auth_password: '${EMAIL_PASSWORD}'

inhibit_rules:
  - source_match:
      severity: 'critical'
    target_match:
      severity: 'warning'
    equal: ['alertname', 'job']
EOF
    
    log_info "Created $MONITORING_DIR/alertmanager.yml"
}

create_grafana_datasources() {
    log_info "Creating Grafana datasources..."
    
    cat > "$MONITORING_DIR/grafana-datasources.yml" <<'EOF'
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus:9090
    isDefault: true
    editable: false
EOF
    
    log_info "Created $MONITORING_DIR/grafana-datasources.yml"
}

create_log_monitoring() {
    log_info "Creating log monitoring helper..."
    
    cat > "$MONITORING_DIR/check-logs.sh" <<'EOF'
#!/bin/bash
# Quick log check for staging services
# Usage: ./check-logs.sh [service] [lines]

SERVICE="${1:-app}"
LINES="${2:-100}"

echo "=== Last $LINES lines from $SERVICE ==="
docker compose -f docker-compose.staging.yml logs --tail "$LINES" "$SERVICE"
EOF
    
    chmod +x "$MONITORING_DIR/check-logs.sh"
    log_info "Created $MONITORING_DIR/check-logs.sh"
}

# Main
echo "========================================="
echo "ORKOD Staging Monitoring Setup"
echo "========================================="

create_prometheus_config
create_alert_rules
create_docker_compose_monitoring
create_alertmanager_config
create_grafana_datasources
create_log_monitoring

echo "========================================="
log_info "Monitoring configuration created in $MONITORING_DIR"
echo ""
echo "To deploy monitoring:"
echo "  cd $MONITORING_DIR"
echo "  docker compose -f docker-compose.monitoring.yml up -d"
echo ""
echo "Access:"
echo "  Prometheus: http://staging.orkodcenter.com:9090"
echo "  Alertmanager: http://staging.orkodcenter.com:9093"
echo "  Grafana: http://staging.orkodcenter.com:3000 (admin / GRAFANA_ADMIN_PASSWORD)"
echo ""
echo "Note: Configure Alertmanager receivers (email, Slack, etc.) in alertmanager.yml"
echo "Note: Internal metrics require METRICS_API_KEY - configure Prometheus headers or use query param"