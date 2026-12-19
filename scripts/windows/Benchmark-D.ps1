$ErrorActionPreference = 'Stop'

$url = 'http://127.0.0.1:8080'
$testFile = 'D:\Serwer32GB\.benchmark.tmp'

Write-Host 'Serwer 32 GB - benchmark Windows/D:' -ForegroundColor Cyan
$stopwatch = [Diagnostics.Stopwatch]::StartNew()
for ($i = 0; $i -lt 100; $i++) {
    Invoke-WebRequest -UseBasicParsing -TimeoutSec 3 "$url/health/live" | Out-Null
}
$stopwatch.Stop()
Write-Host ("Srednia latency HTTP: {0:N3} ms" -f ($stopwatch.ElapsedMilliseconds / 100.0))

$payload = New-Object byte[] (16MB)
$writeWatch = [Diagnostics.Stopwatch]::StartNew()
[IO.File]::WriteAllBytes($testFile, $payload)
$stream = [IO.File]::Open($testFile, [IO.FileMode]::Open, [IO.FileAccess]::ReadWrite, [IO.FileShare]::None)
$stream.Flush($true)
$stream.Dispose()
$writeWatch.Stop()
Write-Host ("Zapis 16 MB: {0:N1} ms" -f $writeWatch.ElapsedMilliseconds)
Remove-Item -Force $testFile
