@echo off
chcp 65001 >nul
title NilBazaar Core Application Runner
cls
echo [Nilang] NilBazaar মেইন অ্যাপ্লিকেশন রান হচ্ছে...
nil run src\main.nil
echo.
echo [Nilang] ইন্টিগ্রেশন টেস্ট রান হচ্ছে...
nil run test\test_ecommerce.nil
pause
