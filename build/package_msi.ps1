param(
    [string]$InputBinary = (Join-Path $PSScriptRoot "bin\EQL-Log-Parser-Family"),
    [string]$OutputMsi = (Join-Path $PSScriptRoot "bin\EQL-Log-Parser-Family.msi"),
    [string]$ProductVersion = "0.1.0"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path -LiteralPath $InputBinary)) {
    throw "Input binary not found: $InputBinary"
}

$stagingRoot = Join-Path $PSScriptRoot "msi-staging"
$appStage = Join-Path $stagingRoot "app"
$cabStage = Join-Path $stagingRoot "cab"
$exeName = "EQL-Log-Parser.exe"
$stagedExe = Join-Path $appStage $exeName
$cabPath = Join-Path $cabStage "app.cab"
$ddfPath = Join-Path $stagingRoot "app.ddf"

Remove-Item -LiteralPath $stagingRoot -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Path $appStage, $cabStage | Out-Null
Copy-Item -LiteralPath $InputBinary -Destination $stagedExe -Force

$fileSize = (Get-Item -LiteralPath $stagedExe).Length
$productCode = [guid]::NewGuid().ToString("B").ToUpperInvariant()
$packageCode = [guid]::NewGuid().ToString("B").ToUpperInvariant()
$componentGuid = [guid]::NewGuid().ToString("B").ToUpperInvariant()
$upgradeCode = "{A9068274-85E9-49F9-8308-2C794C1B51AC}"

@"
.OPTION EXPLICIT
.Set CabinetNameTemplate=app.cab
.Set DiskDirectoryTemplate=$cabStage
.Set CompressionType=MSZIP
.Set Cabinet=on
.Set Compress=on
.Set InfFileName=nul
.Set RptFileName=nul
"$stagedExe" $exeName
"@ | Set-Content -LiteralPath $ddfPath -Encoding ASCII

& makecab.exe /F $ddfPath | Out-Null
if (-not (Test-Path -LiteralPath $cabPath)) {
    throw "Cabinet was not created: $cabPath"
}

Remove-Item -LiteralPath $OutputMsi -Force -ErrorAction SilentlyContinue

$installer = New-Object -ComObject WindowsInstaller.Installer
$database = $installer.GetType().InvokeMember(
    "OpenDatabase",
    "InvokeMethod",
    $null,
    $installer,
    @($OutputMsi, 4)
)

function Invoke-MsiSql {
    param(
        [Parameter(Mandatory = $true)][string]$Sql,
        [object]$Record = $null
    )

    $view = $database.GetType().InvokeMember("OpenView", "InvokeMethod", $null, $database, @($Sql))
    try {
        if ($null -eq $Record) {
            $view.GetType().InvokeMember("Execute", "InvokeMethod", $null, $view, @())
        } else {
            $view.GetType().InvokeMember("Execute", "InvokeMethod", $null, $view, @($Record))
        }
    } finally {
        $view.GetType().InvokeMember("Close", "InvokeMethod", $null, $view, @())
    }
}

function Add-Row {
    param([Parameter(Mandatory = $true)][string]$Sql)
    Invoke-MsiSql -Sql $Sql
}

