@echo off
title 盘搜搜 - 打包上线二进制
cd /d "%~dp0.."
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0deploy.ps1" build
echo.
pause
