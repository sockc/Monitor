# Monitor


## 统一安装与管理（V0.9.3 起，推荐）

Server 和 Agent 现在使用同一个中文管理器 **monitorctl**，适用 Linux AMD64、ARM64，均无需 Docker。

首次在目标服务器上运行（Server 或 Agent 使用同一条命令）：

```bash
curl -fsSL https://raw.githubusercontent.com/sockc/Monitor/main/scripts/monitorctl -o /tmp/monitorctl \
  && sudo install -m 0755 /tmp/monitorctl /usr/local/bin/monitorctl \
  && sudo monitorctl
```

进入交互菜单后选择安装 Server 或 Agent。以后在已安装管理器的服务器上直接执行 `sudo monitorctl`。

也支持直接执行命令：

```bash
sudo monitorctl install server
sudo monitorctl install agent
sudo monitorctl upgrade server
sudo monitorctl upgrade agent
monitorctl status
sudo monitorctl logs server
sudo monitorctl logs agent
sudo monitorctl backup
sudo monitorctl uninstall server
sudo monitorctl uninstall agent
sudo monitorctl self-update
```

Server 初次安装会提示监听端口（默认 **127.0.0.1:8090**），并在
`/etc/monitor/server.env` 中一次性生成独立的 Agent 与管理员令牌。
端口只监听本机，需配置 Nginx/Caddy 等 HTTPS 反向代理。
管理员首访使用管理端 `/setup` 页面设置登录账号及密码。
原有服务不能通过 `install` 覆盖，请使用 `upgrade`；升级 Server 自动备份数据库，
通过 SHA256 校验发布二进制并检查健康状态，失败时自动回滚程序。
原有端口、令牌和数据库不会被安装管理器改写。

Agent 手动运行 `monitorctl install agent` 时仍可按生成的安装命令填写 Server 地址、系统自动生成的内部 ID 与专属令牌。推荐直接在 Web 面板「设置 → 节点管理 → 添加节点」一键生成完整安装命令，无需手动输入内部 ID。
输入时令牌不回显，安装后保存在 `/etc/monitor/agent.env`（0600）。
升级 Agent 会保留以上配置。**卸载默认仅移除 systemd 服务，保留配置、数据库、备份及程序**，
便于重新安装或恢复，卸载需要人工输入 REMOVE 确认。

