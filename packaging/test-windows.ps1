# Run only in a disposable Windows user profile. Never touch an existing install.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string] $Installer,
    [ValidatePattern('^[0-9a-fA-F]{40}$')][string] $Thumbprint,
    [string] $UpgradeFrom,
    [switch] $AllowUnsignedTest
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
if ($AllowUnsignedTest -and $Thumbprint) { throw 'Choose only one signature policy.' }
if (!$AllowUnsignedTest -and !$Thumbprint) { throw 'Expected signer thumbprint required.' }
$setup = (Resolve-Path -LiteralPath $Installer).Path
$dir = Join-Path $env:LOCALAPPDATA 'Programs\ArrozTex'
$app = Join-Path $dir 'ArrozTex.exe'
$uninstall = Join-Path $dir 'Desinstalar.exe'
$reg = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\ArrozTex'
$link = Join-Path ([Environment]::GetFolderPath('Programs')) 'ArrozTex.lnk'
foreach ($path in @($dir,$reg,$link,'HKCU:\Software\ArrozTex',(Join-Path $env:LOCALAPPDATA 'ArrozTex'))) {
    if (Test-Path -LiteralPath $path) { throw 'Use a clean, disposable user profile.' }
}
function Confirm-ReleaseFile([string] $File) {
    if (!(Test-Path -LiteralPath $File -PathType Leaf)) { throw "Missing file $File" }
    $sig = Get-AuthenticodeSignature -LiteralPath $File
    if ($AllowUnsignedTest) {
        if ($sig.Status -ne 'NotSigned') { throw "Unexpected signature status for $File" }
        return
    }
    if ($sig.Status -ne 'Valid' -or $sig.SignerCertificate.Thumbprint -ne $Thumbprint -or !$sig.TimeStamperCertificate) {
        throw "Missing trusted signature, expected identity or timestamp for $File"
    }
    Write-Host 'Verified publisher' $sig.SignerCertificate.Subject
}
function Invoke-Setup([string] $File) {
    $process = Start-Process -FilePath $File -ArgumentList '/S' -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "Installer exited with $($process.ExitCode)" }
}
Confirm-ReleaseFile $setup
$version = (Get-Item -LiteralPath $setup).VersionInfo.FileVersion
$priorHashes = @{}
function Confirm-RetainedData {
    foreach ($entry in $priorHashes.GetEnumerator()) {
        if ((Get-FileHash -LiteralPath $entry.Key).Hash -ne $entry.Value) {
            throw 'Profile changed during install or removal'
        }
    }
}
if ($UpgradeFrom) {
    if (!$AllowUnsignedTest -or $env:GITHUB_ACTIONS -ne 'true') { throw 'Upgrade fixture is CI only.' }
    $old = (Resolve-Path -LiteralPath $UpgradeFrom).Path
    Confirm-ReleaseFile $old
    Invoke-Setup $old
    if ((Get-ItemProperty -LiteralPath $reg).DisplayVersion -ne '1.0.0') { throw 'Wrong baseline' }
    $profileDir = Join-Path $env:LOCALAPPDATA 'ArrozTex'
    New-Item -ItemType Directory -Path $profileDir | Out-Null
    foreach ($name in 'projects.sqlite3','display-packs.sqlite3') {
        $dest = Join-Path $profileDir $name
        Copy-Item -LiteralPath (Join-Path $env:ARROZTEX_FIXTURE_DIR $name) -Destination $dest
        $priorHashes[$dest] = (Get-FileHash -LiteralPath $dest).Hash
    }
    Write-Host "Baseline 1.0.0 installed with project and pack fixtures"
}
foreach ($pass in 1,2) {
    Invoke-Setup $setup
    Confirm-ReleaseFile $app
    Confirm-ReleaseFile $uninstall
    $record = Get-ItemProperty -LiteralPath $reg
    if ($record.DisplayVersion -ne $version -or $record.Publisher -ne 'ArrozTek' -or !(Test-Path -LiteralPath $link)) {
        throw 'Incorrect installer registration or shortcut.'
    }
    if ((Get-FileHash -LiteralPath $app).Hash -ne (Get-FileHash -LiteralPath (Join-Path $PSScriptRoot '..\dist\ArrozTex.exe')).Hash) {
        throw 'Installed binary differs from the build.'
    }
    $engine = Join-Path $PSScriptRoot '..\dist\transcribe-cli.exe'
    if (Test-Path -LiteralPath $engine) {
        $installed = Join-Path $dir 'transcribe-cli.exe'
        if ((Get-FileHash -LiteralPath $installed).Hash -ne (Get-FileHash -LiteralPath $engine).Hash) {
            throw 'Installed voice engine differs from the build.'
        }
        & $installed --help | Out-Null
        if ($LASTEXITCODE -ne 0) { throw 'The installed voice engine does not start.' }
    }
    Confirm-RetainedData
    Write-Host "Install pass $pass verified for $version"
}
# An agent starts the installed app with pipes: it must answer without a window.
$hello = '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'
$answer = $hello | & $app --mcp $dir es | Out-String
if ($answer -notmatch '"arroztex"') { throw 'The installed app does not answer as a local MCP server.' }
$process = Start-Process -FilePath $app -PassThru
try {
    $limit = (Get-Date).AddSeconds(45)
    do {
        Start-Sleep -Milliseconds 500
        $process.Refresh()
        if ($process.HasExited) { throw 'Desktop exited during startup.' }
    } until ($process.MainWindowHandle -ne 0 -or (Get-Date) -gt $limit)
    if ($process.MainWindowHandle -eq 0 -or !$process.Responding) { throw 'No responsive native window.' }
    if (!$process.CloseMainWindow() -or !$process.WaitForExit(15000)) { throw 'Desktop failed to close.' }
} finally {
    if (!$process.HasExited) { $process.Kill() }
}
Invoke-Setup $uninstall
foreach ($path in @($app,$uninstall,$reg,$link)) {
    if (Test-Path -LiteralPath $path) { throw "Uninstall left $path" }
}
Confirm-RetainedData
Write-Host 'Install, reinstall, desktop startup and uninstall passed.'
if ($UpgradeFrom) {
    Write-Host '1.0 upgrade and uninstall preserved both databases.'
}
