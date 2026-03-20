@echo off
cd /d %~dp0
op-heartbeat.exe -run -config .\config.yaml
