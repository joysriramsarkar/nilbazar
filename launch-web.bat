@echo off
chcp 65001 >nul
title নীলবাজার (NilBazaar) — Onuron Sovereign eCommerce
cls
echo ======================================================================
echo    🛍️  নীলবাজার (NilBazaar) — Onuron Sovereign eCommerce Platform
echo        Powered by Nilang Language ^& Alap Web Framework
echo ======================================================================
echo.
echo [1/2] Nilang ব্যাকএন্ড ডোমেন ইন্টিগ্রেশন টেস্ট যাচাই...
nil run test\test_ecommerce.nil
if %ERRORLEVEL% neq 0 (
    echo ❌ ডোমেন টেস্ট ব্যর্থ হয়েছে।
    pause
    exit /b %ERRORLEVEL%
)
echo.
echo [2/2] Alap ওয়েব সার্ভার চালু হচ্ছে...
echo ব্রাউজারে প্রবেশ করুন: http://localhost:8088
echo সার্ভার বন্ধ করতে Ctrl+C চাপুন।
echo.
start http://localhost:8088
if exist ecommerce-server.exe (
    ecommerce-server.exe
) else (
    go run main.go
)
pause
