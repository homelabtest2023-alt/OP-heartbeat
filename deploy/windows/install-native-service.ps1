param(
  [string]$ServiceName = "OPHeartbeatAgent",
  [string]$DisplayName = "OP Heartbeat Agent",
  [string]$InstallDir = "C:\OP_Heartbeat_Agent",
  [string]$ExeName = "op-heartbeat.exe",
  [string]$ConfigName = "config.yaml",
  [switch]$StartNow = $true
)

$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = New-Object Security.Principal.WindowsPrincipal($identity)
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
  throw "Run this script in an elevated PowerShell session."
}

if (Get-Service -Name $ServiceName -ErrorAction SilentlyContinue) {
  throw "Service already exists: $ServiceName"
}

$exe = Join-Path $InstallDir $ExeName
$config = Join-Path $InstallDir $ConfigName

if (-not (Test-Path $exe)) {
  throw "binary not found: $exe"
}
if (-not (Test-Path $config)) {
  throw "config not found: $config"
}

$eventKey = "HKLM:\SYSTEM\CurrentControlSet\Services\EventLog\Application\$ServiceName"
if (-not [System.Diagnostics.EventLog]::SourceExists($ServiceName)) {
  New-EventLog -LogName Application -Source $ServiceName
  Write-Host "Registered Event Log source in Application: $ServiceName"
}

# Ensure source points to a message resource that supports EventCreate message IDs (1..1000).
New-ItemProperty -Path $eventKey -Name CustomSource -PropertyType DWord -Value 1 -Force | Out-Null
New-ItemProperty -Path $eventKey -Name EventMessageFile -PropertyType ExpandString -Value "%SystemRoot%\System32\EventCreate.exe" -Force | Out-Null
New-ItemProperty -Path $eventKey -Name TypesSupported -PropertyType DWord -Value 7 -Force | Out-Null
Write-Host "Configured Event Log message resource for source: $ServiceName"

$arguments = "-service-name `"$ServiceName`" -config `"$config`""
$binPath = "`"$exe`" $arguments"

sc.exe create $ServiceName binPath= $binPath start= auto DisplayName= $DisplayName | Out-Host
sc.exe failure $ServiceName reset= 86400 actions= restart/5000/restart/5000/restart/5000 | Out-Host

if ($StartNow) {
  sc.exe start $ServiceName | Out-Host
}

Write-Host "Native Windows service installed: $ServiceName"

