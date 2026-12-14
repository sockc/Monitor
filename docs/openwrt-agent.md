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
## 公网地址检测（V0.9.29 起）

独立 OpenWrt Agent 在后台每两分钟分别通过 IPv4 和 IPv6 HTTPS 请求检测出站公网地址，不阻塞监控上报。失败显示未知，不使用 Server 反向代理地址，也不将私网地址标为公网。透明代理可能影响检测结果；出站公网 IP 不等同于路由器 WAN 接口地址或可入站访问性。设置环境变量 `MONITOR_IP_DETECTION_ENABLED=0` 可关闭检测。现阶段不新增地理位置查询。实际固件及低内存设备仍需实测。
