# Release Notes v1.0.0

## Highlights

- Windows GUI mode for editing `syslog_target`, `protocol`, `format`, heartbeat interval, and message content
- Native Windows service install and Event Viewer integration
- Fixed UDP periodic heartbeat delivery on Windows by using short-lived UDP connections per send
- Added packaged release folders for `windows-amd64` and `windows-386`
- Added helper scripts for start, GUI, stop, and heartbeat verification

## Included Artifacts

- `release/windows-amd64/op-heartbeat.exe`
- `release/windows-386/op-heartbeat.exe`
- `release/windows-amd64/config.yaml`
- `release/windows-386/config.yaml`

## Operational Notes

- Default packaged heartbeat interval is `10` seconds
- Default packaged jitter is `0`
- Event Viewer source is `OPHeartbeatAgent`
- Periodic heartbeat verification script: `check-heartbeat.ps1`
