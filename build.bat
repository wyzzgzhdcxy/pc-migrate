@echo off
cd /d "%~dp0"
setlocal

rem ============================================
rem  pc-migrate build script (Wails v3)
rem  1. wails3 build (frontend + bindings + Go)
rem  2. copy exe to E:\share
rem
rem  Usage:
rem    build.bat       build and copy, pause at end
rem    build.bat -y    build and copy, no pause (for scripts)
rem ============================================

set "OUTDIR=E:\share"
set "APPNAME=pc-migrate"
set "SRC="
set "NOPAUSE=0"
if /i "%1"=="-y" set "NOPAUSE=1"

echo.
echo ============================================
echo   pc-migrate Build (Wails v3)
echo   Output: %OUTDIR%
echo ============================================
echo.

rem ---------- 1. prepare output dir ----------
echo [1/4] Checking output directory...
if not exist "%OUTDIR%" (
    mkdir "%OUTDIR%"
    if errorlevel 1 (
        echo   [ERROR] Cannot create %OUTDIR% - check E: drive
        if "%NOPAUSE%"=="0" pause
        exit /b 1
    )
    echo   Created %OUTDIR%
) else (
    echo   Already exists
)

rem ---------- 2. build ----------
echo.
echo [2/4] Building...
where wails3 >nul 2>&1
if errorlevel 1 goto :manual_build

echo   Running: wails3 build
wails3 build
if errorlevel 1 (
    echo   wails3 build failed, falling back to manual build
    goto :manual_build
)
set "SRC=bin\%APPNAME%.exe"
goto :check_built

:manual_build
echo   Manual build (frontend + go)
pushd frontend
if exist node_modules (
    call npm run build
) else (
    echo   [WARN] frontend\node_modules missing, skip frontend build
)
popd

go build -tags production -trimpath -ldflags "-w -s -H windowsgui" -o "%APPNAME%.exe" .
if errorlevel 1 (
    echo   [ERROR] Go build failed
    if "%NOPAUSE%"=="0" pause
    exit /b 1
)
set "SRC=%APPNAME%.exe"

rem ---------- 3. verify artifact ----------
:check_built
echo.
echo [3/4] Verifying artifact...
if not exist "%SRC%" (
    echo   [ERROR] Not found: %SRC%
    echo   Existing exe files:
    dir /b *.exe 2>nul
    dir /b bin\*.exe 2>nul
    if "%NOPAUSE%"=="0" pause
    exit /b 1
)
echo   Found: %SRC%

rem ---------- 4. copy to output dir ----------
echo.
echo [4/4] Copying to %OUTDIR% ...
set "TMPF=%OUTDIR%\%APPNAME%.exe.tmp"
set "LOCKED=0"

rem stage to a temp file first, so a failed replace never leaves a broken exe
if exist "%TMPF%" del /f /q "%TMPF%" >nul 2>&1
copy /y "%SRC%" "%TMPF%" >nul
if errorlevel 1 (
    echo   [ERROR] Copy failed
    if "%NOPAUSE%"=="0" pause
    exit /b 1
)

rem atomic replace: rename temp over the real name
move /y "%TMPF%" "%OUTDIR%\%APPNAME%.exe" >nul
if errorlevel 1 set "LOCKED=1"

if "%LOCKED%"=="1" (
    echo   [WARN] %APPNAME%.exe is running and locked
    move /y "%TMPF%" "%OUTDIR%\%APPNAME%.new.exe" >nul
    if errorlevel 1 (
        echo   [ERROR] Replace failed
        if "%NOPAUSE%"=="0" pause
        exit /b 1
    )
    echo   Saved as %APPNAME%.new.exe instead
    echo   Close pc-migrate, then replace the old exe manually
)

echo.
echo ============================================
echo   Build complete
echo.
if "%LOCKED%"=="1" (
    for %%F in ("%OUTDIR%\%APPNAME%.new.exe") do (
        echo   File: %%~fF
        echo   Size: %%~zF bytes
    )
) else (
    for %%F in ("%OUTDIR%\%APPNAME%.exe") do (
        echo   File: %%~fF
        echo   Size: %%~zF bytes
    )
)
echo   Date: %date% %time%
echo ============================================
echo.

endlocal
if "%NOPAUSE%"=="0" pause
