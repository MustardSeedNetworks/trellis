#!/bin/sh
# Stops and disables trellisd.service on a real removal, not an upgrade: dpkg
# says "remove" or "purge", rpm says 0.
case "$1" in
0 | remove | purge) ;;
*) exit 0 ;;
esac
# Take the certificate out of the system trust store while the binary that knows
# how is still here. A certificate that was never trusted is not an error.
if [ -x /usr/bin/trellisd ]; then
    /usr/bin/trellisd install-ca --uninstall ||
        echo "warning: Trellis's certificate may still be trusted (reason above); delete trellis-root.* from /usr/local/share/ca-certificates (or /etc/pki/ca-trust/source/anchors), then run update-ca-certificates (or update-ca-trust)" >&2
fi
if [ -d /run/systemd/system ]; then
    systemctl disable --now trellisd-update.timer trellisd-update.path trellisd-update-boot.timer >/dev/null 2>&1 || true
    systemctl disable --now trellisd.service >/dev/null 2>&1 || true
fi
exit 0
