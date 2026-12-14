# V0.9.30 管理工具迁移

仅在 V0.9.30 正式发布、Release 中列出对应资产及 SHA256SUMS 后执行。已安装的 Agent 不需要重新注册，不需要新的 Token。以下命令为从 V0.9.29 或更早版本迁移至 V0.9.30 的一次性操作。

## Linux（systemd）

```bash
(
 set -eu
 d="$(mktemp -d)"
 trap 'rm -rf "$d"' EXIT
 cd "$d"
 base=https://github.com/sockc/Monitor/releases/download/v0.9.30
 curl -fLSs "$base/SHA256SUMS" -o SHA256SUMS
 curl -fLSs "$base/monitorctl-linux" -o monitorctl-linux
 grep '  monitorctl-linux$' SHA256SUMS | sha256sum -c -
 sudo install -m 0755 monitorctl-linux /usr/local/bin/monitorctl
)
```

然后使用 `sudo monitorctl upgrade server` 或 `sudo monitorctl upgrade agent`。同机部署时原有 Server 备份、共用程序及回滚机制不变。

## OpenWrt

```sh
(
 set -eu
 d="$(mktemp -d)"
 trap 'rm -rf "$d"' EXIT
 cd "$d"
 base=https://github.com/sockc/Monitor/releases/download/v0.9.30
 wget -O SHA256SUMS "$base/SHA256SUMS"
 wget -O monitor-openwrt-agentctl "$base/monitor-openwrt-agentctl"
 grep '  monitor-openwrt-agentctl$' SHA256SUMS | sha256sum -c -
 sh -n monitor-openwrt-agentctl
 cp monitor-openwrt-agentctl /usr/sbin/monitor-agentctl.new
 chmod 755 /usr/sbin/monitor-agentctl.new
 mv -f /usr/sbin/monitor-agentctl.new /usr/sbin/monitor-agentctl
)
```

然后执行 `monitor-agentctl upgrade`。管理器通过 OpenWrt 自带 jsonfilter 获取正式版本；网络错误时不会更换程序。升级失败且自动恢复失败时，保留临时恢复文件；OpenWrt 的 /tmp 是 RAM 文件系统，请在重启之前处理。

## Windows（管理员 PowerShell）

```powershell
$ErrorActionPreference='Stop'
$base='https://github.com/sockc/Monitor/releases/download/v0.9.30'
$d=Join-Path $env:TEMP ('monitor-migrate-'+[Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $d | Out-Null
try {
 $p=Join-Path $d 'install-windows.ps1'
 $m=Join-Path $d 'SHA256SUMS'
 Invoke-WebRequest -UseBasicParsing -Uri "$base/install-windows.ps1" -OutFile $p
 Invoke-WebRequest -UseBasicParsing -Uri "$base/SHA256SUMS" -OutFile $m
 $h=[regex]::Matches([IO.File]::ReadAllText($m),'(?im)^([0-9a-f]{64})\s+\*?install-windows\.ps1\s*$')
 if ($h.Count -ne 1 -or (Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash -ine $h[0].Groups[1].Value) {throw 'Checksum mismatch'}
 & $p -Action Upgrade -Version v0.9.30
} finally {Remove-Item -LiteralPath $d -Recurse -Force}
```

重新打开管理员终端，执行 `monitorctl upgrade`，或执行 `monitorctl` 打开菜单。

## 版本覆盖

Linux 和 OpenWrt 使用 MONITOR_VERSION 环境变量；Windows 使用 `monitorctl upgrade -Version v0.9.30`。手动回退 Server 版本必须先确认数据库兼容性；不保证旧版可读取新版数据库。

本说明中的 SHA256 校验使用同一 HTTPS 发布源的清单，不等同于独立代码签名。实际 Windows 服务及路由器运行环境需要实机验收。
