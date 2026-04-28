@echo off
setlocal enabledelayedexpansion

echo ========================================
echo DevOps Manager (Go) - Publish and Deploy
echo ========================================
echo.

REM Define publish directory
set "PUBLISH_DIR=%USERPROFILE%\.local\publish"

REM Create publish directory if it doesn't exist
if not exist "%PUBLISH_DIR%" (
    echo Creating publish directory: %PUBLISH_DIR%
    mkdir "%PUBLISH_DIR%"
)

REM Navigate to this script's directory (devops-go)
cd /d "%~dp0"

echo Building Go binary...
echo Target: %PUBLISH_DIR%\devops.exe
echo.

REM Build directly to the publish dir. -s -w strips debug info for smaller binary.
go build -ldflags "-s -w" -trimpath -o "%PUBLISH_DIR%\devops.exe" .

if %ERRORLEVEL% neq 0 (
    echo.
    echo [ERROR] Build failed!
    pause
    exit /b 1
)

echo.
echo ========================================
echo Build completed successfully!
echo ========================================
echo.
echo Executable location: %PUBLISH_DIR%\devops.exe
echo.

REM Check if directory is already in PATH
set "PATH_TO_ADD=%PUBLISH_DIR%"
set "PATH_EXISTS=0"

REM Get current user PATH
for /f "tokens=2*" %%a in ('reg query "HKCU\Environment" /v PATH 2^>nul') do set "CURRENT_PATH=%%b"

REM Check if path already exists
echo %CURRENT_PATH% | find /i "%PATH_TO_ADD%" >nul
if %ERRORLEVEL% equ 0 (
    set "PATH_EXISTS=1"
)

if !PATH_EXISTS! equ 1 (
    echo [INFO] Path already exists in user PATH variable
    echo        %PATH_TO_ADD%
) else (
    echo Adding to user PATH variable...

    if defined CURRENT_PATH (
        setx PATH "%CURRENT_PATH%;%PATH_TO_ADD%" >nul
    ) else (
        setx PATH "%PATH_TO_ADD%" >nul
    )

    if !ERRORLEVEL! equ 0 (
        echo [SUCCESS] Added to PATH: %PATH_TO_ADD%
        echo.
        echo [IMPORTANT] You need to restart your command prompt
        echo             for the PATH changes to take effect.
    ) else (
        echo [ERROR] Failed to update PATH variable
        echo.
        echo Please add manually:
        echo 1. Open System Properties ^> Environment Variables
        echo 2. Edit user PATH variable
        echo 3. Add: %PATH_TO_ADD%
    )
)

echo.
echo ========================================
echo Installation Complete!
echo ========================================
echo.
echo You can now run 'devops' from any directory
echo (after restarting your command prompt)
echo.
echo Example: devops help
echo          devops list bug --top 10
echo.

REM Don't pause when invoked from JetBrains run config (no console)
if "%1" neq "--no-pause" pause
