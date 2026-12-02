@echo off
chcp 65001 >nul
"%~dp0edinim.exe" acquire -pause %*
set "RC=%errorlevel%"
if not "%RC%"=="0" (
  echo.
  echo Islem hata koduyla kapandi: %RC%
  pause
)
exit /b %RC%
