# Monitor

轻量、自托管的服务器与路由器监控面板。支持 Linux、Windows 和 OpenWrt，统一查看实时资源、流量、历史趋势及 Telegram 告警。

[正式版本与更新日志](https://github.com/sockc/Monitor/releases) · [Windows 使用说明](docs/windows-agent.md) · [OpenWrt 使用说明](docs/openwrt-agent.md) · [网络质量说明](docs/network-quality-v018.md)

## 快速安装

| 系统 | Server | Agent |
| --- | --- | --- |
| Linux (AMD64 / ARM64, systemd) | 支持 | 支持 |
| Windows (x64) | — | 支持 |
| OpenWrt (ARM64 / AMD64 / ARMv7, procd) | — | 支持 |

### Linux Server

在 Linux 主机执行：

```bash
curl -fsSL https://raw.githubusercontent.com/sockc/Monitor/main/scripts/monitorctl -o /tmp/monitorctl &&
sudo install -m 0755 /tmp/monitorctl /usr/local/bin/monitorctl &&
sudo monitorctl install server
```

默认监听 `127.0.0.1:8090`。使用 Nginx 或 Caddy 配置 HTTPS 反向代理，首次访问 `/setup` 设置管理员账号。不要直接公开无 HTTPS 的管理接口。

### Linux Agent

先在面板「设置 → 节点管理 → 添加节点」创建 Linux 节点，再在目标主机执行：

```bash
curl -fsSL https://raw.githubusercontent.com/sockc/Monitor/main/scripts/monitorctl -o /tmp/monitorctl &&
sudo install -m 0755 /tmp/monitorctl /usr/local/bin/monitorctl &&
sudo monitorctl install agent
```

按提示输入 Server HTTPS 地址、节点 ID 与专属 Token（不回显）。也可直接使用面板生成的命令，注意不要分享含 Token 的命令。

### Windows Agent

在面板创建 Windows x64 节点。以管理员身份打开 PowerShell，替换示例域名与节点 ID 后执行：

```powershell
$p = Join-Path $env:TEMP 'monitor-install-windows.ps1'
Invoke-WebRequest -UseBasicParsing -Uri 'https://raw.githubusercontent.com/sockc/Monitor/main/scripts/install-windows.ps1' -OutFile $p
& $p -Action Install -Server 'https://monitor.example.com' -NodeName 'your-node-id'
```

按提示输入专属 Token。支持 Windows 10/11 x64 与 Windows Server x64；无需开放入站端口。

### OpenWrt Agent

创建 OpenWrt 节点后，在路由器 SSH 执行，替换示例域名与节点 ID：

```sh
uname -m
df -h /overlay
wget -O /tmp/install-openwrt.sh https://github.com/sockc/Monitor/releases/latest/download/install-openwrt.sh &&
sh /tmp/install-openwrt.sh https://monitor.example.com your-node-id
```

按提示输入 Token。支持 aarch64、x86_64、armv7l；不支持 MIPS 与 ARMv5/v6。Agent 约 6 MiB，安装时额外要求 10 MiB 可写空间，建议 Overlay 剩余至少 32 MiB，同时保证 /tmp 内存空间。无需安装数据库或 Docker。

## 日常管理与升级

| 操作 | Linux | Windows（管理员 PowerShell） | OpenWrt |
| --- | --- | --- | --- |
| 状态 | `sudo monitorctl status` | `& $p -Action Status` | `monitor-agentctl status` |
| 升级 Agent | `sudo monitorctl upgrade agent` | `& $p -Action Upgrade` | `monitor-agentctl upgrade` |
| 卸载 Agent | `sudo monitorctl uninstall agent` | `& $p -Action Uninstall` | `monitor-agentctl uninstall` |

Linux 先执行 `sudo monitorctl self-update` 更新管理器，再执行 `sudo monitorctl upgrade server` 或升级 Agent。Windows 升级前重新下载上述脚本。OpenWrt 如仍使用旧版管理器，请先按 [OpenWrt 文档](docs/openwrt-agent.md) 更新管理器。

升级前核对 [正式 Release](https://github.com/sockc/Monitor/releases)，不要安装未发布的候选版本。升级保留节点身份及凭据；卸载默认保留配置。Linux Server 可使用 `sudo monitorctl backup` 备份数据。

## 功能

- 实时 CPU、内存、磁盘、网络速率、流量与节点状态；支持标准、紧凑和列表布局。
- 自然月及套餐周期流量、到期提醒、节点维护静默、网络质量与开机周期统计。
- OpenWrt WAN、温度、连接跟踪及 LAN ARP 邻居；Windows 默认出口接口及固定磁盘。
- Telegram 与 Webhook 告警，支持恢复通知、节点重启和受控升级结果。Telegram 使用自定义节点名称及中文事件；可独立开启 IPv4、IPv6 地址或 /64 前缀变化、OpenWrt WAN 重拨通知。新增网络通知默认关闭，IP 变化连续三次有效上报确认并在 120 秒窗口合并。
- SQLite 持久化、轻量历史模式、可配置保留时间与备份；兼容旧 Agent。

## 安全与数据

Agent 使用 HTTPS 上报；专属 Token 不应公开。Telegram 在「设置 → 告警规则」配置 Bot Token 和 Chat ID，保存后使用测试发送。Bot Token 不回显；网页备份不含 Telegram 凭据，恢复后需重新配置。本地完整数据库备份可能包含凭据，务必妥善保护。真实设备兼容性以实测为准；自动化 CI 不能替代路由器与 Windows 设备验收。

版本历史请见 [GitHub Releases](https://github.com/sockc/Monitor/releases)；早期详细开发记录归档在 [docs/changelog-archive.md](docs/changelog-archive.md)。
