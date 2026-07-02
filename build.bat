@echo off
echo ===================================================
echo   Flash News Studio - Build Script
echo ===================================================
echo.

echo [1/2] Building Backend (Go binary)...
cd backend
go build -o api.exe cmd/api/main.go
if errorlevel 1 (
    echo ERROR: Backend build failed!
    pause
    exit /b 1
)
echo ✅ Backend built: backend/api.exe
cd ..

echo [2/2] Building Frontend (Vite production build)...
cd frontend
call npm run build
if errorlevel 1 (
    echo ERROR: Frontend build failed!
    pause
    exit /b 1
)
echo ✅ Frontend built: frontend/dist/
cd ..

echo.
echo ===================================================
echo   ✅ Build selesai!
echo   Jalankan start.bat untuk menjalankan aplikasi
echo ===================================================
echo.
pause
