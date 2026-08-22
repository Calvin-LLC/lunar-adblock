# Build the Windows binary into bin\ (works from any checkout path).
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error "Go is not installed or not on PATH. Install from https://go.dev/dl/"
}

$version = "dev"
$tag = git describe --tags --abbrev=0 2>$null
if ($LASTEXITCODE -eq 0 -and $tag) { $version = $tag }

New-Item -ItemType Directory -Force -Path (Join-Path $Root "bin") | Out-Null
$out = Join-Path $Root "bin\lunar-adblock.exe"
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags="-s -w -X main.version=$version" -o $out .\cmd\lunar-adblock
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host "Built $out (version $version)"
