#!/usr/bin/env bash
# Non-destructive smoke checks for the lifecycle wrapper.
set -euo pipefail
cd "$(dirname "$0")/.."

bash -n scripts/monitorctl scripts/install-release.sh scripts/upgrade.sh scripts/backup.sh scripts/maintain-db.sh scripts/rebind-agent.sh
help_output="$(bash scripts/monitorctl --help)"
[[ "$help_output" == *"install server"* ]]
[[ "$help_output" == *"install agent"* ]]
[[ "$help_output" == *"uninstall server|agent"* ]]
[[ "$help_output" == *"self-update"* ]]

version_output="$(MONITOR_VERSION=v9-test bash scripts/monitorctl version)"
[[ "$version_output" == *"v9-test"* ]]
if bash scripts/monitorctl install invalid >/dev/null 2>&1;then
 echo "invalid role was accepted" >&2
 exit 1
fi
if bash scripts/monitorctl unsupported >/dev/null 2>&1;then
 echo "unsupported command was accepted" >&2
 exit 1
fi

# This regression previously created server.env with MONITOR_LISTEN alone,
# preventing generation of the required secrets on a clean installation.
grep -q 'MONITOR_AGENT_TOKEN=%s' scripts/install-release.sh
grep -q 'MONITOR_ADMIN_TOKEN=%s' scripts/install-release.sh
grep -q 'MONITOR_LISTEN=127.0.0.1:%s' scripts/install-release.sh
grep -q "systemctl restart monitor-agent.service" scripts/rebind-agent.sh
! grep -q "rm -rf /var/lib/monitor" scripts/rebind-agent.sh
grep -Fq 'if ! systemctl restart "monitor-$MODE.service"; then HEALTH_OK=false; fi' scripts/upgrade.sh
grep -Fq 'previous binary restored but service restart failed' scripts/upgrade.sh
grep -Fq 'RESTART_AGENT=true' scripts/upgrade.sh
grep -Fq 'ROLLBACK_OK=false' scripts/upgrade.sh
grep -Fq 'VERSION="$(resolve_release)"' scripts/openwrt-agentctl
grep -Fq 'START_OK=false' scripts/openwrt-agentctl
echo "monitorctl command and installation smoke checks passed"

# Exercise status with a non-privileged reader: unit content is inaccessible,
# but systemd exposes LoadState/ActiveState over its normal query API.
TMP_TEST="$(mktemp -d)";trap 'rm -rf "$TMP_TEST"' EXIT
cat > "$TMP_TEST/systemctl" <<'EOF'
#!/usr/bin/env bash
case "$1:$2" in
 show:monitor-server.service) echo loaded;;
 show:monitor-agent.service) echo not-found;;
 is-active:monitor-server.service) echo active;;
 *) exit 1;;
esac
EOF
chmod +x "$TMP_TEST/systemctl"
status="$(PATH="$TMP_TEST:$PATH" bash scripts/monitorctl status)"
[[ "$status" == *"server   active"* && "$status" == *"agent    未安装"* ]]
# Run the isolated provisioning function with mocked systemctl, never touch /etc.
source <(sed -n '/^# BEGIN STABILITY PROVISION$/,/^# END STABILITY PROVISION$/p' scripts/upgrade.sh)
systemctl(){
 if [[ "$1" == daemon-reload ]];then [[ "${FAIL_RELOAD:-0}" == 0 ]];return;fi
 case "$4" in
  FragmentPath) echo /etc/systemd/system/monitor-agent.service;;
  User) echo "${MOCK_USER:-monitor-agent}";;
  StateDirectory) echo "${MOCK_STATE:-}";;
  *) return 1;;
 esac
}
STATE_DROPIN_CREATED=false
provision_agent_state "$TMP_TEST/drop/90-monitor-stability.conf" "$TMP_TEST/absent"
[[ "$STATE_DROPIN_CREATED" == true ]]
grep -Fxq "StateDirectory=monitor-agent" "$TMP_TEST/drop/90-monitor-stability.conf"
grep -Fxq "StateDirectoryMode=0700" "$TMP_TEST/drop/90-monitor-stability.conf"
STATE_DROPIN_CREATED=false
provision_agent_state "$TMP_TEST/drop/90-monitor-stability.conf" "$TMP_TEST/absent"
[[ "$STATE_DROPIN_CREATED" == false ]]
MOCK_USER=custom provision_agent_state "$TMP_TEST/custom/90-monitor-stability.conf" "$TMP_TEST/absent"
[[ ! -e "$TMP_TEST/custom" ]]
MOCK_STATE=custom-state provision_agent_state "$TMP_TEST/existing/90-monitor-stability.conf" "$TMP_TEST/absent"
[[ ! -e "$TMP_TEST/existing" ]]
if FAIL_RELOAD=1 provision_agent_state "$TMP_TEST/fail/90-monitor-stability.conf" "$TMP_TEST/absent";then echo "reload failure accepted";exit 1;fi
[[ ! -e "$TMP_TEST/fail/90-monitor-stability.conf" && "$STATE_DROPIN_CREATED" == false ]]
echo "monitorctl status and Agent state migration checks passed"

# Isolated stable resolution tests, no network or system changes.
source <(sed -n '/^# BEGIN RELEASE RESOLUTION$/,/^# END RELEASE RESOLUTION$/p' scripts/monitorctl)
REPO=https://github.com/sockc/Monitor
REQUESTED_VERSION=
curl(){ printf '%s' "${MOCK_RELEASE_URL:-https://github.com/sockc/Monitor/releases/tag/v0.9.30}"; }
[[ "$(resolve_version)" == v0.9.30 ]]
[[ "$(REQUESTED_VERSION=v0.9.28 resolve_version)" == v0.9.28 ]]
if REQUESTED_VERSION=../invalid resolve_version;then exit 1;fi
if MOCK_RELEASE_URL=https://github.com/sockc/Monitor/releases/tag/v0.9.30-rc1 resolve_version;then exit 1;fi
if MOCK_RELEASE_URL=https://example.com/releases/tag/v0.9.30 resolve_version;then exit 1;fi
echo "Linux stable release resolution passed"

grep -Fq 'MANAGER_HASH=' scripts/install-release.sh
grep -Fq 'mv -f "$MANAGER_STAGE" /usr/local/bin/monitorctl' scripts/install-release.sh
