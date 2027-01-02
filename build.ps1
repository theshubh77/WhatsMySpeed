<#
.SYNOPSIS
    Builds WhatsMySpeed as a standalone, console-less Windows executable.
#>
param(
    [string]$Out = "WhatsMySpeed.exe"
)

$ErrorActionPreference = "Stop"
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
# Avoid Go 1.26+/1.27's 32 MiB static FIPS 140-3 DRBG jitter BSS buffer (golang/go#84078),
# which Windows commits as private memory on load and faults into working set during AV scans.
if (-not $env:GOFIPS140) {
    $env:GOFIPS140 = "v1.0.0"
}

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $defaultGoBin = "C:\Program Files\Go\bin"
    if (Test-Path "$defaultGoBin\go.exe") {
        $env:Path = "$defaultGoBin;$env:Path"
    }
}

$windres = Get-Command x86_64-w64-mingw32-windres -ErrorAction SilentlyContinue
if ($windres) {
    Push-Location "cmd\whatsmyspeed"
    try {
        & $windres.Source -O coff -F pe-x86-64 app.rc -o rsrc_windows_amd64.syso
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    } finally {
        Pop-Location
    }
} else {
    Write-Warning "x86_64-w64-mingw32-windres not found; reusing existing cmd\whatsmyspeed\rsrc_windows_amd64.syso."
}

Write-Host "Building $Out..."
go build -trimpath -ldflags="-s -w -H=windowsgui" -o $Out ./cmd/whatsmyspeed
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}

$item = Get-Item $Out
Write-Host ("Built {0} ({1:N2} MB)" -f $item.FullName, ($item.Length / 1MB))
