@echo off
echo ================================================
echo  Flash News Studio - Buka Firewall untuk Remote
echo  (Diperlukan hak Administrator)
echo ================================================
echo.

:: Cek apakah running sebagai admin
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Script ini harus dijalankan sebagai Administrator!
    echo Klik kanan file ini dan pilih "Run as administrator"
    pause
    exit /b 1
)

echo [1/2] Membuka port 8080 (Backend)...
netsh advfirewall firewall add rule name="Flash News Backend 8080" dir=in action=allow protocol=TCP localport=8080 profile=any
if %errorlevel% == 0 (echo    OK: Port 8080 dibuka) else (echo    INFO: Rule mungkin sudah ada)

echo [2/2] Membuka port 5173 (Frontend Vite)...
netsh advfirewall firewall add rule name="Flash News Frontend 5173" dir=in action=allow protocol=TCP localport=5173 profile=any
if %errorlevel% == 0 (echo    OK: Port 5173 dibuka) else (echo    INFO: Rule mungkin sudah ada)

echo.
echo ================================================
echo  SELESAI! Kedua port sudah terbuka.
echo  Akses dari HP via Tailscale:
echo    Frontend : http://[TAILSCALE-IP]:5173
echo    Backend  : http://[TAILSCALE-IP]:8080
echo ================================================
echo.
pause
