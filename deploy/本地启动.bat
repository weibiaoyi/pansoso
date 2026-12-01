@echo off
title ≈ÃÀ—À— - ±æµÿ∆Ù∂Ø
cd /d "%~dp0.."
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0deploy.ps1" local
echo.
pause
