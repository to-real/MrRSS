@echo off
REM Email Digest Feature - End-to-End Test Runner (Windows)
REM This script runs all tests for the email digest feature

setlocal enabledelayedexpansion

REM Get project root directory
set PROJECT_ROOT=%~dp0..\..
cd /d "%PROJECT_ROOT%"

echo ======================================
echo Email Digest E2E Test Runner
echo ======================================
echo.

REM Function to run backend tests
:run_backend_tests
    echo [YELLOW]Running backend email tests...
    echo.

    REM Run email package tests
    go test -v -timeout=5m ./internal/email/...
    if %errorlevel% neq 0 (
        echo [RED]Email package tests failed
        exit /b 1
    )
    echo [GREEN]Email package tests passed
    echo.

    REM Run email handler tests
    go test -v -timeout=5m ./internal/handlers/email/...
    if %errorlevel% neq 0 (
        echo [RED]Email handler tests failed
        exit /b 1
    )
    echo [GREEN]Email handler tests passed
    echo.

    REM Run integration tests
    go test -v -timeout=5m -tags=integration ./internal/email/...
    if %errorlevel% neq 0 (
        echo [RED]Integration tests failed
        exit /b 1
    )
    echo [GREEN]Integration tests passed
    goto :eof

REM Function to run frontend tests
:run_frontend_tests
    echo [YELLOW]Running frontend email tests...
    echo.

    cd frontend

    REM Run EmailTab component tests
    npm test -- EmailTab.spec.ts --run
    if %errorlevel% neq 0 (
        echo [RED]EmailTab tests failed
        cd /d "%PROJECT_ROOT%"
        exit /b 1
    )
    echo [GREEN]EmailTab tests passed

    cd /d "%PROJECT_ROOT%"
    goto :eof

REM Function to verify build
:verify_build
    echo [YELLOW]Verifying application builds...
    echo.

    go build ./...
    if %errorlevel% neq 0 (
        echo [RED]Application build failed
        exit /b 1
    )
    echo [GREEN]Application builds successfully

    REM Clean up binary
    if exist mrss.exe del /f mrss.exe
    if exist mrss del /f mrss
    echo.
    goto :eof

REM Function to run coverage report
:run_coverage
    echo [YELLOW]Running tests with coverage...
    echo.

    go test -v -timeout=5m -coverprofile=coverage.out -covermode=atomic ./internal/email/...
    go tool cover -html=coverage.out -o coverage.html
    echo [GREEN]Coverage report generated: coverage.html
    goto :eof

REM Main execution
if "%1"=="backend" goto run_backend_tests
if "%1"=="frontend" goto run_frontend_tests
if "%1"=="build" goto verify_build
if "%1"=="coverage" goto run_coverage

REM Default: run all tests
call :verify_build
echo.
call :run_backend_tests
echo.
call :run_frontend_tests

echo.
echo ======================================
echo [GREEN]All tests completed!
echo ======================================
goto :eof
