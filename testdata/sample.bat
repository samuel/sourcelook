@echo off
rem Build every project in this directory.
setlocal enabledelayedexpansion
set COUNT=0
for /d %%D in (*) do (
    if exist "%%D\build.bat" (
        call "%%D\build.bat" || goto :failed
        set /a COUNT+=1
    )
)
echo Built !COUNT! projects.
exit /b 0

:failed
echo Failed with %ERRORLEVEL% 1>&2
exit /b 1