新版本发布后先运行 `sudo monitorctl self-update` 更新管理器以获取新的默认版本；
也可以通过 `sudo env MONITOR_VERSION=v0.9.3 monitorctl upgrade server` 指定版本。
若同一机器同时运行 Server 和 Agent，升级时优先备份 Server 并同步重启 Agent。
升级前建议检查 [Releases](https://github.com/sockc/Monitor/releases)。


## 数据库维护（V0.9.18.2）

Server 继续使用 SQLite WAL。连接开启自动检查点（256 页），成功检查点后的 WAL 保留大小限制为 64 MiB（不是硬上限）。
后台每 10 分钟检查 WAL；超过 256 MiB 时尝试带 30 秒超时的 TRUNCATE 检查点并记录成功/失败，失败会保留数据库文件。
30 天样本清理由每 30 秒改为启动时和每 24 小时一次；流量汇总、配置、告警以及 UI 保持原样。
收到 SIGTERM 后 Server 会优雅关闭 HTTP 请求与 SQLite。

**不要手动删除 SQLite 的 -wal 或 -shm 文件。** 先保证磁盘有空间并进行可信备份。
升级管理器后可运行 `sudo monitorctl db-maintain`，它会执行经过 quick_check 的 SQLite 在线备份，短暂停止 Server，确认没有其他进程占用数据库后通过原生 `PRAGMA wal_checkpoint(TRUNCATE)` 截断 WAL，最后尝试重新启动服务。

## V0.9.19 稳定性优化

- Server 原子提交样本、流量及地理信息；同节点同一秒重复上报只保留首条，删除或撤销节点后拒绝旧令牌。既有配额汇总不重算。
- Linux Agent 默认只统计 IPv4 默认路由网卡（最低 metric），无 IPv4 默认路由时使用 IPv6 默认路由。多出口或 VPN 环境可在 `/etc/monitor/agent.env` 中设置 `MONITOR_NETWORK_INTERFACE=eth0`（按实际接口名称调整），重启 Agent 生效。首次切换统计网卡只建立新基线，避免流量突增。Windows 仍使用系统聚合计数，OpenWrt 仍以 netifd WAN 为准。
- 30 天样本按 2000 条分批清理；既有数据库不做自动 VACUUM 或结构重建，SQLite 可复用释放页。新建空库启用增量回收。历史流量按有效相邻样本增量由 SQLite 聚合，长时间断线、重启、接口切换及异常尖峰不计入估算；历史原始数据和已存流量总额不改写。
- 月/日流量汇总共享 8 秒缓存，节点删除及额度变更立即失效；浏览器后台暂停轮询，返回页面立即刷新。
- Linux/Windows Agent 断线退避后自动恢复，正常间隔不变；Webhook 禁止私有地址、重定向和代理绕过。升级失败恢复旧二进制。

升级建议：先备份并升级 Server，再逐台升级 Agent。多网卡、VPN、OpenWrt、Windows 实际计数口径不同，升级后请检查首个新基线和随后数次上报。旧 Agent 仍兼容原有接口。

RC2：Server 重启可从数据库恢复尚未首次上报的节点；已撤销节点不再出现在流量汇总中（历史仍保留）。同机 Server/Agent 升级共享回滚边界。OpenWrt 已安装旧版管理器时，应先从 V0.9.19 release 下载并校验新的 `monitor-openwrt-agentctl`，再执行 `upgrade`，保留 `/etc/monitor-agent.json`。

## V0.9.19.1 存储专项

- 原始样本保留 30 天（原策略）；15 分钟流量明细保留 90 天，只有 UTC 每日汇总存在且收发字节完全相等才清理旧明细，不一致数据继续保留。每日流量汇总长期保留并可在设置 → 存储维护分页查看；月流量及本地时区口径不改。
- 已恢复告警保留 180 天详细记录，之后原子归档为按节点、UTC 月份、类别统计的计数；未恢复告警不删除。历史明细粒度会降低，不能从汇总还原。
- WAL 过大启动时立即尝试截断，失败一分钟重试；保留任务超时一分钟续跑，普通任务每日执行。磁盘剩余低于 1 GiB 或 5% 触发 Server 告警，支持现有 Webhook。
- 每次默认目录备份成功并通过 quick_check 后清理旧的自动生成备份：最多保留 7 份、通常保留 30 天，至少保留最近 3 份（不足 3 份则全部保留）；自定义备份目录不清理。不会新增自动备份任务。Web 展示最近一次备份状态摘要，不开放备份目录权限。
- 旧库升级不自动停机或执行 VACUUM。需要物理回收时执行 `sudo monitorctl self-update` 后 `sudo monitorctl db-maintain`，先备份，停止 Server，检查独占和剩余空间，SQLite VACUUM 并启用增量回收，恢复 WAL 并校验后重启。要求至少约 2 倍数据库大小加 64 MiB 的额外空间（备份占用另计）。磁盘紧张先扩大空间或把恢复点移到外部磁盘，不手动删 WAL。

## V0.9.19.2 存储架构与升级

- 实时 5 秒采集保持不变。每节点完整信息保存于 node_latest，历史行只保留资源数值和必要网络计数。原始 24 小时、1 分钟 7 天、5 分钟 30 天、1 小时 365 天；汇总保留样本数、加权平均、最大值和最小值。旧原始数据事务化迁移，过程可重试。超过 365 天资源汇总按保留规则过期。
- 每日与每月流量账本保持独立、不重算；历史流量图使用 15 分钟账本，缺失账本的旧采样另存估计值。边界按 15 分钟归属，不等同于原来首样本基准。365 天详情资源曲线对应的流量仍为最近 30 天。
- 升级备份：不超过 512 MiB 尝试在线备份（120 秒预算），大库优先停服一致性复制（900 秒预算），显示进度，完整性检查后 gzip 快速压缩并逐字节哈希验证。升级同版本（相同二进制）跳过，维护锁防并发。备份目录中仅清理超过 24 小时、lsof 确认未打开的特定残留文件，并且只有新备份成功后才清理。手工 `monitorctl backup` 默认仍输出普通 SQLite 文件。
- `.db.gz` 恢复：先在独立目录解压 `gzip -dc snapshot.db.gz > restored.db`，执行 SQLite quick_check，核对恢复点，再停服按既有恢复流程替换（先另存当前数据库和 WAL；不要覆盖运行中数据库）。旧二进制不识别新的资源汇总，因此降级如需完整旧格式历史，必须用升级前的恢复点；新版继续运行的数据不能用旧备份无损回退。
- 主数据库已分配的文件空间不会自动全部缩小。旧库历史迁移完成后，再运行 `sudo monitorctl db-maintain`，有足够磁盘空间才执行离线压缩。

## V0.9.19.3 轻量化与存储策略

- 实时状态仍每5秒采集，内存优先；完整节点状态每60秒写入数据库、兼容快照每5分钟保存。流量基准、每日与15分钟增量、认证和分钟在线率事务化提交，不能为了减少写入而延迟流量账本。硬崩溃可能丢失尚未落盘的资源汇总，不会丢失已提交的流量。
- Web 设置 → 存储维护：极简（无新资源历史）、轻量（内存汇总5分钟，默认30天）、完整（5秒、分钟、5分钟、小时分级，默认365天）；可全局或按节点选择，保留1–365天。新记录按 UTC 日尾+保留天数过期，延迟最多一天。切换只影响新数据，既有历史仍按记录时保留策略及旧版365天规则处理，不自动清空。此前已经被旧版归档的原始心跳无法精确恢复。
- 默认数据库有效页+WAL软上限256 MiB，备份目录软上限512 MiB。超限或低磁盘（可用小于1 GiB或5%）暂停非必要历史，30秒检查并自动恢复。不是硬磁盘配额；流量/心跳/配置/告警仍需写入，旧库迁移可能暂时超过上限，WAL和恢复点也会占用空间。不会强删已有历史来满足预算。旧库迁移未完成时新资源历史可能暂时暂停；可适当提高软上限。备份预算在创建并验证新备份后执行，至少保留三个托管恢复点，不删除手工备份；若仍超额显示警告。
- 实际数据表与索引页面统计通过 SQLite dbstat 按需查询（若引擎不支持则提示不可用）；物理压缩依然使用 sudo monitorctl db-maintain。新表的历史不能被旧版程序完整读取，降级需提前保留已验证的旧格式备份。

## V0.9.20 Web 界面优化

统一现有玻璃、深色、浅色主题的导航、卡片、按钮和资源颜色；首页提供手动刷新及在线/离线筛选，保留原分组/收藏/自定义卡片/排序；详情显示资源进度条；历史趋势按选定时间范围绘制高清画布、平均值与区间峰值，长时间缺测不连线；365天资源趋势与最多30天的流量查询区分标注。存储维护分为容量概览、策略选择、实际表空间、长期流量四个独立区域，模式卡片复用原保存接口。登录、初始化和改密页面采用统一视觉样式。无外部运行时 UI 依赖，不改变 V0.9.19.3 数据库及流量逻辑。CI 增加真实 Chromium 桌面与移动视口、三主题和交互回归；测试使用模拟 API，不接触正式数据。

## V0.9.21 首页体验

顶部设置右侧搜索图标按需展开，关闭/ESC 清除关键词，不保留不可见过滤；移除首页全部分组下拉框，保留分组配置和原分组展示。新增在线比例、在线节点速率汇总及各节点按配置时区的本月采样流量之和（共享链路可能重复），状态汇总可点击筛选。资源卡片按资源、网络、流量和套餐分区；微趋势仅缓存本次浏览最近24次采样，不写数据库。异常优先为可选的组内排序，不改变服务端顺序。沿用 V0.9.19.3 轻量存储和流量逻辑。
