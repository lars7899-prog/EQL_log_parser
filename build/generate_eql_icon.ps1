Add-Type -AssemblyName System.Drawing

function New-EQLIconPng {
    param(
        [int]$Size,
        [string]$Path
    )

    $bitmap = New-Object System.Drawing.Bitmap $Size, $Size
    $graphics = [System.Drawing.Graphics]::FromImage($bitmap)
    $graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $graphics.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit

    $rect = New-Object System.Drawing.Rectangle 0, 0, $Size, $Size
    $textRect = New-Object System.Drawing.RectangleF 0, 0, $Size, $Size
    $background = New-Object System.Drawing.Drawing2D.LinearGradientBrush $rect, ([System.Drawing.Color]::FromArgb(255, 7, 18, 14)), ([System.Drawing.Color]::FromArgb(255, 17, 35, 24)), 45
    $graphics.FillRectangle($background, $rect)

    $pad = [Math]::Round($Size * 0.08)
    $inner = New-Object System.Drawing.Rectangle $pad, $pad, ($Size - ($pad * 2)), ($Size - ($pad * 2))
    $borderPen = New-Object System.Drawing.Pen ([System.Drawing.Color]::FromArgb(255, 171, 142, 78)), ([Math]::Max(3, [Math]::Round($Size * 0.018)))
    $graphics.DrawRectangle($borderPen, $inner)

    $glowPen = New-Object System.Drawing.Pen ([System.Drawing.Color]::FromArgb(110, 212, 184, 103)), ([Math]::Max(2, [Math]::Round($Size * 0.008)))
    $glowRect = New-Object System.Drawing.Rectangle ($pad + [Math]::Round($Size * 0.026)), ($pad + [Math]::Round($Size * 0.026)), ($Size - (($pad + [Math]::Round($Size * 0.026)) * 2)), ($Size - (($pad + [Math]::Round($Size * 0.026)) * 2))
    $graphics.DrawRectangle($glowPen, $glowRect)

    $fontSize = [Math]::Round($Size * 0.31)
    $font = New-Object System.Drawing.Font "Georgia", $fontSize, ([System.Drawing.FontStyle]::Bold), ([System.Drawing.GraphicsUnit]::Pixel)
    $format = New-Object System.Drawing.StringFormat
    $format.Alignment = [System.Drawing.StringAlignment]::Center
    $format.LineAlignment = [System.Drawing.StringAlignment]::Center
    $textBrush = New-Object System.Drawing.SolidBrush ([System.Drawing.Color]::FromArgb(255, 240, 224, 163))
    $shadowBrush = New-Object System.Drawing.SolidBrush ([System.Drawing.Color]::FromArgb(120, 0, 0, 0))
    $shadowRect = New-Object System.Drawing.RectangleF 0, ([Math]::Round($Size * 0.02)), $Size, $Size
    $graphics.DrawString("EQL", $font, $shadowBrush, $shadowRect, $format)
    $graphics.DrawString("EQL", $font, $textBrush, $textRect, $format)

    $bitmap.Save($Path, [System.Drawing.Imaging.ImageFormat]::Png)

    $graphics.Dispose()
    $bitmap.Dispose()
}

$root = Split-Path -Parent $PSScriptRoot
$appIcon = Join-Path $PSScriptRoot "appicon.png"
$windowsIcon = Join-Path $PSScriptRoot "windows\icon.ico"
$tempPng = Join-Path $env:TEMP "eql-log-parser-icon-256.png"

New-EQLIconPng -Size 1024 -Path $appIcon
New-EQLIconPng -Size 256 -Path $tempPng

$pngBytes = [System.IO.File]::ReadAllBytes($tempPng)
$stream = New-Object System.IO.FileStream $windowsIcon, ([System.IO.FileMode]::Create), ([System.IO.FileAccess]::Write)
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

Remove-Item -LiteralPath $tempPng -ErrorAction SilentlyContinue
