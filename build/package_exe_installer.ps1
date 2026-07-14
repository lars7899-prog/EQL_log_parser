param(
    [string]$AppOutputName = "EQL-Log-Parser-Family",
    [string]$InstallerOutputName = "EQL-Log-Parser-Family-Setup.exe",
    [switch]$SkipAppBuild
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$binDir = Join-Path $PSScriptRoot "bin"
$appBinary = Join-Path $binDir $AppOutputName
$installerDir = Join-Path $PSScriptRoot "exe-installer"
$payloadDir = Join-Path $installerDir "payload"
$payloadAppDir = Join-Path $payloadDir "app"
$payloadDataDir = Join-Path $payloadDir "data"
$outputInstaller = Join-Path $binDir $InstallerOutputName

New-Item -ItemType Directory -Path $binDir -Force | Out-Null

if (-not $SkipAppBuild) {
    $env:GOCACHE = Join-Path $root ".cache\go-build"
    New-Item -ItemType Directory -Path $env:GOCACHE -Force | Out-Null
    Push-Location $root
    try {
        & wails build -nosyncgomod -platform windows/amd64 -webview2 embed -o $AppOutputName
        if ($LASTEXITCODE -ne 0) {
            throw "wails build failed with exit code $LASTEXITCODE"
        }
    } finally {
        Pop-Location
    }
}

if (-not (Test-Path -LiteralPath $appBinary)) {
    throw "Built app binary not found: $appBinary"
}

$entitiesSource = Join-Path $root "data\entities"
if (-not (Test-Path -LiteralPath $entitiesSource)) {
    throw "Classification seed directory not found: $entitiesSource"
}

Remove-Item -LiteralPath $payloadDir -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Path $payloadAppDir, $payloadDataDir -Force | Out-Null
Copy-Item -LiteralPath $appBinary -Destination (Join-Path $payloadAppDir "EQL-Log-Parser.exe") -Force
Copy-Item -LiteralPath $entitiesSource -Destination $payloadDataDir -Recurse -Force

$env:GOCACHE = Join-Path $root ".cache\go-build"
New-Item -ItemType Directory -Path $env:GOCACHE -Force | Out-Null
Push-Location $root
try {
    & go build -trimpath -ldflags "-s -w" -o $outputInstaller .\build\exe-installer
    if ($LASTEXITCODE -ne 0) {
        throw "installer build failed with exit code $LASTEXITCODE"
    }
} finally {
    Pop-Location
}

Write-Host "Created installer: $outputInstaller"
