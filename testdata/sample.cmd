@echo off
:: Start the program next to this script.
if "%~1"=="" (
    echo Usage: %~n0 FILE
    exit /b 1
)
"%~dp0sample.exe" %*
