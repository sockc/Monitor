# Monitor Windows x64 Agent installer.
# Run from an elevated Windows PowerShell 5.1+ or PowerShell 7 session.
[CmdletBinding()]
param(
 [ValidateSet('Install','Upgrade','Status','Uninstall','Manage','Restart','Logs','UpdateManager')][string]$Action='Install',
 [string]$Server='',
 [string]$NodeName='',
 [string]$Token='',
 [string]$Version=''
)
Set-StrictMode -Version Latest
$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
$service='MonitorAgent'
$programDir=Join-Path $env:ProgramFiles 'Monitor'
$program=Join-Path $programDir 'monitor.exe'
$dataDir=Join-Path $env:ProgramData 'Monitor'
$config=Join-Path $dataDir 'agent.env'

function Require-Admin {
 $identity=[Security.Principal.WindowsIdentity]::GetCurrent()
 $principal=New-Object Security.Principal.WindowsPrincipal($identity)
 if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
  throw '请右键以管理员身份运行 PowerShell 后重新执行。'
 }
}
function Existing-Service {return Get-Service -Name $service -ErrorAction SilentlyContinue}
function Resolve-WindowsSystemTool([string]$FileName) {
 # Resolve native executables by their absolute system path. PATH may omit
 # System32 in restricted PowerShell sessions even on a healthy Windows host.
 $tool=Join-Path ([Environment]::SystemDirectory) $FileName
 if (-not (Test-Path -LiteralPath $tool -PathType Leaf)) {
  throw "找不到 Windows 系统程序：$tool。请确认系统文件完整。"
 }
 return $tool
}
function Check-ConnectionParameters {
 if ([string]::IsNullOrWhiteSpace($Server)) {throw '缺少 Monitor Server HTTPS 地址。'}
 if ($Server -notmatch '^https://[^\s/]+/?$') {throw 'Server 地址必须是 HTTPS 域名或 IP，不能包含路径和账号信息。'}
 $uri=$null
 if (-not [uri]::TryCreate($Server,[UriKind]::Absolute,[ref]$uri) -or $uri.Scheme -ne 'https' -or $uri.UserInfo -or $uri.Query -or $uri.Fragment) {throw 'Server URL 无效。'}
 if ($NodeName -notmatch '^[A-Za-z0-9_-]{1,64}$') {throw '节点 ID 无效。'}
 if (-not $Token) {
  $secret=Read-Host '输入节点专属 Token（不会回显）' -AsSecureString
  $ptr=[Runtime.InteropServices.Marshal]::SecureStringToBSTR($secret)
  try { $script:Token=[Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr) }
  finally { [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr) }
 }
 if ($Token -notmatch '^[0-9a-fA-F]{64}$') {throw '节点 Token 无效（应为 64 位十六进制）。'}
}
function Write-PrivateConfig {
 $icacls=Resolve-WindowsSystemTool 'icacls.exe'
 New-Item -ItemType Directory -Path $dataDir -Force | Out-Null
 # Protect the directory before writing the secret, including recovery after
 # an earlier failed installation that left a credential file behind.
 & $icacls $dataDir '/inheritance:r' '/grant:r' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' | Out-Null
 if ($LASTEXITCODE -ne 0) {throw '无法设置 Monitor 配置目录权限，已停止安装。'}
 # No BOM; never log credentials.
 $body="MONITOR_SERVER=$($Server.TrimEnd('/'))`nMONITOR_NODE_NAME=$NodeName`nMONITOR_AGENT_TOKEN=$Token`n"
 try {
  [IO.File]::WriteAllText($config,$body,(New-Object Text.UTF8Encoding($false)))
  # Locale-independent SIDs: LocalSystem and built-in Administrators.
  & $icacls $config '/inheritance:r' '/grant:r' '*S-1-5-18:F' '*S-1-5-32-544:F' | Out-Null
  if ($LASTEXITCODE -ne 0) {throw '无法设置 Agent 凭据文件权限。'}
 } catch {
  # Do not leave readable credentials on disk when ACL hardening fails.
  Remove-Item -LiteralPath $config -Force -ErrorAction SilentlyContinue
  throw
 }
}
function Resolve-ReleaseVersion([string]$requested) {
 if (-not $requested) {
  $release=Invoke-RestMethod -TimeoutSec 30 -Uri 'https://api.github.com/repos/sockc/Monitor/releases/latest' -Headers @{'User-Agent'='Monitor-Windows'}
  if ($release.draft -ne $false -or $release.prerelease -ne $false) {throw '未取得有效正式版本。'}
  $requested=[string]$release.tag_name
 }
 if ($requested -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') {throw '版本号无效。'}
 return $requested
}
function Download-VerifiedAsset([string]$targetDir,[string]$name) {
 $base="https://github.com/sockc/Monitor/releases/download/$Version"
 $dest=Join-Path $targetDir $name
 $checksums=Join-Path $targetDir 'SHA256SUMS'
 if (-not (Test-Path -LiteralPath $checksums)) {Invoke-WebRequest -UseBasicParsing -TimeoutSec 40 -Uri "$base/SHA256SUMS" -OutFile $checksums}
 $manifest=[IO.File]::ReadAllText($checksums)
 $pattern='(?im)^([0-9a-f]{64})\s+\*?'+[regex]::Escape($name)+'\s*$'
 $expected=[regex]::Matches($manifest,$pattern)
 if ($expected.Count -ne 1) {throw "缺少唯一校验值：$name"}
 Invoke-WebRequest -UseBasicParsing -TimeoutSec 60 -Uri "$base/$name" -OutFile $dest
 if ((Get-FileHash -Algorithm SHA256 -LiteralPath $dest).Hash -ine $expected[0].Groups[1].Value) {throw "SHA256 校验失败：$name"}
 return $dest
}
function Install-Manager([string]$targetDir) {
 $installer=Download-VerifiedAsset $targetDir 'install-windows.ps1'
 $launcher=Download-VerifiedAsset $targetDir 'monitorctl.cmd'
 $tokens=$null;$errors=$null
 [void][System.Management.Automation.Language.Parser]::ParseFile($installer,[ref]$tokens,[ref]$errors)
 if ($errors.Count -gt 0) {throw '管理器脚本语法校验失败。'}
 New-Item -ItemType Directory -Path $programDir -Force | Out-Null
 Copy-Item -LiteralPath $installer -Destination (Join-Path $programDir 'install-windows.ps1') -Force
 Copy-Item -LiteralPath $launcher -Destination (Join-Path $programDir 'monitorctl.cmd') -Force
 $machinePath=[Environment]::GetEnvironmentVariable('Path','Machine')
 if (@($machinePath -split ';' | ForEach-Object {$_.TrimEnd('\')}) -notcontains $programDir.TrimEnd('\')) {
  [Environment]::SetEnvironmentVariable('Path',($machinePath.TrimEnd(';')+';'+$programDir),'Machine')
 }
 if (@($env:Path -split ';') -notcontains $programDir) {$env:Path+=';'+$programDir}
 Write-Host '管理工具已更新。重新打开终端后可使用 monitorctl upgrade。'
}
function Download-Release([string]$targetDir) {
 $fileName='monitor-windows-amd64.exe'
 $base="https://github.com/sockc/Monitor/releases/download/$Version"
 $binary=Join-Path $targetDir $fileName
 $checksums=Join-Path $targetDir 'SHA256SUMS'
 Write-Host "正在下载 Monitor $Version（Windows x64）..."
 Invoke-WebRequest -UseBasicParsing -TimeoutSec 40 -Uri "$base/$fileName" -OutFile $binary
 Invoke-WebRequest -UseBasicParsing -TimeoutSec 40 -Uri "$base/SHA256SUMS" -OutFile $checksums
 $manifest=[IO.File]::ReadAllText($checksums)
 $expected=[regex]::Match($manifest,'(?im)^([0-9a-f]{64})\s+\*?monitor-windows-amd64\.exe\s*$')
 if (-not $expected.Success) {throw 'SHA256SUMS 未包含 Windows 安装包校验值。'}
 $actual=(Get-FileHash -Algorithm SHA256 -Path $binary).Hash
 if ($actual -ine $expected.Groups[1].Value) {throw 'Windows 程序 SHA256 校验失败，安装已停止。'}
 Write-Host 'SHA256 校验通过。'
 return $binary
}
function Set-ServiceRecovery {
 $sc=Resolve-WindowsSystemTool 'sc.exe'
 & $sc failure $service 'reset=' '86400' 'actions=' 'restart/5000/restart/15000/restart/60000' | Out-Null
 if ($LASTEXITCODE -ne 0) {throw '无法设置服务自动恢复。'}
 & $sc failureflag $service 1 | Out-Null
 if ($LASTEXITCODE -ne 0) {throw '无法设置服务失败恢复标志。'}
}
function Show-Service {
 $s=Existing-Service
 if ($null -eq $s) {Write-Host 'MonitorAgent 未安装。';return}
 Write-Host ("MonitorAgent 服务状态：" + $s.Status)
 Write-Host "程序：$program"
 Write-Host "配置：$config"
}
Require-Admin
if ([Environment]::Is64BitOperatingSystem -ne $true -or $env:PROCESSOR_ARCHITECTURE -eq 'ARM64') {
 throw 'V0.9.16 仅发布 Windows x64 (AMD64) 安装包。'
}
if ($Action -eq 'Manage') {
 while ($true) {
  Clear-Host
  Write-Host '════ Monitor 管理中心 ════'
  Show-Service
  Write-Host '1. 升级 Agent   2. 查看状态'
  Write-Host '3. 重启服务     4. 查看日志'
  Write-Host '5. 更新管理器   6. 卸载服务'
  Write-Host '0. 退出'
  $choice=Read-Host '请选择'
  $selected=switch ($choice) {'1'{'Upgrade'} '2'{'Status'} '3'{'Restart'} '4'{'Logs'} '5'{'UpdateManager'} '6'{'Uninstall'} '0'{return} default{''}}
  if ($selected) {
   if ($selected -eq 'Uninstall' -and (Read-Host '确认卸载服务？输入 YES') -ne 'YES') {continue}
   & (Join-Path ([Environment]::SystemDirectory) 'WindowsPowerShell\v1.0\powershell.exe') -NoProfile -ExecutionPolicy Bypass -File $PSCommandPath -Action $selected
   [void](Read-Host '按 Enter 返回')
  }
 }
}
if ($Action -eq 'Status') {Show-Service;exit 0}
if ($Action -eq 'Restart') {Restart-Service -Name $service;Show-Service;exit 0}
if ($Action -eq 'Logs') {
 Get-ChildItem -LiteralPath $dataDir -Filter '*.log' -File | ForEach-Object {Write-Host $_.Name;Get-Content -LiteralPath $_.FullName -Tail 50}
 exit 0
}
if ($Action -eq 'UpdateManager') {
 $Version=Resolve-ReleaseVersion $Version
 $managerTmp=Join-Path $env:TEMP ('monitor-manager-'+[Guid]::NewGuid().ToString('N'))
 New-Item -ItemType Directory -Path $managerTmp | Out-Null
 try {Install-Manager $managerTmp} finally {Remove-Item -LiteralPath $managerTmp -Recurse -Force -ErrorAction SilentlyContinue}
 exit 0
}
if ($Action -eq 'Uninstall') {
 $old=Existing-Service
 if ($null -eq $old) {Write-Host 'MonitorAgent 尚未安装。';exit 0}
 if ($old.Status -ne 'Stopped') {Stop-Service -Name $service -Force -ErrorAction Stop}
 & (Resolve-WindowsSystemTool 'sc.exe') delete $service | Out-Host
 if ($LASTEXITCODE -ne 0) {throw '删除服务失败。'}
 Write-Host '服务已卸载。程序与 Agent 凭据保留，可用于后续恢复；需彻底删除请手动清理 ProgramData\Monitor。'
 exit 0
}
$Version=Resolve-ReleaseVersion $Version
$old=Existing-Service
if ($Action -eq 'Install' -and $null -ne $old) {throw '已安装 MonitorAgent；请使用 -Action Upgrade，避免覆盖原节点身份。'}
if ($Action -eq 'Upgrade' -and $null -eq $old) {throw 'MonitorAgent 尚未安装，无法升级。'}
if ($Action -eq 'Install') {Check-ConnectionParameters}
# Upgrade retains the existing credential file and node identity.
if ($Action -eq 'Upgrade' -and -not (Test-Path $config)) {throw '找不到原来的 Agent 配置文件，为防止节点身份变化已停止升级。'}
$tmp=Join-Path $env:TEMP ("monitor-win-"+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
$backup=Join-Path $tmp 'previous-monitor.exe'
$replaced=$false
$stoppedForUpgrade=$false
$preserveBackup=$false
$createdService=$false
$wasRunning=($null -ne $old -and $old.Status -eq 'Running')
try {
 $binary=Download-Release $tmp
 New-Item -ItemType Directory -Path $programDir -Force | Out-Null
 if ($Action -eq 'Upgrade') {
  if (-not (Test-Path -LiteralPath $program -PathType Leaf)) {throw '找不到原 Agent 程序，已停止升级。'}
  if ((Get-FileHash -Algorithm SHA256 -LiteralPath $program).Hash -eq (Get-FileHash -Algorithm SHA256 -LiteralPath $binary).Hash) {
   if ([version]($Version.Substring(1)) -ge [version]'0.9.30') {Install-Manager $tmp}
   Write-Host "已安装 $Version，无需重启服务。";return
  }
  if ($old.Status -ne 'Stopped') {Stop-Service -Name $service -Force -ErrorAction Stop;$stoppedForUpgrade=$true}
  Copy-Item -LiteralPath $program -Destination $backup -Force
 }
 $replaced=$true
 Copy-Item $binary $program -Force
 if ($Action -eq 'Install') {
  Write-PrivateConfig
  $binPath='"'+$program+'" -mode agent -config "'+$config+'"'
  New-Service -Name $service -BinaryPathName $binPath -DisplayName 'Monitor Agent' -StartupType Automatic -Description 'Reports Windows server metrics to Monitor' | Out-Null
  $createdService=$true
 }
 Set-ServiceRecovery
 Start-Service -Name $service -ErrorAction Stop
 (Get-Service -Name $service).WaitForStatus('Running',[TimeSpan]::FromSeconds(15))
 if ([version]($Version.Substring(1)) -ge [version]'0.9.30') {
  try {Install-Manager $tmp} catch {Write-Warning "Agent 已升级，但管理器更新失败：$($_.Exception.Message)"}
 }
 Write-Host "Monitor Windows Agent 已安装／升级：$Version"
 Show-Service
} catch {
 if ($Action -eq 'Upgrade') {
  try {
   if ($replaced) {
    if (-not (Test-Path -LiteralPath $backup -PathType Leaf)) {throw '回滚备份不存在。'}
    Write-Warning '升级失败，正在回滚上一版本。'
    $current=Existing-Service
    if ($null -ne $current -and $current.Status -ne 'Stopped') {Stop-Service -Name $service -Force -ErrorAction Stop}
    Copy-Item -LiteralPath $backup -Destination $program -Force
   }
   if ($wasRunning -and ($replaced -or $stoppedForUpgrade)) {
    Start-Service -Name $service -ErrorAction Stop
    (Get-Service -Name $service).WaitForStatus('Running',[TimeSpan]::FromSeconds(15))
   }
  } catch {
   $preserveBackup=$true
   Write-Warning "自动回滚失败。保留恢复文件目录：$tmp"
  }
 } elseif ($createdService) {
  Stop-Service -Name $service -Force -ErrorAction SilentlyContinue
  & (Resolve-WindowsSystemTool 'sc.exe') delete $service | Out-Null
  if ($LASTEXITCODE -ne 0) {Write-Warning '安装失败且无法清理服务，请手工检查 MonitorAgent。'}
 }
 throw
} finally {
 if (-not $preserveBackup) {Remove-Item -LiteralPath $tmp -Force -Recurse -ErrorAction SilentlyContinue}
}
