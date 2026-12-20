#!/bin/sh
# Enables trellisd.service and starts it, or restarts it on an upgrade. Skips
# quietly where systemd is not running, such as a container build.
[ -d /run/systemd/system ] || exit 0
systemctl daemon-reload
systemctl enable trellisd.service >/dev/null 2>&1
if systemctl is-active --quiet trellisd.service; then
    systemctl restart trellisd.service
else
    systemctl start trellisd.service
fi
