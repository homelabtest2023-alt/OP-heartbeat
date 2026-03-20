# OP Heartbeat Agent (Go)

A lightweight heartbeat syslog client designed for IT/OT segmented networks.

## Features

- Static binary deployment (Go)
- External `config.yaml` with runtime reload
- Startup send + periodic heartbeat with jitter
- RFC5424 or RFC3164 message format
- UDP or TCP syslog transport
- Native Windows Service support (SCM)
- Built-in local GUI config page for operators

## Quick Start

1. Build:

```powershell
go mod tidy
go build -o .\bin\op-heartbeat.exe .\cmd\op-heartbeat
```

2. Run agent in console mode:

```powershell
.\bin\op-heartbeat.exe -run -config .\config.yaml
```

## GUI Config (Windows)

By default, launching the Windows EXE without arguments opens the local GUI settings page.

```powershell
.\bin\op-heartbeat-windows-amd64.exe
```

You can also start GUI explicitly:

```powershell
.\bin\op-heartbeat-windows-amd64.exe -gui -config .\config.yaml
```

Optional custom listen address:

```powershell
.\bin\op-heartbeat-windows-amd64.exe -gui -gui-addr 127.0.0.1:17891 -config .\config.yaml
```

GUI editable fields:

- `syslog_target`
- `protocol`
- `format`
- `heartbeat.interval_seconds`
- `heartbeat.message_content`

After saving, a running agent process will pick up changes automatically by `reload_seconds`.

## Config Notes

Template variables in `heartbeat.message_content`:

- `{hostname}`
- `{ip}`
- `{timestamp}` (RFC3339)
- `{unix}`

## Build Targets

Windows:

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -o .\bin\op-heartbeat-windows-amd64.exe .\cmd\op-heartbeat
```

Linux:

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"
go build -o .\bin\op-heartbeat-linux-amd64 .\cmd\op-heartbeat
```

## Service Deployment

Linux systemd template: `deploy/linux/op-heartbeat.service`

Windows native SCM installer: `deploy/windows/install-native-service.ps1`

Windows NSSM installer (optional fallback): `deploy/windows/install-service.ps1`

### Install Native Windows Service

```powershell
.\deploy\windows\install-native-service.ps1 -ServiceName OPHeartbeatAgent -InstallDir C:\OP_Heartbeat_Agent
```

### Windows Event Logs

Application logs are written to Event Viewer (Application) when running on Windows with service source name.

Location:

- Event Viewer -> Windows Logs -> Application
- Filter by Source: `OPHeartbeatAgent` (or your `-service-name` value)

Quick query:

```powershell
Get-WinEvent -FilterHashtable @{LogName='Application'; ProviderName='OPHeartbeatAgent'} |
  Select-Object -First 50 TimeCreated, Id, LevelDisplayName, Message
```

## ePO Rollout Checklist

- Fix install directory to `C:\OP_Heartbeat_Agent\`
- Record binary SHA256 for every release
- Apply ePO exclusion by process path and hash
- Open outbound UDP/TCP target port in host firewall policy

## Release Packages

Prebuilt Windows packages are available under `release/`:

- `release/windows-amd64`
- `release/windows-386`

Each package includes:

- `op-heartbeat.exe`
- `config.yaml`
- `start-agent.cmd`
- `open-gui.cmd`
- `stop-agent.cmd`
- `check-heartbeat.ps1`
