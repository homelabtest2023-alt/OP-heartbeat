@echo off
cd /d %~dp0
op-heartbeat.exe -gui -config .\config.yaml
