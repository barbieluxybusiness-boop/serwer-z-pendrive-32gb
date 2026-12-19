$ErrorActionPreference = 'Stop'

if (-not $env:SERVER_COORDINATOR) {
    throw 'Set SERVER_COORDINATOR to the controller HTTPS URL.'
}
if (-not $env:SERVER_NODE_ID) {
    throw 'Set SERVER_NODE_ID to a unique host ID.'
}
if (-not $env:SERVER_AGENT_TOKEN) {
    throw 'Set SERVER_AGENT_TOKEN to this node unique secret.'
}

$binary = 'D:\Serwer32GB\Serwer32GB.exe'
if (-not (Test-Path $binary)) {
    throw "Agent binary not found: $binary"
}

& $binary --agent
