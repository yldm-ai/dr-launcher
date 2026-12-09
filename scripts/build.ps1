# Checks, tests and builds DR Launcher for this machine into dist/.
# -SkipTests skips nsgo check and nsgo test; -Run starts the built app.
param([switch]$SkipTests, [switch]$Run)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
. (Join-Path $PSScriptRoot 'common.ps1')
Use-Go
$target = Get-NsgoTarget
Push-Location $projectRoot
try {
 if (!$SkipTests) {
  go tool nsgo check
  if ($LASTEXITCODE) { throw 'Check failed' }
  go tool nsgo test
  if ($LASTEXITCODE) { throw 'Tests failed' }
 }
 # A copy started from dist/ holds its executable open; stop it so the build can replace it.
 Stop-BuiltApp $projectRoot
 go tool nsgo build -target $target -installers=false
 if ($LASTEXITCODE) { throw 'Build failed' }
} finally { Pop-Location }
$executable = Get-BuiltApp $projectRoot $target
Write-Output "Built: $executable"
if ($Run) { Stop-BuiltApp $projectRoot -All; Start-Process -FilePath $executable -WorkingDirectory (Split-Path $executable) }
