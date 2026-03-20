@echo off
setlocal

taskkill /IM op-heartbeat.exe /F >nul 2>&1
if %errorlevel%==0 (
  echo Stopped op-heartbeat.exe
) else (
  echo op-heartbeat.exe is not running.
)

endlocal
