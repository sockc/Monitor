#!/usr/bin/env bash
set -euo pipefail
[[ "${EUID}" -eq 0 ]] || { echo "root required";exit 1; }
MODE="${1:-}";[[ "$MODE" == server || "$MODE" == agent ]] || { echo "Usage: sudo bash upgrade.sh server|agent";exit 1; }
VERSION="${MONITOR_VERSION:-v0.9.30}"
ARCH="$(uname -m)";case "$ARCH" in x86_64)ARCH=amd64;;aarch64|arm64)ARCH=arm64;;*)exit 1;;esac
ROOT="https://github.com/sockc/Monitor/releases/download/$VERSION"
command -v flock >/dev/null || { echo "flock required" >&2;exit 1; }
exec 9>/run/lock/monitor-maintenance.lock
flock -n 9 || { echo "Monitor upgrade/maintenance already running" >&2;exit 1; }
T="$(mktemp -d)"
STOPPED=false
STATE_DROPIN_CREATED=false
STATE_DROPIN="/etc/systemd/system/monitor-agent.service.d/90-monitor-stability.conf"
# BEGIN STABILITY PROVISION
provision_agent_state(){
 local unit=monitor-agent.service dropin="$1" state="$2" dir fragment user configured perms
 dir="$(dirname "$dropin")"
 fragment="$(systemctl show "$unit" -p FragmentPath --value)" || return 1
 user="$(systemctl show "$unit" -p User --value)" || return 1
 configured="$(systemctl show "$unit" -p StateDirectory --value)" || return 1
 # Only adjust the original installer unit; never override custom settings.
 if [[ "$fragment" != /etc/systemd/system/monitor-agent.service || "$user" != monitor-agent ]];then echo "Custom Agent unit: stability journal remains as configured";return 0;fi
 if [[ -n "$configured" ]];then echo "Agent state directory already configured: $configured";return 0;fi
 if [[ -e "$state" || -L "$state" ]];then
  if [[ -L "$state" || ! -d "$state" || "$(stat -c %U "$state")" != monitor-agent || "$(stat -c %a "$state")" != 700 ]];then echo "Unsafe existing Agent state directory; local journal remains memory-only" >&2;return 0;fi
 fi
 if [[ -L "$dir" || -L "$dropin" || -e "$dropin" ]];then echo "Existing/custom Agent drop-in; not overwritten";return 0;fi
 if [[ ! -d "$dir" ]];then install -d -m 0755 "$dir" || return 1;fi
 perms="$(stat -c %a "$dir")" || return 1
 if [[ "$(stat -c %u "$dir")" != "$EUID" ]] || (( (8#$perms & 0022) != 0 ));then echo "Unsafe drop-in directory" >&2;return 1;fi
 local tmp;tmp="$(mktemp "$dir/.stability.XXXXXX")" || return 1
 if ! printf "[Service]\\nStateDirectory=monitor-agent\\nStateDirectoryMode=0700\\n" > "$tmp" || ! chmod 0644 "$tmp" || ! ln "$tmp" "$dropin";then rm -f "$tmp";return 1;fi
 rm -f "$tmp";STATE_DROPIN_CREATED=true
 if ! systemctl daemon-reload;then rm -f "$dropin";STATE_DROPIN_CREATED=false;systemctl daemon-reload || true;return 1;fi
 echo "Agent stability state directory configured (effective at restart)"
}
# END STABILITY PROVISION
cleanup(){ rc=$?;trap - EXIT
 if [[ "$STOPPED" == true ]];then systemctl start monitor-server.service || { echo "Server restart failed" >&2;rc=1; };fi
 rm -rf "$T";exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
echo "[1/5] Downloading $VERSION and verifying SHA256"
curl -fLsS --retry 3 "$ROOT/monitor-linux-$ARCH" -o "$T/monitor"
curl -fLsS --retry 3 "$ROOT/SHA256SUMS" -o "$T/SHA256SUMS"
(cd "$T";grep "monitor-linux-$ARCH$" SHA256SUMS | sed -E "s@[^[:space:]]*monitor-linux-$ARCH@monitor@" | sha256sum -c -)
chmod 755 "$T/monitor"
[[ "$("$T/monitor" -version)" == "$VERSION" ]] || { echo "Release version mismatch" >&2;exit 1; }
systemctl is-active --quiet "monitor-$MODE.service" || { echo "service not running" >&2;exit 1; }
# Direct callers must not replace a shared binary without the Server backup.
if [[ "$MODE" == agent ]] && systemctl cat monitor-server.service >/dev/null 2>&1;then
 echo "Server unit is present; use sudo monitorctl upgrade server for shared-binary backup and restart" >&2;exit 1
fi
if cmp -s "$T/monitor" /usr/local/bin/monitor;then echo "Already installed: $VERSION; no backup or restart needed";exit 0;fi
echo "[2/5] Verified database backup (Server only)"
if [[ "$MODE" == server ]];then
 SCRIPT="$(dirname "$0")/backup.sh"
 if [[ ! -f "$SCRIPT" ]];then echo "Run a database backup before upgrading" >&2;exit 1;fi
 # Large SQLite databases are particularly prone to online-backup restarts.
 # Prefer an explicitly reported offline snapshot for > 512 MiB, or fall
 # back after a bounded online attempt. Never bypass a failed backup.
 DB=/var/lib/monitor/monitor.db
 [[ -f "$DB" ]] || exit 1
 command -v lsof >/dev/null || { echo "lsof required for offline backup safety" >&2;exit 1; }
 SIZE=$(stat -c %s "$DB")
 if [[ "$SIZE" -le 536870912 ]] && MONITOR_BACKUP_TIMEOUT=120 MONITOR_BACKUP_COMPRESS=1 bash "$SCRIPT";then
  echo "Online backup verified"
 else
  echo "Large database or online backup failed; stopping Server for consistent backup"
  STOPPED=true
  systemctl stop monitor-server.service
  if lsof "$DB" "$DB-wal" "$DB-shm" 2>/dev/null;then echo "Database still open; upgrade refused" >&2;exit 1;fi
  MONITOR_BACKUP_TIMEOUT=900 MONITOR_BACKUP_COMPRESS=1 MONITOR_BACKUP_OFFLINE=1 bash "$SCRIPT"
 fi
fi
echo "[3/5] Installing verified binary"
if [[ "$(printf '%s\n' v0.9.23 "$VERSION" | sort -V | head -1)" == v0.9.23 ]] && systemctl is-active --quiet monitor-agent.service;then
 provision_agent_state "$STATE_DROPIN" /var/lib/monitor-agent || { echo "Agent state provisioning failed; binary unchanged" >&2;exit 1; }
fi
cp -p /usr/local/bin/monitor "$T/previous"
install -m 0755 "$T/monitor" /usr/local/bin/monitor.new
mv -f /usr/local/bin/monitor.new /usr/local/bin/monitor
echo "[4/5] Restarting services"
HEALTH_OK=true
if ! systemctl restart "monitor-$MODE.service"; then HEALTH_OK=false; fi
if [[ "$MODE" == server && "$HEALTH_OK" == true ]];then STOPPED=false;fi
# Shared binary: include an already-running Agent in the same rollback boundary.
RESTART_AGENT=false
if [[ "$MODE" == server ]] && systemctl is-active --quiet monitor-agent.service;then
 RESTART_AGENT=true
 if ! systemctl restart monitor-agent.service;then HEALTH_OK=false;fi
fi
sleep 3
echo "[5/5] Verifying health; rollback on failure"
if [[ "$MODE" == server ]]; then
 PORT="${MONITOR_HEALTH_PORT:-}"
 if [[ -z "$PORT" ]]; then
   PORT="$(systemctl cat monitor-server.service | sed -nE 's/.*-listen 127[.]0[.]0[.]1:([0-9]+).*/\1/p' | tail -1)"
 fi
 if [[ -z "$PORT" && -f /etc/monitor/server.env ]]; then
   PORT="$(sed -nE 's/^MONITOR_LISTEN=127[.]0[.]0[.]1:([0-9]+)$/\1/p' /etc/monitor/server.env | tail -1)"
 fi
 PORT="${PORT:-8090}"
 curl -fsS --max-time 3 "http://127.0.0.1:$PORT/healthz" >/dev/null || HEALTH_OK=false
fi
if [[ "$RESTART_AGENT" == true ]] && ! systemctl is-active --quiet monitor-agent.service;then HEALTH_OK=false;fi
if ! systemctl is-active --quiet "monitor-$MODE.service" || [[ "$HEALTH_OK" != true ]]; then
 install -m 0755 "$T/previous" /usr/local/bin/monitor.rollback
 mv -f /usr/local/bin/monitor.rollback /usr/local/bin/monitor
 ROLLBACK_OK=true
 if [[ "$STATE_DROPIN_CREATED" == true ]];then
  rm -f "$STATE_DROPIN" || ROLLBACK_OK=false
  systemctl daemon-reload || ROLLBACK_OK=false
 fi
 if ! systemctl restart "monitor-$MODE.service"; then ROLLBACK_OK=false;fi
 if [[ "$RESTART_AGENT" == true ]] && ! systemctl restart monitor-agent.service;then ROLLBACK_OK=false;fi
 if [[ "$ROLLBACK_OK" != true ]];then echo "Upgrade failed; previous binary restored but service restart failed" >&2;exit 1;fi
 STOPPED=false
 echo "Upgrade failed; binary rolled back" >&2
 exit 1
fi
echo "Updated to $VERSION"
