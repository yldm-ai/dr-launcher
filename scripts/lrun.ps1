# One step: builds DR Launcher (scripts/build.ps1) and runs it, its log in this console.
# -SkipTests builds without nsgo check and nsgo test; remaining arguments go to the app.
[CmdletBinding()]
param(
    [switch]$SkipTests,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$AppArgs = @()
)

$ErrorActionPreference = 'Stop'

$projectRoot = Split-Path -Parent $PSScriptRoot
$buildScript = Join-Path $PSScriptRoot 'build.ps1'
. (Join-Path $PSScriptRoot 'common.ps1')

if (-not (Test-Path -LiteralPath $buildScript -PathType Leaf)) {
    throw "Build script not found: $buildScript"
}

& $buildScript -SkipTests:$SkipTests
if ($LASTEXITCODE) {
    throw "Build failed with exit code $LASTEXITCODE"
}

# DR Launcher runs once per user: a copy already running, such as nsgo dev's,
# would take this launch over, so it is stopped first.
Stop-BuiltApp $projectRoot -All

$executable = Get-BuiltApp $projectRoot (Get-NsgoTarget)
Write-Output "Running $executable (Quit from the tray menu, or Ctrl+C here)"
& $executable @AppArgs
exit $LASTEXITCODE
