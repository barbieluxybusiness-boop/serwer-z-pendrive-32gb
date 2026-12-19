$ErrorActionPreference = 'Stop'

Write-Host "Serwer 32 GB - diagnostyka dysku D:" -ForegroundColor Cyan

try {
    $drive = Get-Volume -DriveLetter D
} catch {
    throw "Dysk D: nie jest obecnie widoczny przez Windows."
}

$device = Get-CimInstance Win32_LogicalDisk -Filter "DeviceID='D:'"
[PSCustomObject]@{
    Drive = 'D:'
    FileSystem = $drive.FileSystem
    Label = $drive.FileSystemLabel
    Health = $drive.HealthStatus
    SizeGB = [math]::Round($device.Size / 1GB, 2)
    FreeGB = [math]::Round($device.FreeSpace / 1GB, 2)
    UsedPercent = [math]::Round((($device.Size - $device.FreeSpace) / $device.Size) * 100, 1)
    DriveType = $device.DriveType
} | Format-List
