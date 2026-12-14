# Non-destructive tests: load only function definitions, mock downloads.
$ErrorActionPreference='Stop'
$tokens=$null;$errors=$null
$ast=[System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path "$PSScriptRoot/install-windows.ps1"),[ref]$tokens,[ref]$errors)
if ($errors.Count -ne 0) {throw ($errors | Out-String)}
foreach ($name in @('Resolve-ReleaseVersion','Download-VerifiedAsset')) {
 $def=$ast.Find({param($n) $n -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $n.Name -eq $name},$true)
 if (-not $def) {throw "Missing function $name"}
 . ([scriptblock]::Create($def.Extent.Text))
}
$script:release=@{tag_name='v0.9.30';draft=$false;prerelease=$false}
function Invoke-RestMethod {param($TimeoutSec,$Uri,$Headers) return $script:release}
function Assert-Rejected([scriptblock]$test) {
 $rejected=$false
 try {& $test | Out-Null} catch {$rejected=$true}
 if (-not $rejected) {throw 'Invalid input was accepted'}
}
if ((Resolve-ReleaseVersion '') -cne 'v0.9.30') {throw 'Stable resolution failed'}
if ((Resolve-ReleaseVersion 'v0.9.28') -cne 'v0.9.28') {throw 'Explicit version failed'}
Assert-Rejected {Resolve-ReleaseVersion '../bad'}
$script:release.prerelease=$true
Assert-Rejected {Resolve-ReleaseVersion ''}
$script:release.prerelease=$false
$script:release.draft=$true
Assert-Rejected {Resolve-ReleaseVersion ''}
$script:release.draft=$false
$script:release.tag_name='v0.9.30-rc1'
Assert-Rejected {Resolve-ReleaseVersion ''}
$Version='v0.9.30'
$d=Join-Path $env:TEMP ('monitor-test-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $d | Out-Null
function Invoke-WebRequest {
 param([switch]$UseBasicParsing,$TimeoutSec,$Uri,$OutFile)
 if ($Uri -ne 'https://github.com/sockc/Monitor/releases/download/v0.9.30/monitorctl.cmd') {throw "Unexpected URL $Uri"}
 [IO.File]::WriteAllText($OutFile,'test fixture')
}
try {
 $payload=Join-Path $d 'payload'
 [IO.File]::WriteAllText($payload,'test fixture')
 $hash=(Get-FileHash -Algorithm SHA256 -LiteralPath $payload).Hash
 $manifest=Join-Path $d 'SHA256SUMS'
 $line="$hash  monitorctl.cmd"
 [IO.File]::WriteAllLines($manifest,[string[]]@($line))
 $result=Download-VerifiedAsset $d 'monitorctl.cmd'
 if ((Get-FileHash -LiteralPath $result).Hash -ne $hash) {throw 'Verified asset mismatch'}
 [IO.File]::WriteAllLines($manifest,[string[]]@($line,$line))
 Assert-Rejected {Download-VerifiedAsset $d 'monitorctl.cmd'}
 [IO.File]::WriteAllText($manifest,(('0'*64)+'  monitorctl.cmd'))
 Assert-Rejected {Download-VerifiedAsset $d 'monitorctl.cmd'}
} finally {Remove-Item -LiteralPath $d -Recurse -Force}
Write-Host 'Windows stable resolution and checksum tests passed'
