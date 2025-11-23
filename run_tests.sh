#!/bin/bash

# Unified Test Runner for PR Review Service
# Usage: ./run_tests.sh [integration|e2e|all]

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

# Print summary
print_summary() {
    print_header "Test Results Summary"
    echo -e "Test results saved to: ${YELLOW}$RESULTS_DIR${NC}\n"
    
    if [ -f "$RESULTS_DIR/integration_tests.log" ]; then
        echo -e "${GREEN}[OK] Integration Tests:${NC}"
        tail -5 "$RESULTS_DIR/integration_tests.log" | grep -E "PASSED|FAILED|passed" || echo "  See log for details"
    fi
    
    if [ -f "$RESULTS_DIR/e2e_tests.log" ]; then
        echo -e "\n${GREEN}[OK] E2E Tests:${NC}"
        tail -5 "$RESULTS_DIR/e2e_tests.log" | grep -E "PASSED|FAILED|passed" || echo "  See log for details"
    fi
}

# Main execution
main() {
    print_header "PR Review Service - Test Suite"
    echo -e "Test Type: ${YELLOW}$TEST_TYPE${NC}"
    echo -e "Start Time: $(date)\n"
    
    check_server
    
    case "$TEST_TYPE" in
        integration)
            run_integration_tests
            ;;
        e2e)
            run_e2e_tests
            ;;
        all)
            run_integration_tests
            run_e2e_tests
            ;;
        *)
            echo -e "${RED}Unknown test type: $TEST_TYPE${NC}"
            echo "Usage: ./run_tests.sh [integration|e2e|all]"
            exit 1
            ;;
    esac
    
    print_summary
    
    echo -e "\n${GREEN}[OK] Test suite completed!${NC}"
    echo -e "End Time: $(date)\n"
}

main "$@"