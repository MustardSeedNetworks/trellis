#!/bin/sh
# Stops and disables trellisd.service on a real removal, not an upgrade: dpkg
# says "remove" or "purge", rpm says 0.
case "$1" in
0 | remove | purge) ;;
*) exit 0 ;;
esac
if [ -d /run/systemd/system ]; then
    systemctl disable --now trellisd-update.timer trellisd-update.path >/dev/null 2>&1 || true
    systemctl disable --now trellisd.service >/dev/null 2>&1 || true
fi
exit 0
