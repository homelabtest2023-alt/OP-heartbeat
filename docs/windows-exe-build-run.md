# Windows EXE Build And Run

This guide applies to the workspace at `D:\GitHub\logapp`.

## Prerequisites

1. Go installed
2. PowerShell
3. A valid `config.yaml`

## Build

```powershell
Set-Location D:\GitHub\logapp
$env:GOCACHE = "D:\GitHub\logapp\.gocache"
$env:GOMODCACHE = "D:\GitHub\logapp\.gomodcache"

go mod tidy
New-Item -ItemType Directory -Force -Path .\bin | Out-Null

$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w" -o .\bin\op-heartbeat-windows-amd64.exe .\cmd\op-heartbeat
```

## Run Modes

Console agent:

```powershell
.\bin\op-heartbeat-windows-amd64.exe -run -config .\config.yaml
```

GUI config page:

```powershell
.\bin\op-heartbeat-windows-amd64.exe -gui -config .\config.yaml
```

## Install As Windows Service

```powershell
Set-Location D:\GitHub\logapp
$dst = "C:\OP_Heartbeat_Agent"
New-Item -ItemType Directory -Force -Path $dst | Out-Null
Copy-Item .\release\windows-amd64\op-heartbeat.exe "$dst\op-heartbeat-windows-amd64.exe" -Force
Copy-Item .\release\windows-amd64\config.yaml "$dst\config.yaml" -Force

.\deploy\windows\repair-eventlog-source.ps1 -ServiceName OPHeartbeatAgent
.\deploy\windows\install-native-service.ps1 -ServiceName OPHeartbeatAgent -InstallDir $dst -ExeName op-heartbeat-windows-amd64.exe
```

## Verify Logs

```powershell
Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='OPHeartbeatAgent'} |
  Select-Object -First 50 TimeCreated, Id, LevelDisplayName, Message
```

## Verify Periodic Heartbeats

```powershell
powershell -ExecutionPolicy Bypass -File D:\GitHub\logapp\release\windows-amd64\check-heartbeat.ps1 -Minutes 5
```
