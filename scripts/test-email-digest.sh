#!/bin/bash
# Email Digest Feature - End-to-End Test Runner
# This script runs all tests for the email digest feature

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
NC='\033[0m' # No Color

# Project root directory
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "======================================"
echo "Email Digest E2E Test Runner"
echo "======================================"
echo ""

# Function to print colored output
print_status() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

# Function to run backend tests
run_backend_tests() {
    print_status "$YELLOW" "Running backend email tests..."
    echo ""

    # Run email package tests
    go test -v -timeout=5m ./internal/email/...
    if [ $? -eq 0 ]; then
        print_status "$GREEN" "✓ Email package tests passed"
    else
        print_status "$RED" "✗ Email package tests failed"
        return 1
    fi

    echo ""

    # Run email handler tests
    go test -v -timeout=5m ./internal/handlers/email/...
    if [ $? -eq 0 ]; then
        print_status "$GREEN" "✓ Email handler tests passed"
    else
        print_status "$RED" "✗ Email handler tests failed"
        return 1
    fi

    echo ""

    # Run integration tests
    go test -v -timeout=5m -tags=integration ./internal/email/...
    if [ $? -eq 0 ]; then
        print_status "$GREEN" "✓ Integration tests passed"
    else
        print_status "$RED" "✗ Integration tests failed"
        return 1
    fi
}

# Function to run frontend tests
run_frontend_tests() {
    print_status "$YELLOW" "Running frontend email tests..."
    echo ""

    cd frontend

    # Run EmailTab component tests
    npm test -- EmailTab.spec.ts --run
    if [ $? -eq 0 ]; then
        print_status "$GREEN" "✓ EmailTab tests passed"
    else
        print_status "$RED" "✗ EmailTab tests failed"
        return 1
    fi

    cd "$PROJECT_ROOT"
}

# Function to verify build
verify_build() {
    print_status "$YELLOW" "Verifying application builds..."
    echo ""

    go build ./...
    if [ $? -eq 0 ]; then
        print_status "$GREEN" "✓ Application builds successfully"

        # Clean up binary
        rm -f mrss mrss.exe
    else
        print_status "$RED" "✗ Application build failed"
        return 1
    fi

    echo ""
}

# Function to run coverage report
run_coverage() {
    print_status "$YELLOW" "Running tests with coverage..."
    echo ""

    go test -v -timeout=5m -coverprofile=coverage.out -covermode=atomic ./internal/email/...
    go tool cover -html=coverage.out -o coverage.html
    print_status "$GREEN" "✓ Coverage report generated: coverage.html"
}

# Main test execution
main() {
    local test_type=$1

    case "$test_type" in
        backend)
            run_backend_tests
            ;;
        frontend)
            run_frontend_tests
            ;;
        build)
            verify_build
            ;;
        coverage)
            run_coverage
            ;;
        all|"")
            verify_build
            echo ""
            run_backend_tests
            echo ""
            run_frontend_tests
            ;;
        *)
            echo "Usage: $0 [all|backend|frontend|build|coverage]"
            echo "  all      - Run all tests (default)"
            echo "  backend  - Run backend tests only"
            echo "  frontend - Run frontend tests only"
            echo "  build    - Verify build only"
            echo "  coverage - Run tests with coverage"
            exit 1
            ;;
    esac

    echo ""
    print_status "$GREEN" "======================================"
    print_status "$GREEN" "All tests completed successfully!"
    print_status "$GREEN" "======================================"
}

# Run main function
main "$@"
