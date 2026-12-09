# Makes a portable copy of the last build in out/DRLauncher, with the license texts
# THIRD_PARTY_NOTICES.md asks binary distributions to carry. Run scripts/build.ps1 first.
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
. (Join-Path $PSScriptRoot 'common.ps1')
$executable = Get-BuiltApp $projectRoot (Get-NsgoTarget)
$outputDirectory = Join-Path $projectRoot 'out/DRLauncher'
if (Test-Path -LiteralPath $outputDirectory) { Remove-Item -LiteralPath $outputDirectory -Recurse -Force }
New-Item -ItemType Directory -Force $outputDirectory | Out-Null
# The executable and the notices nsgo build writes for the Go modules it links.
Copy-Item -Path (Join-Path (Split-Path $executable) '*') -Destination $outputDirectory -Recurse
Copy-Item -LiteralPath (Join-Path $projectRoot 'licenses') -Destination $outputDirectory -Recurse
Copy-Item -LiteralPath "$projectRoot/LICENSE","$projectRoot/THIRD_PARTY_NOTICES.md","$projectRoot/README.md" -Destination $outputDirectory
Write-Output "Portable application: $outputDirectory"