Invoke-MsiSql "CREATE TABLE ``Property`` (``Property`` CHAR(72) NOT NULL LOCALIZABLE, ``Value`` LONGCHAR LOCALIZABLE PRIMARY KEY ``Property``)"
Invoke-MsiSql "CREATE TABLE ``Directory`` (``Directory`` CHAR(72) NOT NULL, ``Directory_Parent`` CHAR(72), ``DefaultDir`` CHAR(255) LOCALIZABLE PRIMARY KEY ``Directory``)"
Invoke-MsiSql "CREATE TABLE ``Component`` (``Component`` CHAR(72) NOT NULL, ``ComponentId`` CHAR(38), ``Directory_`` CHAR(72) NOT NULL, ``Attributes`` SHORT NOT NULL, ``Condition`` CHAR(255), ``KeyPath`` CHAR(72) PRIMARY KEY ``Component``)"
Invoke-MsiSql "CREATE TABLE ``Feature`` (``Feature`` CHAR(38) NOT NULL, ``Feature_Parent`` CHAR(38), ``Title`` CHAR(64) LOCALIZABLE, ``Description`` CHAR(255) LOCALIZABLE, ``Display`` SHORT, ``Level`` SHORT NOT NULL, ``Directory_`` CHAR(72), ``Attributes`` SHORT NOT NULL PRIMARY KEY ``Feature``)"
Invoke-MsiSql "CREATE TABLE ``FeatureComponents`` (``Feature_`` CHAR(38) NOT NULL, ``Component_`` CHAR(72) NOT NULL PRIMARY KEY ``Feature_``, ``Component_``)"
Invoke-MsiSql "CREATE TABLE ``File`` (``File`` CHAR(72) NOT NULL, ``Component_`` CHAR(72) NOT NULL, ``FileName`` CHAR(255) NOT NULL LOCALIZABLE, ``FileSize`` LONG NOT NULL, ``Version`` CHAR(72), ``Language`` CHAR(20), ``Attributes`` SHORT, ``Sequence`` SHORT NOT NULL PRIMARY KEY ``File``)"
Invoke-MsiSql "CREATE TABLE ``Media`` (``DiskId`` SHORT NOT NULL, ``LastSequence`` SHORT NOT NULL, ``DiskPrompt`` CHAR(64) LOCALIZABLE, ``Cabinet`` CHAR(255), ``VolumeLabel`` CHAR(32), ``Source`` CHAR(72) PRIMARY KEY ``DiskId``)"
Invoke-MsiSql "CREATE TABLE ``Shortcut`` (``Shortcut`` CHAR(72) NOT NULL, ``Directory_`` CHAR(72) NOT NULL, ``Name`` CHAR(128) NOT NULL LOCALIZABLE, ``Component_`` CHAR(72) NOT NULL, ``Target`` CHAR(72) NOT NULL, ``Arguments`` CHAR(255), ``Description`` CHAR(255) LOCALIZABLE, ``Hotkey`` SHORT, ``Icon_`` CHAR(72), ``IconIndex`` SHORT, ``ShowCmd`` SHORT, ``WkDir`` CHAR(72) PRIMARY KEY ``Shortcut``)"
Invoke-MsiSql "CREATE TABLE ``InstallExecuteSequence`` (``Action`` CHAR(72) NOT NULL, ``Condition`` CHAR(255), ``Sequence`` SHORT PRIMARY KEY ``Action``)"
Invoke-MsiSql "CREATE TABLE ``AdminExecuteSequence`` (``Action`` CHAR(72) NOT NULL, ``Condition`` CHAR(255), ``Sequence`` SHORT PRIMARY KEY ``Action``)"

Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('ProductCode', '$productCode')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('UpgradeCode', '$upgradeCode')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('ProductName', 'EQL Log Parser')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('ProductVersion', '$ProductVersion')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('Manufacturer', 'EQParser')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('ARPCONTACT', 'EQParser')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('ARPURLINFOABOUT', 'https://github.com/')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('MSIINSTALLPERUSER', '1')"
Add-Row "INSERT INTO ``Property`` (``Property``, ``Value``) VALUES ('ALLUSERS', '2')"

Add-Row "INSERT INTO ``Directory`` (``Directory``, ``Directory_Parent``, ``DefaultDir``) VALUES ('TARGETDIR', NULL, 'SourceDir')"
Add-Row "INSERT INTO ``Directory`` (``Directory``, ``Directory_Parent``, ``DefaultDir``) VALUES ('LocalAppDataFolder', 'TARGETDIR', '.')"
Add-Row "INSERT INTO ``Directory`` (``Directory``, ``Directory_Parent``, ``DefaultDir``) VALUES ('ProgramMenuFolder', 'TARGETDIR', '.')"
Add-Row "INSERT INTO ``Directory`` (``Directory``, ``Directory_Parent``, ``DefaultDir``) VALUES ('DesktopFolder', 'TARGETDIR', '.')"
Add-Row "INSERT INTO ``Directory`` (``Directory``, ``Directory_Parent``, ``DefaultDir``) VALUES ('INSTALLDIR', 'LocalAppDataFolder', 'EQLLOG~1|EQL Log Parser')"

