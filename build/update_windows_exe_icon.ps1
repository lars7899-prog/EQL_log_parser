param(
    [Parameter(Mandatory = $true)]
    [string]$ExePath,

    [string]$IconPath = "$PSScriptRoot\windows\icon.ico"
)

Add-Type @"
using System;
using System.Runtime.InteropServices;

public static class WinResource {
    [DllImport("kernel32.dll", SetLastError=true, CharSet=CharSet.Unicode)]
    public static extern IntPtr BeginUpdateResource(string pFileName, bool bDeleteExistingResources);

    [DllImport("kernel32.dll", SetLastError=true)]
    public static extern bool UpdateResource(IntPtr hUpdate, IntPtr lpType, IntPtr lpName, ushort wLanguage, byte[] lpData, uint cbData);

    [DllImport("kernel32.dll", SetLastError=true)]
    public static extern bool EndUpdateResource(IntPtr hUpdate, bool fDiscard);
}
"@

function Read-UInt16LE {
    param([byte[]]$Bytes, [int]$Offset)
    return [BitConverter]::ToUInt16($Bytes, $Offset)
}

function Read-UInt32LE {
    param([byte[]]$Bytes, [int]$Offset)
    return [BitConverter]::ToUInt32($Bytes, $Offset)
}

if (-not (Test-Path -LiteralPath $ExePath)) {
    throw "Executable not found: $ExePath"
}
if (-not (Test-Path -LiteralPath $IconPath)) {
    throw "Icon not found: $IconPath"
}

$iconBytes = [System.IO.File]::ReadAllBytes($IconPath)
$reserved = Read-UInt16LE $iconBytes 0
$type = Read-UInt16LE $iconBytes 2
$count = Read-UInt16LE $iconBytes 4
if ($reserved -ne 0 -or $type -ne 1 -or $count -lt 1) {
    throw "Unsupported ICO format: $IconPath"
}

$groupStream = New-Object System.IO.MemoryStream
$groupWriter = New-Object System.IO.BinaryWriter $groupStream
$groupWriter.Write([UInt16]0)
$groupWriter.Write([UInt16]1)
$groupWriter.Write([UInt16]$count)

$images = @()
for ($i = 0; $i -lt $count; $i++) {
    $entryOffset = 6 + ($i * 16)
    $width = $iconBytes[$entryOffset]
    $height = $iconBytes[$entryOffset + 1]
    $colorCount = $iconBytes[$entryOffset + 2]
    $reservedByte = $iconBytes[$entryOffset + 3]
    $planes = Read-UInt16LE $iconBytes ($entryOffset + 4)
    $bitCount = Read-UInt16LE $iconBytes ($entryOffset + 6)
    $bytesInRes = Read-UInt32LE $iconBytes ($entryOffset + 8)
    $imageOffset = Read-UInt32LE $iconBytes ($entryOffset + 12)
    $resourceID = $i + 1

    $image = New-Object byte[] $bytesInRes
    [Array]::Copy($iconBytes, $imageOffset, $image, 0, $bytesInRes)
    $images += [PSCustomObject]@{ ID = $resourceID; Bytes = $image }

    $groupWriter.Write([byte]$width)
    $groupWriter.Write([byte]$height)
    $groupWriter.Write([byte]$colorCount)
    $groupWriter.Write([byte]$reservedByte)
    $groupWriter.Write([UInt16]$planes)
    $groupWriter.Write([UInt16]$bitCount)
    $groupWriter.Write([UInt32]$bytesInRes)
    $groupWriter.Write([UInt16]$resourceID)
}
$groupWriter.Flush()
$groupBytes = $groupStream.ToArray()
$groupWriter.Close()
$groupStream.Close()

$handle = [WinResource]::BeginUpdateResource($ExePath, $false)
if ($handle -eq [IntPtr]::Zero) {
    throw "BeginUpdateResource failed. The executable may be running or locked. Win32 error: $([Runtime.InteropServices.Marshal]::GetLastWin32Error())"
}

$discard = $true
try {
    foreach ($image in $images) {
        $ok = [WinResource]::UpdateResource($handle, [IntPtr]3, [IntPtr]$image.ID, 0, $image.Bytes, [uint32]$image.Bytes.Length)
        if (-not $ok) {
            throw "UpdateResource RT_ICON failed. Win32 error: $([Runtime.InteropServices.Marshal]::GetLastWin32Error())"
        }
    }
    $ok = [WinResource]::UpdateResource($handle, [IntPtr]14, [IntPtr]1, 0, $groupBytes, [uint32]$groupBytes.Length)
    if (-not $ok) {
        throw "UpdateResource RT_GROUP_ICON failed. Win32 error: $([Runtime.InteropServices.Marshal]::GetLastWin32Error())"
    }
    $discard = $false
}
finally {
    $ended = [WinResource]::EndUpdateResource($handle, $discard)
    if (-not $ended) {
        throw "EndUpdateResource failed. Win32 error: $([Runtime.InteropServices.Marshal]::GetLastWin32Error())"
    }
}

Write-Output "Updated icon resource: $ExePath"
