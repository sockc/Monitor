@echo off
setlocal
set "PS=%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe"
if "%~1"=="" (
 "%PS%" -NoProfile -ExecutionPolicy Bypass -File "%~dp0install-windows.ps1" -Action Manage
) else (
 "%PS%" -NoProfile -ExecutionPolicy Bypass -File "%~dp0install-windows.ps1" -Action %*
)
exit /b %errorlevel%
