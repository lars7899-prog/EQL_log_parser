param(
    [Parameter(Mandatory = $true)]
    [string]$SourceImage
)

Add-Type -AssemblyName System.Drawing

function New-BitmapCanvas {
    param([int]$Width, [int]$Height)
    $bitmap = New-Object System.Drawing.Bitmap $Width, $Height
    $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
    $graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::HighQuality
    $graphics.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
    $graphics.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
    return @($bitmap, $graphics)
}

function Save-ResizedCrop {
    param(
        [System.Drawing.Bitmap]$Source,
        [System.Drawing.Rectangle]$Crop,
        [int]$Width,
        [int]$Height,
        [string]$Path
    )
    $canvas = New-BitmapCanvas -Width $Width -Height $Height
    $bitmap = $canvas[0]
    $graphics = $canvas[1]
    $dest = New-Object System.Drawing.Rectangle 0, 0, $Width, $Height
    $graphics.DrawImage($Source, $dest, $Crop, [System.Drawing.GraphicsUnit]::Pixel)
    $bitmap.Save($Path, [System.Drawing.Imaging.ImageFormat]::Png)
    $graphics.Dispose()
    $bitmap.Dispose()
}

function Save-PngAsIco {
    param(
        [string]$PngPath,
        [string]$IcoPath
    )
    $pngBytes = [System.IO.File]::ReadAllBytes($PngPath)
    $stream = New-Object System.IO.FileStream $IcoPath, ([System.IO.FileMode]::Create), ([System.IO.FileAccess]::Write)
    $writer = New-Object System.IO.BinaryWriter $stream
    $writer.Write([UInt16]0)
    $writer.Write([UInt16]1)
    $writer.Write([UInt16]1)
    $writer.Write([byte]0)
    $writer.Write([byte]0)
    $writer.Write([byte]0)
    $writer.Write([byte]0)
    $writer.Write([UInt16]1)
    $writer.Write([UInt16]32)
    $writer.Write([UInt32]$pngBytes.Length)
    $writer.Write([UInt32]22)
    $writer.Write($pngBytes)
    $writer.Close()
    $stream.Close()
}

if (-not (Test-Path -LiteralPath $SourceImage)) {
    throw "Source image not found: $SourceImage"
}

$buildDir = $PSScriptRoot
$root = Split-Path -Parent $buildDir
$frontendImageDir = Join-Path $root "frontend\src\assets\images"
New-Item -ItemType Directory -Force -Path $frontendImageDir | Out-Null

$source = [System.Drawing.Image]::FromFile($SourceImage)
$bitmap = New-Object System.Drawing.Bitmap $source

# Square crop centered on the large EQ and shield, which remains legible at icon sizes.
$iconCrop = New-Object System.Drawing.Rectangle 340, 390, 650, 650
$appIcon = Join-Path $buildDir "appicon.png"
$iconPng = Join-Path $env:TEMP "eql-log-parser-source-icon-256.png"
$windowsIcon = Join-Path $buildDir "windows\icon.ico"
Save-ResizedCrop -Source $bitmap -Crop $iconCrop -Width 1024 -Height 1024 -Path $appIcon
Save-ResizedCrop -Source $bitmap -Crop $iconCrop -Width 256 -Height 256 -Path $iconPng
Save-PngAsIco -PngPath $iconPng -IcoPath $windowsIcon

# Sidebar logo keeps the full composition, but crops away a little empty edge.
$sidebarCrop = New-Object System.Drawing.Rectangle 20, 20, 1210, 1210
$sidebarLogo = Join-Path $frontendImageDir "eql-log-parser-logo.png"
Save-ResizedCrop -Source $bitmap -Crop $sidebarCrop -Width 512 -Height 512 -Path $sidebarLogo

Remove-Item -LiteralPath $iconPng -ErrorAction SilentlyContinue
$bitmap.Dispose()
$source.Dispose()
