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
