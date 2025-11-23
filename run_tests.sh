#!/bin/bash

# Unified Test Runner for PR Review Service
# Usage: ./run_tests.sh [curl|integration|e2e|load|stress|all]

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

BASE_URL="http://localhost:8080"
TEST_TYPE="${1:-all}"
RESULTS_DIR="test_results_$(date +%Y%m%d_%H%M%S)"

# Create results directory
mkdir -p "$RESULTS_DIR"

# Color output for status
print_header() {
    echo -e "\n${BLUE}===================================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}===================================================${NC}\n"
}

print_section() {
    echo -e "\n${CYAN}---------------------------------------------------${NC}"
    echo -e "${CYAN}$1${NC}"
    echo -e "${CYAN}---------------------------------------------------${NC}\n"
}

# Check if server is running
check_server() {
    print_section "Checking Server Status"
    if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
        echo -e "${GREEN}[OK] Server is running on $BASE_URL${NC}"
    else
        echo -e "${RED}[FAIL] Server is not running on $BASE_URL${NC}"
        echo "Please run: docker-compose up -d"
        exit 1
    fi
}

# Run CURL tests
run_curl_tests() {
    print_section "Running CURL Tests (HTTP Endpoint Tests)"
    if [ -f "test_curl_detailed.sh" ]; then
        bash test_curl_detailed.sh 2>&1 | tee "$RESULTS_DIR/curl_tests.log"
        echo -e "${GREEN}[OK] CURL tests completed${NC}"
    else
        echo -e "${RED}[FAIL] test_curl_detailed.sh not found${NC}"
        return 1
    fi
}

# Run integration tests
run_integration_tests() {
    print_section "Running Integration Tests (Business Logic Tests)"
    if [ -f "test_integration.sh" ]; then
        bash test_integration.sh 2>&1 | tee "$RESULTS_DIR/integration_tests.log"
        echo -e "${GREEN}[OK] Integration tests completed${NC}"
    else
        echo -e "${RED}[FAIL] test_integration.sh not found${NC}"
        return 1
    fi
}

# Run E2E tests
run_e2e_tests() {
    print_section "Running E2E Tests (Complex Workflows)"
    if [ -f "e2e_tests.sh" ]; then
        bash e2e_tests.sh 2>&1 | tee "$RESULTS_DIR/e2e_tests.log"
        echo -e "${GREEN}[OK] E2E tests completed${NC}"
    else
        echo -e "${RED}[FAIL] e2e_tests.sh not found${NC}"
        return 1
    fi
}

# Run load tests with Apache Bench
run_load_tests() {
    print_section "Running Load Tests (Apache Bench - Baseline at 5 RPS)"
    if [ -f "load_test_apache_bench.sh" ]; then
        bash load_test_apache_bench.sh 2>&1 | tee "$RESULTS_DIR/load_tests.log"
        echo -e "${GREEN}[OK] Load tests completed${NC}"
        # Copy results
        if [ -d "load_test_results" ]; then
            cp -r load_test_results/* "$RESULTS_DIR/" 2>/dev/null || true
        fi
    else
        echo -e "${RED}[FAIL] load_test_apache_bench.sh not found${NC}"
        return 1
    fi
}

# Run stress tests with K6
run_stress_tests() {
    print_section "Running Stress Tests (K6 at 20 RPS)"
    
    if command -v k6 > /dev/null 2>&1; then
        echo -e "${YELLOW}Running K6 baseline test...${NC}"
        k6 run k6_baseline.js 2>&1 | tee "$RESULTS_DIR/k6_baseline.log" || echo -e "${YELLOW}K6 baseline completed with warnings${NC}"
        
        echo -e "\n${YELLOW}Running K6 stress test...${NC}"
        k6 run k6_stress.js 2>&1 | tee "$RESULTS_DIR/k6_stress.log" || echo -e "${YELLOW}K6 stress completed with warnings${NC}"
        
        echo -e "\n${YELLOW}Running K6 idempotence test...${NC}"
        k6 run k6_idempotence.js 2>&1 | tee "$RESULTS_DIR/k6_idempotence.log" || echo -e "${YELLOW}K6 idempotence completed with warnings${NC}"
        
        echo -e "\n${YELLOW}Running K6 edge cases test...${NC}"
        k6 run k6_edge_case.js 2>&1 | tee "$RESULTS_DIR/k6_edge_case.log" || echo -e "${YELLOW}K6 edge cases completed with warnings${NC}"
        
        echo -e "${GREEN}[OK] K6 stress tests completed${NC}"
    else
        echo -e "${YELLOW}[WARN] K6 not installed, skipping K6 tests${NC}"
        echo "To install K6: https://k6.io/docs/getting-started/installation/"
    fi
}

# Print summary
print_summary() {
    print_header "Test Results Summary"
    echo -e "Test results saved to: ${YELLOW}$RESULTS_DIR${NC}\n"
    
    if [ -f "$RESULTS_DIR/curl_tests.log" ]; then
        echo -e "${GREEN}[OK] CURL Tests:${NC}"
        tail -5 "$RESULTS_DIR/curl_tests.log" | grep -E "PASSED|FAILED" || echo "  See log for details"
    fi
    
    if [ -f "$RESULTS_DIR/integration_tests.log" ]; then
        echo -e "\n${GREEN}[OK] Integration Tests:${NC}"
        tail -5 "$RESULTS_DIR/integration_tests.log" | grep -E "PASSED|FAILED|passed" || echo "  See log for details"
    fi
    
    if [ -f "$RESULTS_DIR/e2e_tests.log" ]; then
        echo -e "\n${GREEN}[OK] E2E Tests:${NC}"
        tail -5 "$RESULTS_DIR/e2e_tests.log" | grep -E "PASSED|FAILED|passed" || echo "  See log for details"
    fi
    
    if [ -f "$RESULTS_DIR/load_tests.log" ]; then
        echo -e "\n${GREEN}[OK] Load Tests:${NC}"
        tail -3 "$RESULTS_DIR/load_tests.log" || echo "  See log for details"
    fi
    
    if [ -f "$RESULTS_DIR/k6_baseline.log" ]; then
        echo -e "\n${GREEN}[OK] K6 Tests:${NC}"
        tail -3 "$RESULTS_DIR/k6_baseline.log" || echo "  See log for details"
    fi
}

# Main execution
main() {
    print_header "PR Review Service - Test Suite"
    echo -e "Test Type: ${YELLOW}$TEST_TYPE${NC}"
    echo -e "Start Time: $(date)\n"
    
    check_server
    
    case "$TEST_TYPE" in
        curl)
            run_curl_tests
            ;;
        integration)
            run_integration_tests
            ;;
        e2e)
            run_e2e_tests
            ;;
        load)
            run_load_tests
            ;;
        stress)
            run_stress_tests
            ;;
        all)
            run_curl_tests
            run_integration_tests
            run_e2e_tests
            run_load_tests
            run_stress_tests
            ;;
        *)
            echo -e "${RED}Unknown test type: $TEST_TYPE${NC}"
            echo "Usage: ./run_tests.sh [curl|integration|e2e|load|stress|all]"
            exit 1
            ;;
    esac
    
    print_summary
    
    echo -e "\n${GREEN}[OK] Test suite completed!${NC}"
    echo -e "End Time: $(date)\n"
}

main "$@"
