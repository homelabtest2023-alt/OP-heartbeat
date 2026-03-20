param(
  [int]$Minutes = 10,
  [string]$Provider = "OPHeartbeatAgent"
)

$start = (Get-Date).AddMinutes(-1 * [Math]::Abs($Minutes))
$events = Get-WinEvent -FilterHashtable @{ LogName = 'Application'; ProviderName = $Provider; StartTime = $start } -ErrorAction SilentlyContinue

$hits = $events | Where-Object { $_.Message -like '*heartbeat sent:*' }
"periodic_sent_count=$($hits.Count)"
$hits | Select-Object -First 20 TimeCreated, Id, LevelDisplayName, Message
