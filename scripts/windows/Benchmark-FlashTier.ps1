param(
    [ValidatePattern('^[A-Z]$')]
    [string]$DriveLetter = 'D',
    [ValidateRange(32, 4096)]
    [int]$RandomWrites = 256,
    [ValidateRange(0, 100000000)]
    [decimal]$DeviceCostPLN = 0,
    [ValidateRange(0, 100000)]
    [decimal]$ElectricityPLNPerKWh = 0,
    [ValidateRange(0, 100000)]
    [decimal]$MeasuredWatts = 0
)

$ErrorActionPreference = 'Stop'
$volume = Get-Volume -DriveLetter $DriveLetter
$logicalDisk = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='$DriveLetter`:'"
if (-not $volume -or -not $logicalDisk) {
    throw "Drive $DriveLetter`: is not available."
}
if ($logicalDisk.DriveType -ne 2) {
    throw "Drive $DriveLetter`: is not reported as removable; refusing to write benchmark data."
}

$benchmarkDir = Join-Path "$DriveLetter`:\" 'Serwer32GB\benchmarks'
New-Item -ItemType Directory -Force -Path $benchmarkDir | Out-Null
$stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssZ')
$testFile = Join-Path $benchmarkDir "flashbench-$stamp.tmp"
$reportFile = Join-Path $benchmarkDir "flashbench-$stamp.json"
$blockSize = 4096
$block = New-Object byte[] $blockSize
$random = [Random]::new(32)
$random.NextBytes($block)
$writeLatency = [Collections.Generic.List[double]]::new()
$readLatency = [Collections.Generic.List[double]]::new()
$stream = $null

try {
    $stream = [IO.FileStream]::new(
        $testFile,
        [IO.FileMode]::CreateNew,
        [IO.FileAccess]::ReadWrite,
        [IO.FileShare]::None,
        $blockSize,
        [IO.FileOptions]::WriteThrough
    )
    $stream.SetLength([long]$RandomWrites * $blockSize)
    $watch = [Diagnostics.Stopwatch]::StartNew()
    for ($i = 0; $i -lt $RandomWrites; $i++) {
        $offset = [long]($random.Next(0, $RandomWrites) * $blockSize)
        $operation = [Diagnostics.Stopwatch]::StartNew()
        [void]$stream.Seek($offset, [IO.SeekOrigin]::Begin)
        $stream.Write($block, 0, $block.Length)
        $stream.Flush($true)
        $operation.Stop()
        $writeLatency.Add($operation.Elapsed.TotalMilliseconds)
    }
    $durableWriteMs = $watch.Elapsed.TotalMilliseconds
    $durableBytes = [long]$RandomWrites * $blockSize

    $sequentialBuffer = New-Object byte[] (16MB)
    $random.NextBytes($sequentialBuffer)
    $stream.SetLength(0)
    $watch.Restart()
    $stream.Write($sequentialBuffer, 0, $sequentialBuffer.Length)
    $stream.Flush($true)
    $sequentialWriteMs = $watch.Elapsed.TotalMilliseconds

    $readBuffer = New-Object byte[] $blockSize
    $watch.Restart()
    for ($i = 0; $i -lt $RandomWrites; $i++) {
        $offset = [long]($random.Next(0, $sequentialBuffer.Length / $blockSize) * $blockSize)
        $operation = [Diagnostics.Stopwatch]::StartNew()
        [void]$stream.Seek($offset, [IO.SeekOrigin]::Begin)
        [void]$stream.Read($readBuffer, 0, $readBuffer.Length)
        $operation.Stop()
        $readLatency.Add($operation.Elapsed.TotalMilliseconds)
    }
    $cachedReadMs = $watch.Elapsed.TotalMilliseconds
    $stream.Dispose()
    $stream = $null

    $ramWatch = [Diagnostics.Stopwatch]::StartNew()
    for ($i = 0; $i -lt 100000; $i++) {
        $copy = [Buffer]::BlockCopy($block, 0, $readBuffer, 0, $blockSize)
    }
    $ramCopyMs = $ramWatch.Elapsed.TotalMilliseconds

    $sortedWrites = @($writeLatency | Sort-Object)
    $sortedReads = @($readLatency | Sort-Object)
    $p95Index = [math]::Min($RandomWrites - 1, [math]::Ceiling($RandomWrites * 0.95) - 1)
    $usableGiB = [double]$volume.Size / 1GB
    $costPerGiB = $null
    if ($DeviceCostPLN -gt 0 -and $usableGiB -gt 0) {
        $costPerGiB = [math]::Round([double]$DeviceCostPLN / $usableGiB, 4)
    }
    $annualEnergyCost = $null
    if ($MeasuredWatts -gt 0 -and $ElectricityPLNPerKWh -gt 0) {
        $annualEnergyCost = [math]::Round(([double]$MeasuredWatts / 1000) * 24 * 365 * [double]$ElectricityPLNPerKWh, 2)
    }
    $reportedDeviceCost = $null
    if ($DeviceCostPLN -gt 0) { $reportedDeviceCost = $DeviceCostPLN }
    $reportedWatts = $null
    if ($MeasuredWatts -gt 0) { $reportedWatts = $MeasuredWatts }
    $reportedElectricityRate = $null
    if ($ElectricityPLNPerKWh -gt 0) { $reportedElectricityRate = $ElectricityPLNPerKWh }
    $report = [ordered]@{
        timestamp_utc = [DateTime]::UtcNow.ToString('o')
        drive = "$DriveLetter`:"
        volume_label = $volume.FileSystemLabel
        filesystem = $volume.FileSystem
        capacity_bytes = [long]$volume.Size
        volume_free_bytes = [long]$volume.SizeRemaining
        benchmark_bytes_written = $durableBytes
        durable_4k_write_ops = $RandomWrites
        durable_4k_write_total_ms = [math]::Round($durableWriteMs, 3)
        durable_4k_write_iops = [math]::Round($RandomWrites / ($durableWriteMs / 1000), 2)
        durable_4k_write_p50_ms = [math]::Round($sortedWrites[[math]::Floor($RandomWrites * 0.50)], 3)
        durable_4k_write_p95_ms = [math]::Round($sortedWrites[$p95Index], 3)
        sequential_16m_write_ms = [math]::Round($sequentialWriteMs, 3)
        sequential_16m_write_mib_s = [math]::Round(16 / ($sequentialWriteMs / 1000), 2)
        cached_4k_read_ops = $RandomWrites
        cached_4k_read_total_ms = [math]::Round($cachedReadMs, 3)
        cached_4k_read_p50_ms = [math]::Round($sortedReads[[math]::Floor($RandomWrites * 0.50)], 3)
        cached_4k_read_p95_ms = [math]::Round($sortedReads[$p95Index], 3)
        ram_4k_copy_100k_total_ms = [math]::Round($ramCopyMs, 3)
        device_cost_pln = $reportedDeviceCost
        device_cost_pln_per_gib = $costPerGiB
        measured_power_watts = $reportedWatts
        electricity_pln_per_kwh = $reportedElectricityRate
        estimated_annual_energy_cost_pln = $annualEnergyCost
        note = 'Results are workload/device-specific; cached reads are not cold-media latency.'
    }
    $report | ConvertTo-Json -Depth 4 | Set-Content -Encoding UTF8 $reportFile
    $report | ConvertTo-Json -Depth 4
    Write-Host "Report: $reportFile"
}
finally {
    if ($stream) { $stream.Dispose() }
    if (Test-Path $testFile) { Remove-Item -Force $testFile }
}
