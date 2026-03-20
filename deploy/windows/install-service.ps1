param(
  [Parameter(Mandatory=$true)]
  [string]$NssmPath,

  [string]$ServiceName = "OPHeartbeatAgent",
  [string]$InstallDir = "C:\OP_Heartbeat_Agent"
)

$exe = Join-Path $InstallDir "op-heartbeat.exe"
$config = Join-Path $InstallDir "config.yaml"

if (-not (Test-Path $NssmPath)) {
  throw "nssm.exe not found: $NssmPath"
}

if (-not (Test-Path $exe)) {
  throw "binary not found: $exe"
}

& $NssmPath install $ServiceName $exe "-config $config"
& $NssmPath set $ServiceName AppDirectory $InstallDir
& $NssmPath set $ServiceName Start SERVICE_AUTO_START
& $NssmPath set $ServiceName AppExit Default Restart
& $NssmPath set $ServiceName AppRestartDelay 5000
& $NssmPath start $ServiceName

Write-Host "Service installed and started: $ServiceName"
