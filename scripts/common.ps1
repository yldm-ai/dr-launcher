# Helpers the other scripts dot-source.

# Use-Go puts Go on PATH when only scoop's shims have it.
function Use-Go {
 if (Get-Command go -ErrorAction SilentlyContinue) { return }
 $shims = Join-Path $env:USERPROFILE 'scoop\shims'
 if (Test-Path -LiteralPath (Join-Path $shims 'go.exe')) { $env:Path = "$shims;$env:Path"; return }
 throw 'Go was not found; install it with: scoop install go'
}

# Get-NsgoTarget names nsgo's build target for this machine.
function Get-NsgoTarget {
 if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { return 'windows_arm64' }
 return 'windows_x64'
}

# Get-BuiltApp finds the executable nsgo build wrote for the target, the newest version first.
function Get-BuiltApp([string]$projectRoot, [string]$target) {
 $directory = Get-ChildItem -LiteralPath (Join-Path $projectRoot 'dist') -Directory -Filter "*-$target" -ErrorAction SilentlyContinue |
  Sort-Object LastWriteTime -Descending | Select-Object -First 1
 if (!$directory) { throw "No build for $target in dist/; run scripts/build.ps1" }
 $executable = Join-Path $directory.FullName 'DR Launcher.exe'
 if (!(Test-Path -LiteralPath $executable -PathType Leaf)) { throw "Executable not found after build: $executable" }
 return $executable
}

# Stop-BuiltApp stops copies of DR Launcher started from dist/, leaving others, such as nsgo dev's, alone.
# -All stops every copy: DR Launcher runs once per user, and a second launch only hands over to the
# copy already running and exits, so a new build runs only once the others are gone.
function Stop-BuiltApp([string]$projectRoot, [switch]$All) {
 $dist = [IO.Path]::GetFullPath((Join-Path $projectRoot 'dist')) + [IO.Path]::DirectorySeparatorChar
 Get-Process -Name 'DR Launcher' -ErrorAction SilentlyContinue |
  Where-Object { $All -or ($_.Path -and $_.Path.StartsWith($dist, [StringComparison]::OrdinalIgnoreCase)) } |
  ForEach-Object {
   Write-Output "Stopping the running DR Launcher ($($_.Id))"
   Stop-Process -Id $_.Id -Force
   $_.WaitForExit(5000) | Out-Null
  }
}
