param(
  [string]$ServiceName = "OPHeartbeatAgent"
)

$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = New-Object Security.Principal.WindowsPrincipal($identity)
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
  throw "Run this script in an elevated PowerShell session."
}

$eventKey = "HKLM:\SYSTEM\CurrentControlSet\Services\EventLog\Application\$ServiceName"

if (-not [System.Diagnostics.EventLog]::SourceExists($ServiceName)) {
  New-EventLog -LogName Application -Source $ServiceName
  Write-Host "Created Event Log source: $ServiceName"
}

New-ItemProperty -Path $eventKey -Name CustomSource -PropertyType DWord -Value 1 -Force | Out-Null
New-ItemProperty -Path $eventKey -Name EventMessageFile -PropertyType ExpandString -Value "%SystemRoot%\System32\EventCreate.exe" -Force | Out-Null
New-ItemProperty -Path $eventKey -Name TypesSupported -PropertyType DWord -Value 7 -Force | Out-Null

Write-Host "Event Log source repaired: $ServiceName"
Write-Host "Please restart service to apply: sc.exe stop $ServiceName ; sc.exe start $ServiceName"
