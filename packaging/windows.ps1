[CmdletBinding()]
param(
    [ValidatePattern('^[0-9a-fA-F]{40}$')]
    [string] $Thumbprint,
    [switch] $Voice
)
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$signing = $PSBoundParameters.ContainsKey('Thumbprint')
$version = '1.2.0'

function Invoke-CheckedTool([string] $Program, [string[]] $Arguments) {
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Program failed with exit code $LASTEXITCODE" }
}

function Set-ReleaseSignature([string] $File) {
    Invoke-CheckedTool 'signtool.exe' @('sign','/sha1',$Thumbprint,'/fd','SHA256','/tr','http://timestamp.digicert.com','/td','SHA256','/d','ArrozTex',$File)
    Invoke-CheckedTool 'signtool.exe' @('verify','/pa','/all','/v',$File)
    $signature = Get-AuthenticodeSignature -LiteralPath $File
    if ($signature.Status -ne 'Valid' -or $null -eq $signature.TimeStamperCertificate -or $signature.SignerCertificate.Thumbprint -ne $Thumbprint) {
        throw "Invalid identity, trust chain or timestamp for $File"
    }
    Write-Host "Verified $File" $signature.SignerCertificate.Subject
}

Push-Location (Join-Path $PSScriptRoot '..')
try {
    if ($signing) {
        if (-not $Thumbprint) { throw 'Missing certificate thumbprint.' }
        $cert = Get-Item -LiteralPath "Cert:\CurrentUser\My\$Thumbprint"
        if (-not $cert.HasPrivateKey -or $cert.NotAfter -lt (Get-Date) -or $cert.NotBefore -gt (Get-Date)) {
            throw 'A valid code signing certificate with an accessible private key is required.'
        }
        $eku = $cert.Extensions | Where-Object { $_.Oid.Value -eq '2.5.29.37' }
        if (!$eku -or '1.3.6.1.5.5.7.3.3' -notin $eku.EnhancedKeyUsages.Value) {
            throw 'The certificate must explicitly allow code signing.'
        }
        $chain = [System.Security.Cryptography.X509Certificates.X509Chain]::new()
        try {
            $chain.ChainPolicy.RevocationMode = 'Online'
            $chain.ChainPolicy.ApplicationPolicy.Add([System.Security.Cryptography.Oid]::new('1.3.6.1.5.5.7.3.3')) | Out-Null
            if (!$chain.Build($cert) -or $chain.ChainElements.Count -lt 2) {
                throw 'A trusted issuer chain with successful revocation checks is required.'
            }
        } finally { $chain.Dispose() }
        Write-Host 'Signing certificate subject' $cert.Subject
        Get-Command signtool.exe -ErrorAction Stop | Out-Null
    }
    if ((go env GOOS) -ne 'windows' -or (go env GOARCH) -ne 'amd64') { throw 'Use a Windows x64 Go toolchain.' }
    New-Item -ItemType Directory -Force dist | Out-Null
    # Without -Voice the package has no engine and dictation stays unavailable.
    Remove-Item -LiteralPath 'dist\transcribe-cli.exe' -Force -ErrorAction SilentlyContinue
    if ($Voice) { & (Join-Path $PSScriptRoot 'voice.ps1') }
    Invoke-CheckedTool 'go' @('mod','download')
    Invoke-CheckedTool 'go' @('mod','verify')
    Invoke-CheckedTool 'go' @('run','github.com/tc-hib/go-winres@v0.3.3','make','--arch','amd64','--in','packaging/winres.json','--out','app')
    Invoke-CheckedTool 'go' @('test','./...')
    Invoke-CheckedTool 'go' @('build','-buildvcs=false','-trimpath','-tags','production','-ldflags=-s -w -H windowsgui','-o','dist/ArrozTex.exe','.')
    $options = @('/INPUTCHARSET','UTF8')
    if ($signing) {
        Set-ReleaseSignature 'dist\ArrozTex.exe'
        if ($Voice) { Set-ReleaseSignature 'dist\transcribe-cli.exe' }
        $options += "/DSIGNER=$Thumbprint"
    }
    Invoke-CheckedTool 'makensis.exe' ($options + 'packaging\installer.nsi')
    if ($signing) {
        $pending = "dist\ArrozTex-$version-pending.exe"
        Set-ReleaseSignature $pending
        $output = "dist\ArrozTex-$version-Windows-x64.exe"
        Move-Item -LiteralPath $pending -Destination $output -Force
    } else {
        $output = "dist\ArrozTex-$version-Windows-x64-unsigned.exe"
        Write-Warning 'Unsigned development build'
    }
    Get-FileHash -Algorithm SHA256 -LiteralPath $output
} finally {
    Pop-Location
}
