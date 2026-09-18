@echo off
setlocal
cd /d "%~dp0\.."

rem ============================================
rem  pc-migrate build script
rem  Kill running pc-migrate.exe, then
rem    wails build (frontend + bindings + Go)
rem  and copy exe to E:\application\我的工具箱
rem
rem  Usage:
rem    script\build.bat       build and copy, pause at end
rem    script\build.bat -y    build and copy, no pause (for scripts)
rem ============================================

set "OUTDIR=E:\application\我的工具箱"
set "APPNAME=pc-migrate"
set "SRC="
set "NOPAUSE=0"
if /i "%1"=="-y" set "NOPAUSE=1"

echo.
echo ============================================
echo   pc-migrate Build
echo   Output: %OUTDIR%
echo ============================================
echo.

rem ---------- 0. kill running process ----------
echo [0/5] Checking running process...
tasklist /fi "imagename eq %APPNAME%.exe" /fo csv 2>nul | find /i "%APPNAME%.exe" >nul
if not errorlevel 1 (
    echo   Found %APPNAME%.exe running, killing...
    taskkill /f /im "%APPNAME%.exe" >nul 2>&1
    rem give the OS a moment to release the file handle
    ping -n 3 127.0.0.1 >nul
    tasklist /fi "imagename eq %APPNAME%.exe" /fo csv 2>nul | find /i "%APPNAME%.exe" >nul
    if not errorlevel 1 (
        echo   Still running, kill again...
        taskkill /f /im "%APPNAME%.exe" >nul 2>&1
        ping -n 3 127.0.0.1 >nul
    )
    echo   Done
) else (
    echo   Not running
)

rem ---------- 1. prepare output dir ----------
echo.
echo [1/5] Checking output directory...
if not exist "%OUTDIR%" (
    mkdir "%OUTDIR%" 2>nul
    if errorlevel 1 (
        echo   [ERROR] Cannot create %OUTDIR%
        if "%NOPAUSE%"=="0" pause
        exit /b 1
    )
    echo   Created %OUTDIR%
) else (
    echo   Already exists
)

rem ---------- 2. build ----------
echo.
echo [2/5] Building...
where wails >nul 2>&1
if errorlevel 1 goto :manual_build

echo   Running: wails build
wails build -clean
if errorlevel 1 (
    echo   wails build failed, falling back to manual build
    goto :manual_build
)
set "SRC=build\bin\%APPNAME%.exe"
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

go build -tags desktop,production -ldflags "-H windowsgui" -o "%APPNAME%.exe" .
if errorlevel 1 (
    echo   [ERROR] Go build failed
    if "%NOPAUSE%"=="0" pause
    exit /b 1
)
set "SRC=%APPNAME%.exe"

rem ---------- 3. verify artifact ----------
:check_built
echo.
echo [3/5] Verifying artifact...
if not exist "%SRC%" (
    echo   [ERROR] Not found: %SRC%
    echo   Existing exe files:
    dir /b *.exe 2>nul
    dir /b build\bin\*.exe 2>nul
    if "%NOPAUSE%"=="0" pause
    exit /b 1
)
echo   Found: %SRC%

rem ---------- 4. copy to output dir ----------
echo.
echo [4/5] Copying to %OUTDIR% ...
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

rem ---------- 5. done ----------
echo.
echo [5/5] Done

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