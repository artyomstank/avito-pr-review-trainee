#!/bin/bash

# Quick Start Script for Viewing Metrics in Grafana
# Usage: bash view_metrics.sh

set -e

echo "PR Review Service - Metrics Monitoring Setup"
echo "=============================================="
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

# Check if services are running
echo "Checking services..."
docker-compose ps > /dev/null 2>&1 || {
    echo -e "${YELLOW}Services not running. Starting...${NC}"
    docker-compose up -d
    echo "Waiting for services to start..."
    sleep 10
}

# Wait for services to be ready
echo "Verifying services are ready..."
sleep 2

# Check Prometheus
echo -n "Prometheus... "
curl -s http://localhost:9091/-/healthy > /dev/null && echo -e "${GREEN}OK${NC}" || echo "WAITING"

# Check Grafana
echo -n "Grafana... "
curl -s http://localhost:3000/api/health > /dev/null && echo -e "${GREEN}OK${NC}" || echo "WAITING"

# Check App
echo -n "App... "
curl -s http://localhost:8080/health > /dev/null && echo -e "${GREEN}OK${NC}" || echo "WAITING"

echo ""
echo "Generating load for metrics..."
echo ""

# Generate load
bash << 'LOAD'
for i in {1..200}; do
  curl -s http://localhost:8080/health > /dev/null &
  curl -s http://localhost:8080/stats > /dev/null &
  curl -s "http://localhost:8080/team/get?team_name=backend" > /dev/null &
done
wait
echo "Load test completed!"
LOAD

echo ""
echo -e "${GREEN}Setup Complete!${NC}"
echo ""
echo "Access Grafana Dashboard:"
echo -e "  ${BLUE}URL: http://localhost:3000${NC}"
echo -e "  ${BLUE}Username: admin${NC}"
echo -e "  ${BLUE}Password: admin${NC}"
echo ""
echo "Other Services:"
echo -e "  ${BLUE}Prometheus: http://localhost:9091${NC}"
echo -e "  ${BLUE}App Metrics: http://localhost:9090/metrics${NC}"
echo -e "  ${BLUE}App Health: http://localhost:8080/health${NC}"
echo ""
echo "Next Steps:"
echo "1. Open http://localhost:3000 in your browser"
echo "2. Login with admin/admin"
echo "3. Go to Configuration > Data Sources"
echo "4. Verify Prometheus is connected"
echo "5. Create a new dashboard or import one"
echo ""
echo "For detailed setup guide, see GRAFANA_SETUP.md"
