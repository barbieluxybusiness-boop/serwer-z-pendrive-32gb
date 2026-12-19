param(
    [string]$SourceExe = (Join-Path $PSScriptRoot '..\..\dist\Serwer32GB.exe'),
    [string]$Signature = '',
    [string]$Verifier = (Join-Path $PSScriptRoot '..\..\dist\ReleaseTool.exe'),
    [string]$DriveRoot = 'D:\'
)

$ErrorActionPreference = 'Stop'

if (-not $Signature) {
    $Signature = "$SourceExe.sig"
}

if (-not (Test-Path $SourceExe)) {
    throw "Brakuje $SourceExe. Najpierw zbuduj release dla Windows."
}
if (-not (Test-Path $Signature)) {
    throw "Brakuje podpisu release: $Signature. Nie instaluję niepodpisanego pliku."
}
if (-not (Test-Path $Verifier)) {
    throw "Brakuje weryfikatora z przypiętym kluczem publicznym: $Verifier."
}

& $Verifier verify -binary $SourceExe -signature $Signature
if ($LASTEXITCODE -ne 0) {
    throw "Podpis release jest nieprawidłowy; plik nie został skopiowany."
}

$targetRoot = Join-Path $DriveRoot 'Serwer32GB'
$dataDir = Join-Path $targetRoot 'data'
$backupDir = Join-Path $targetRoot 'backups'

New-Item -ItemType Directory -Force -Path $dataDir, $backupDir | Out-Null
Copy-Item -Force $SourceExe (Join-Path $targetRoot 'Serwer32GB.exe')
Copy-Item -Force $Verifier (Join-Path $targetRoot 'ReleaseTool.exe')

$envFile = Join-Path $targetRoot 'serwer.env.cmd'
if (-not (Test-Path $envFile)) {
    @"
set "SERVER_ADDR=127.0.0.1:8080"
set "SERVER_DATA_DIR=%~dp0data"
set "SERVER_BACKUP_DIR=%~dp0backups"
"@ | Set-Content -Encoding ASCII $envFile
}

if (-not (Test-Path (Join-Path $targetRoot 'Start-ORTEKK-OS-SI.bat'))) {
    @"
@echo off
setlocal
cd /d "%~dp0"
set "SERVER_ADDR=127.0.0.1:8080"
set "SERVER_DATA_DIR=%~dp0data"
set "SERVER_BACKUP_DIR=%~dp0backups"
tasklist /FI "IMAGENAME eq Serwer32GB.exe" | find /I "Serwer32GB.exe" >nul
if errorlevel 1 start "ORTEKK OS SI" /D "%~dp0" "%~dp0Serwer32GB.exe"
for /L %%i in (1,1,20) do (
    curl.exe --silent --fail http://127.0.0.1:8080/health/live >nul 2>nul && goto ready
    timeout /t 1 /nobreak >nul
)
echo ORTEKK OS SI did not become ready. Check the server window.
pause
exit /b 1
:ready
start "" "http://127.0.0.1:8080"
echo ORTEKK OS SI is running locally. Keep the USB connected while it runs.
endlocal
"@ | Set-Content -Encoding ASCII (Join-Path $targetRoot 'Start-ORTEKK-OS-SI.bat')
}

Copy-Item -Force (Join-Path $PSScriptRoot 'ORTEKK.bat') (Join-Path $targetRoot 'ORTEKK.bat')

Write-Host "Przygotowano $targetRoot" -ForegroundColor Green
