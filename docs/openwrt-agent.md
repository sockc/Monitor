# Monitor OpenWrt Agent

V0.9.27 支持架构：aarch64、x86_64、armv7l，使用 procd。新增架构需通过交叉编译与实际设备验证；MIPS 和 ARMv5/v6 不支持。独立 Agent，不安装数据库、Web 或 Docker。

## 首次安装

先在 Monitor 网页「设置 → 节点管理 → 添加」创建节点，取得服务器 HTTPS 地址、节点 ID 和 Agent 专属令牌。

路由器执行：

```sh
uname -m
df -h /overlay
wget -O /tmp/install-openwrt.sh https://github.com/sockc/Monitor/releases/latest/download/install-openwrt.sh
sh /tmp/install-openwrt.sh https://你的-monitor-域名 节点ID
```

首次安装会在终端中提示输入令牌（不回显）。不要将令牌直接写进命令参数或者公开日志。现有配置位于 `/etc/monitor-agent.json`，权限应为 0600。

安装程序必须下载校验 OpenWrt Agent 和管理工具，至少保留约 10 MiB 可写空间。不要用旧安装脚本覆盖正在运行的 Agent。

## 日常维护

```sh
monitor-agentctl status
monitor-agentctl start
monitor-agentctl stop
monitor-agentctl restart
monitor-agentctl logs
monitor-agentctl upgrade
monitor-agentctl uninstall
logread -e monitor
```

升级前程序下载至 `/tmp`（内存文件系统），核对发布 SHA256；旧文件临时保存在 `/tmp` 以备启动失败回滚。卸载默认保留配置和令牌，以便恢复；如需删除配置，请确认后自行处理。

## 指标口径

- 使用 netifd/ubus 识别逻辑 `wan` 和 `wan6`，PPPoE 优先读取 `l3_device`。
- WAN 流量统计选中的主 WAN 接口，WAN6 用于识别，不重复叠加网卡计数。
- ubus 不可用时回退读取默认路由，过滤常见 TUN/WireGuard 接口；无法准确识别则不假定为物理 WAN。
- CPU 温度来自 sysfs 的 CPU/SoC 温度传感器；无法取得则不显示。
- 存储占用以 `/overlay` 的可写空间为准。
- 断网时自动延长上报重试间隔，恢复后自动恢复正常采样。
- 设备监控数据经 HTTPS 上传原有 Monitor 服务端；Agent 不维护本地监控数据库。

## 注意

V0.9.27 仍需在不同 OpenWrt 固件、PPPoE 和代理环境下实机验证。若路由器使用自定义网络接口、内存紧张或 `pidof` 行为有差异，请先使用 `status` 和 `logread` 验证服务是否正常。

从 V0.9.30 起，monitor-agentctl upgrade 自动查询最新正式版并更新管理器。旧版用户先完成[一次性管理器迁移](upgrade-manager.md)。保留原配置和节点身份。
## V0.9.27 可选路由器指标

`wan_device` 可手工指定出口物理/逻辑网卡名，留空使用 netifd 自动识别；`lan_device` 默认 `br-lan`。编辑 owner-only JSON 后重启 Agent。连接跟踪统计为内核 nf_conntrack 当前条数和上限；WAN 时长仅在 netifd 提供时显示。LAN 数量为已解析 IPv4 ARP 邻居（按 MAC 去重），并非精确在线设备数量。无法采集的值不显示。
## WAN 地址检测（V0.9.32 起）

- 后台每 60 秒查询 netifd 的 wan、wan6 和 PPPoE 动态 wan_6；不调用第三方公网 IP API，也不修改代理、防火墙或策略路由。
- WAN 私网 IPv4（含运营商 CGNAT）显示实际接口地址，公网 IPv4 显示无直接公网地址。此口径不代表 NAT 外部出口地址，也不保证任何入站可达性。
- IPv6 仅采用 netifd 报告的实际接口地址，不把委派前缀当成地址。排除已明确标记临时、过期或不适用的地址，仍存在的地址优先保留。未知时不从代理出口补值。
- wan_device 手工设置时，仅采纳匹配该设备的 netifd 地址；未匹配时显示未知。自定义逻辑接口及多 WAN 固件需实机验证。
- 先升级 Server 再升级 OpenWrt Agent。旧出站 IP 告警基线在来源切换时重建；未发出的旧 IP 通知取消，后续真实变化继续沿用三次确认及防抖设置。
- MONITOR_IP_DETECTION_ENABLED=0 仍可关闭地址采集。Linux、Windows 地址采集不变。

## WAN 定位与委派前缀（V0.9.33）

- 定位优先使用 netifd 当前 WAN 公网 IPv6，否则使用 WAN 公网 IPv4。Agent 将指定地址发送给现有 ipwho.is 定位服务，并验证响应 IP，绝不把代理出口当作定位地址。定位为 IP 地理归属估计，不代表精确地理位置或入站可达性。
- 后台查询，失败五分钟后重试，成功缓存 24 小时；换地址至少间隔一分钟查询。可设置 `MONITOR_GEO_ENABLED=0` 关闭查询；关闭 IP 检测也会停止查询。服务端保留已验证的历史 WAN 定位并标记待更新，不使用旧版代理出口定位。
- IPv6-PD 从 netifd 的 `ipv6-prefix` 获取，与 WAN IPv6 地址独立；多委派前缀排序去重，不从地址推算。
- Telegram 新增私网/CGNAT WAN IPv4、IPv6-PD 两个独立开关，默认关闭。首次有效值建立基线，三次有效上报确认变更，120 秒合并窗口，空值不触发告警。原公网 IPv4/IPv6 与 WAN 重连开关保留。
- 先更新服务端，再更新路由器 Agent。
