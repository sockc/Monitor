#!/bin/sh
set -eu
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT HUP INT TERM
cat > "$TMP/uname" <<'EOF'
#!/bin/sh
printf '%s\n' "$FAKE_ARCH"
EOF
chmod +x "$TMP/uname"
export PATH="$TMP:$PATH"
for script in scripts/install-openwrt.sh scripts/openwrt-agentctl; do
 for pair in aarch64:arm64 arm64:arm64 x86_64:amd64 amd64:amd64 armv7l:armv7 armv7:armv7; do
  FAKE_ARCH="${pair%:*}"; export FAKE_ARCH
  [ "$(sh "$script" --architecture)" = "${pair#*:}" ]
 done
 for FAKE_ARCH in mips mipsel armv5tel armv6l i686 riscv64; do
  export FAKE_ARCH
  if sh "$script" --architecture >/dev/null 2>&1; then echo "Unexpected ABI $FAKE_ARCH" >&2; exit 1; fi
 done
done
echo "OpenWrt architecture detection passed"

# Resolve the stable tag without touching a real router or network.
# shellcheck disable=SC1090
sed -n '/^# BEGIN RELEASE RESOLUTION$/,/^# END RELEASE RESOLUTION$/p' scripts/openwrt-agentctl > "$TMP/resolve.sh"
. "$TMP/resolve.sh"
download(){ [ "$1" = "https://api.github.com/repos/sockc/Monitor/releases/latest" ]; }
cat > "$TMP/jsonfilter" <<'EOF'
#!/bin/sh
case "$4" in
 '@.tag_name') printf '%s\n' "${FAKE_TAG:-v0.9.30}";;
 '@.draft') echo "${FAKE_DRAFT:-false}";;
 '@.prerelease') echo "${FAKE_PRE:-false}";;
 *) exit 1;;
esac
EOF
chmod +x "$TMP/jsonfilter"
unset MONITOR_VERSION
[ "$(resolve_release)" = v0.9.30 ]
[ "$(MONITOR_VERSION=v0.9.28 resolve_release)" = v0.9.28 ]
if MONITOR_VERSION='../bad' resolve_release;then exit 1;fi
if FAKE_PRE=true resolve_release;then exit 1;fi
if FAKE_DRAFT=true resolve_release;then exit 1;fi
if FAKE_TAG=v0.9.30-rc1 resolve_release;then exit 1;fi
echo "OpenWrt stable release resolution passed"

# Strict, unique manifest checks including duplicate and invalid hashes.
sed -n '/^# BEGIN VERIFIED ASSET$/,/^# END VERIFIED ASSET$/p' scripts/openwrt-agentctl > "$TMP/verify.sh"
. "$TMP/verify.sh"
printf 'test payload' > "$TMP/payload"
hash="$(sha256sum "$TMP/payload" | cut -d ' ' -f1)"
printf '%s  asset\n' "$hash" > "$TMP/SHA256SUMS"
verify_asset asset "$TMP/payload"
printf '%s  asset\n' "$hash" >> "$TMP/SHA256SUMS"
if verify_asset asset "$TMP/payload";then exit 1;fi
printf '%064d  asset\n' 0 > "$TMP/SHA256SUMS"
if verify_asset asset "$TMP/payload";then exit 1;fi
echo "OpenWrt asset verification passed"
