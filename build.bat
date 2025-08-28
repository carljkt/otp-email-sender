@echo off
echo Building OTPSender for Windows...

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

REM
go build -ldflags="-s -w" -o dist/OTPSender.exe

if %ERRORLEVEL% == 0 (
    echo Build successful! OTPSender.exe created.
    dir dist\\OTPSender.exe
) else (
    echo Build failed!
)

pause
