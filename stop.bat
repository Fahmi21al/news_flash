@echo off
setlocal EnableDelayedExpansion
title Flash News Studio - Stop

set BACKEND_PORT=8080
set FRONTEND_PORT=5173

cls
echo.
echo  =================================================================
echo  ^|                                                               ^|
echo  ^|            F L A S H   N E W S   S T U D I O                 ^|
echo  ^|                    Menghentikan Server...                     ^|
echo  ^|                                                               ^|
echo  =================================================================
echo.

set KILLED=0

:: ─── Kill by window title ─────────────────────────────────────────────────────
echo  [1/2] Menghentikan proses berdasarkan nama window...

taskkill /FI "WINDOWTITLE eq Flash News - Backend  :8080" /F >nul 2>&1
if not errorlevel 1 (
    echo         Backend window dihentikan.
    set KILLED=1
)

taskkill /FI "WINDOWTITLE eq Flash News - Frontend :5173" /F >nul 2>&1
if not errorlevel 1 (
    echo         Frontend window dihentikan.
    set KILLED=1
)

:: ─── Kill by port (jaring pengaman) ──────────────────────────────────────────
echo.
echo  [2/2] Membersihkan port %BACKEND_PORT% dan %FRONTEND_PORT% ^(jaring pengaman^)...

for /f "tokens=5" %%p in ('netstat -ano 2^>nul ^| findstr ":%BACKEND_PORT% "') do (
    if not "%%p"=="0" (
        taskkill /PID %%p /F >nul 2>&1
        if not errorlevel 1 (
            echo         Port %BACKEND_PORT% ^(PID %%p^) dihentikan.
            set KILLED=1
        )
    )
)

for /f "tokens=5" %%p in ('netstat -ano 2^>nul ^| findstr ":%FRONTEND_PORT% "') do (
    if not "%%p"=="0" (
        taskkill /PID %%p /F >nul 2>&1
        if not errorlevel 1 (
            echo         Port %FRONTEND_PORT% ^(PID %%p^) dihentikan.
            set KILLED=1
        )
    )
)

:: ─── Kill sisa proses api.exe ────────────────────────────────────────────────
tasklist /FI "IMAGENAME eq api.exe" 2>nul | find /I "api.exe" >nul
if not errorlevel 1 (
    taskkill /IM api.exe /F >nul 2>&1
    echo         Proses api.exe dihentikan.
    set KILLED=1
)

echo.
if "!KILLED!"=="1" (
    echo  =================================================================
    echo  ^|  Status : SEMUA PROSES BERHASIL DIHENTIKAN                    ^|
    echo  ^|  Port %BACKEND_PORT% dan %FRONTEND_PORT% sudah bebas.                   ^|
    echo  =================================================================
) else (
    echo  =================================================================
    echo  ^|  Info   : Tidak ada proses Flash News Studio yang berjalan.   ^|
    echo  =================================================================
)
echo.
timeout /t 2 /nobreak >nul