Add-Row "INSERT INTO ``Component`` (``Component``, ``ComponentId``, ``Directory_``, ``Attributes``, ``Condition``, ``KeyPath``) VALUES ('MainExecutable', '$componentGuid', 'INSTALLDIR', 0, NULL, 'MainExe')"
Add-Row "INSERT INTO ``Feature`` (``Feature``, ``Feature_Parent``, ``Title``, ``Description``, ``Display``, ``Level``, ``Directory_``, ``Attributes``) VALUES ('DefaultFeature', NULL, 'EQL Log Parser', 'EQL Log Parser application', 1, 1, 'INSTALLDIR', 0)"
Add-Row "INSERT INTO ``FeatureComponents`` (``Feature_``, ``Component_``) VALUES ('DefaultFeature', 'MainExecutable')"
Add-Row "INSERT INTO ``File`` (``File``, ``Component_``, ``FileName``, ``FileSize``, ``Version``, ``Language``, ``Attributes``, ``Sequence``) VALUES ('MainExe', 'MainExecutable', 'EQLLOG~1.EXE|$exeName', $fileSize, NULL, NULL, 0, 1)"
Add-Row "INSERT INTO ``Media`` (``DiskId``, ``LastSequence``, ``DiskPrompt``, ``Cabinet``, ``VolumeLabel``, ``Source``) VALUES (1, 1, NULL, '#app.cab', NULL, NULL)"
Add-Row "INSERT INTO ``Shortcut`` (``Shortcut``, ``Directory_``, ``Name``, ``Component_``, ``Target``, ``Arguments``, ``Description``, ``Hotkey``, ``Icon_``, ``IconIndex``, ``ShowCmd``, ``WkDir``) VALUES ('StartMenuShortcut', 'ProgramMenuFolder', 'EQLLOG~1|EQL Log Parser', 'MainExecutable', '[#MainExe]', NULL, 'EQL Log Parser', NULL, NULL, NULL, 1, 'INSTALLDIR')"
Add-Row "INSERT INTO ``Shortcut`` (``Shortcut``, ``Directory_``, ``Name``, ``Component_``, ``Target``, ``Arguments``, ``Description``, ``Hotkey``, ``Icon_``, ``IconIndex``, ``ShowCmd``, ``WkDir``) VALUES ('DesktopShortcut', 'DesktopFolder', 'EQLLOG~1|EQL Log Parser', 'MainExecutable', '[#MainExe]', NULL, 'EQL Log Parser', NULL, NULL, NULL, 1, 'INSTALLDIR')"

$sequenceRows = @(
    @("CostInitialize", "", 800),
    @("FileCost", "", 900),
    @("CostFinalize", "", 1000),
    @("InstallValidate", "", 1400),
    @("InstallInitialize", "", 1500),
    @("ProcessComponents", "", 1600),
    @("InstallFiles", "", 4000),
    @("CreateShortcuts", "", 4500),
    @("RegisterUser", "", 6000),
    @("RegisterProduct", "", 6100),
    @("PublishFeatures", "", 6300),
    @("PublishProduct", "", 6400),
    @("InstallFinalize", "", 6600)
)
foreach ($row in $sequenceRows) {
	Add-Row "INSERT INTO ``InstallExecuteSequence`` (``Action``, ``Condition``, ``Sequence``) VALUES ('$($row[0])', '$($row[1])', $($row[2]))"
}

$adminSequenceRows = @(
	@("CostInitialize", "", 800),
	@("FileCost", "", 900),
	@("CostFinalize", "", 1000),
	@("InstallValidate", "", 1400),
	@("InstallInitialize", "", 1500),
	@("InstallFiles", "", 4000),
	@("InstallAdminPackage", "", 3900),
	@("InstallFinalize", "", 6600)
)
foreach ($row in $adminSequenceRows) {
	Add-Row "INSERT INTO ``AdminExecuteSequence`` (``Action``, ``Condition``, ``Sequence``) VALUES ('$($row[0])', '$($row[1])', $($row[2]))"
}

$streamRecord = $installer.GetType().InvokeMember("CreateRecord", "InvokeMethod", $null, $installer, @(2))
$streamRecord.StringData(1) = "app.cab"
$streamRecord.SetStream(2, $cabPath)
Invoke-MsiSql -Sql "INSERT INTO ``_Streams`` (``Name``, ``Data``) VALUES (?, ?)" -Record $streamRecord

$summary = $database.GetType().InvokeMember("SummaryInformation", "GetProperty", $null, $database, @(20))
$summary.Property(1) = 500
$summary.Property(2) = "Installation Database"
$summary.Property(3) = "EQL Log Parser"
$summary.Property(4) = "EQParser"
$summary.Property(7) = "Intel;1033"
$summary.Property(9) = $packageCode
$summary.Property(14) = 100
$summary.Persist()

$database.GetType().InvokeMember("Commit", "InvokeMethod", $null, $database, @())

Write-Host "Created MSI: $OutputMsi"
