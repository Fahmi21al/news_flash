@echo off
setlocal EnableDelayedExpansion
title Flash News Studio - Launcher

set BACKEND_PORT=8080
set FRONTEND_PORT=5173
set ROOT=%~dp0

:: Tambah path Go dan Node agar pasti ketemu
set PATH=%PATH%;C:\Program Files\Go\bin;C:\Go\bin;C:\Program Files\nodejs;%LOCALAPPDATA%\Programs\node;%APPDATA%\npm

cls
echo.
echo  =================================================================
echo  ^|                                                               ^|
echo  ^|            F L A S H   N E W S   S T U D I O                 ^|
echo  ^|                     Smart Launcher v3                         ^|
echo  ^|                                                               ^|
echo  =================================================================
echo.

:: ─── Step 1: Hentikan proses lama ────────────────────────────────────────────
echo  [1/3] Menghentikan proses lama...

taskkill /FI "WINDOWTITLE eq Flash News - Backend  :8080" /F >nul 2>&1
taskkill /FI "WINDOWTITLE eq Flash News - Frontend :5173" /F >nul 2>&1
taskkill /IM api.exe /F >nul 2>&1

for /f "tokens=5" %%p in ('netstat -ano 2^>nul ^| findstr ":%BACKEND_PORT% "') do (
    if not "%%p"=="0" taskkill /PID %%p /F >nul 2>&1
)
for /f "tokens=5" %%p in ('netstat -ano 2^>nul ^| findstr ":%FRONTEND_PORT% "') do (
    if not "%%p"=="0" taskkill /PID %%p /F >nul 2>&1
)

echo         Selesai.
echo.

:: ─── Step 2: Build backend ───────────────────────────────────────────────────
echo  [2/3] Build backend...
cd /d "%ROOT%backend"
go build -o api.exe ./cmd/...
if errorlevel 1 (
    echo  [ERROR] Build gagal!
    pause
    exit /b 1
)
echo         api.exe siap.
echo.

:: ─── Step 3: Jalankan ────────────────────────────────────────────────────────
echo  [3/3] Menjalankan Backend dan Frontend...

start "Flash News - Backend  :8080" cmd /k "color 0A && cd /d %ROOT%backend && api.exe"
timeout /t 2 /nobreak >nul
start "Flash News - Frontend :5173" cmd /k "color 0B && cd /d %ROOT%frontend && npm run dev"

echo.
timeout /t 4 /nobreak >nul
start "" "http://localhost:%FRONTEND_PORT%"

echo  =================================================================
echo  ^|  Frontend    : http://localhost:%FRONTEND_PORT%                       ^|
echo  ^|  Backend API : http://localhost:%BACKEND_PORT%                        ^|
echo  ^|  Tutup kedua terminal untuk menghentikan server               ^|
echo  =================================================================
echo.
pause
