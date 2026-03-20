# Release Guide

This project now ships with prepared Windows release folders under `release/`.

## Available Packages

- `release/windows-amd64`
- `release/windows-386`

Each package includes:

- `op-heartbeat.exe`
- `config.yaml`
- `start-agent.cmd`
- `open-gui.cmd`
- `stop-agent.cmd`
- `check-heartbeat.ps1`

## Recommended Service Deployment

Install to `C:\OP_Heartbeat_Agent` and register the native Windows service:

```powershell
Set-Location D:\GitHub\logapp

$dst = "C:\OP_Heartbeat_Agent"
New-Item -ItemType Directory -Force -Path $dst | Out-Null

Copy-Item .\release\windows-amd64\op-heartbeat.exe "$dst\op-heartbeat-windows-amd64.exe" -Force
Copy-Item .\release\windows-amd64\config.yaml "$dst\config.yaml" -Force

.\deploy\windows\repair-eventlog-source.ps1 -ServiceName OPHeartbeatAgent
.\deploy\windows\install-native-service.ps1 -ServiceName OPHeartbeatAgent -InstallDir $dst -ExeName op-heartbeat-windows-amd64.exe
```

## Verify Runtime

Query Application event logs:

```powershell
Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='OPHeartbeatAgent'} |
  Select-Object -First 50 TimeCreated, Id, LevelDisplayName, Message
```

Check periodic heartbeat logs:

```powershell
powershell -ExecutionPolicy Bypass -File D:\GitHub\logapp\release\windows-amd64\check-heartbeat.ps1 -Minutes 5
```

## Default Runtime Settings

The packaged `config.yaml` is prepared for fixed-interval testing:

- `heartbeat.interval_seconds: 10`
- `heartbeat.jitter_percent: 0`

Adjust `syslog_target` before deploying to another machine.
