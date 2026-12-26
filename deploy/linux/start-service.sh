#!/bin/sh
# Enables trellisd.service and (re)starts it with a fresh setup code, then
# prints the first-run link (FR-F3). Skips quietly where systemd is not
# running, such as a container build.
[ -d /run/systemd/system ] || exit 0
systemctl daemon-reload
systemctl enable trellisd.service >/dev/null 2>&1
# The daily update run and the Install trigger exit before any network call
# unless an administrator asked or turned automatic installs on, so both are
# always enabled. Settings > Updates and `trellisd update --mode` choose.
systemctl enable --now trellisd-update.timer >/dev/null 2>&1 || true
# The service starts this one. enable only adds links; reenable makes them match
# the [Install] section of the unit installed now.
systemctl reenable trellisd-update.path >/dev/null 2>&1 || true
# Finishes an update that a power failure cut off, after the next boot. Not
# started now: it would run at once, in the middle of this installation.
systemctl enable trellisd-update-boot.timer >/dev/null 2>&1 || true
systemctl stop trellisd.service
# The service writes its code as it starts, under its own account; reset
# removes any old one first so the link below is the one the service accepts.
/usr/bin/trellisd setup reset
systemctl start trellisd.service

# `systemctl start` returns before the service can refuse to run, so watch it for
# a moment before saying that it is there.
i=0
while [ "$i" -lt 5 ]; do
    if ! systemctl is-active --quiet trellisd.service; then
        echo "Trellis is installed, but its service is not running:"
        journalctl --unit=trellisd.service --lines=4 --output=cat --no-pager
        # The package is installed as it should be. A failed script would leave
        # it half-configured, and every later apt run would fail on it.
        exit 0
    fi
    i=$((i + 1))
    sleep 1
done

status=0
link=$(/usr/bin/trellisd setup link --wait 30s) || status=$?
case "$status" in
0) printf 'Finish setting up Trellis in a browser on this computer:\n  %s\n' "$link" ;;
3) echo "Trellis is set up. Sign in at https://localhost:8446" ;;
*) echo "Open https://localhost:8446 on this computer; the setup page says where the one-time setup code is." ;;
esac
exit 0
