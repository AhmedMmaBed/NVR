# Build Onz View for Windows x64. Run from the repository root in PowerShell.
# Requires: Go (version in go.mod), internet access to proxy.golang.org once.
#   -Version 1.2.3   stamps the exe properties and the in-app version (default: dev build 0.0.0)
param([string]$Version = "")
$ErrorActionPreference = "Stop"
if ($Version -and $Version -notmatch '^\d+\.\d+\.\d+$') { throw "Version must look like 1.2.3 (got '$Version')" }
$fileVer = if ($Version) { $Version } else { "0.0.0" }
$appVer  = if ($Version) { $Version } else { "dev" }
$out = "dist\OnzView"
New-Item -ItemType Directory -Force $out | Out-Null

# 1) Embed the application manifest (Common Controls v6 is mandatory for walk,
#    DPI awareness) and version info into a .syso picked up by `go build`.
go install github.com/tc-hib/go-winres@v0.3.3
# The version is written into a temporary copy of winres.json.
$res = Get-Content build\windows\winres\winres.json -Raw
$res = $res -replace '0\.1\.0\.0', "$fileVer.0" -replace '"0\.1\.0"', "`"$fileVer`""
# next to winres.json: the icon path in it (app.ico) is relative to the file
$resTmp = Join-Path (Resolve-Path build\windows\winres) "winres-build-$PID.json"
[IO.File]::WriteAllText($resTmp, $res, (New-Object Text.UTF8Encoding($false)))  # no BOM: Windows PowerShell 5 adds one, JSON parsers reject it
Push-Location cmd\viewer
& "$(go env GOPATH)\bin\go-winres.exe" make --in $resTmp --arch amd64
Remove-Item $resTmp -ErrorAction SilentlyContinue
if ($LASTEXITCODE -ne 0 -or -not (Test-Path rsrc_windows_amd64.syso)) { Pop-Location; throw "go-winres failed: manifest not embedded (the UI cannot start without it)" }
Pop-Location

# 2) Build (pure Go, no cgo: SQLite = modernc.org/sqlite, libmpv loaded at runtime).
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
# Build to a temp file, check, then replace: a running/locked exe or a failed
# build must never leave a half-written binary ("This app can't run on your PC").
function Build-Exe($name, $pkg, $flags) {
  $tmp = "$out\$name.new"
  Remove-Item $tmp -ErrorAction SilentlyContinue
  go build -trimpath @flags -o $tmp $pkg
  if ($LASTEXITCODE -ne 0 -or -not (Test-Path $tmp) -or (Get-Item $tmp).Length -lt 100000) { throw "build of $name failed" }
  try { Move-Item -Force $tmp "$out\$name" -ErrorAction Stop }
  catch { throw "$name is in use (still running?). Close it and run build again." }
  Write-Host "built $name"
}
$verFlag = "-X github.com/ammarnabileg/nvr/internal/buildinfo.Version=$appVer"
Build-Exe "OnzView.exe" ".\cmd\viewer" @("-ldflags", "-H windowsgui -s -w $verFlag")
Build-Exe "nvrprobe.exe" ".\cmd\nvrprobe" @("-ldflags", $verFlag)
# Same app with a console window: shows panics/errors directly (diagnostics only).
Build-Exe "OnzView-debug.exe" ".\cmd\viewer" @("-ldflags", $verFlag)

# 3) Native video engine: copy libmpv-2.dll (x64) next to the exe.
#    Source: https://mpv.io/installation/ -> Windows builds (e.g. shinchiro
#    "mpv-dev-x86_64-*.7z" which contains libmpv-2.dll). Put it in build\windows\native\.
$dll = "build\windows\native\libmpv-2.dll"
if (Test-Path $dll) { Copy-Item $dll $out } else { Write-Warning "libmpv-2.dll missing: app will start, video disabled" }
Write-Host "Output: $out (version $appVer)"
