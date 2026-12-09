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
grep -Fq 'VERSION="${MONITOR_VERSION:-v0.9.21.1}"' scripts/openwrt-agentctl
grep -Fq 'START_OK=false' scripts/openwrt-agentctl
echo "monitorctl command and installation smoke checks passed"
