#!/bin/sh
# Enables trellisd.service and (re)starts it with a fresh setup code, then
# prints the first-run link (FR-F3). After an upgrade the units are as the operator
# had them. The postinstall passes the version that was there before. Where systemd does
# not run, such as in a system image that is being built, nothing is started: the units
# are enabled for the first boot.
SERVICE=trellisd
# shellcheck source=deploy/linux/service-units.sh
. /usr/share/trellis/service-units.sh
if ! command -v systemctl >/dev/null 2>&1; then
    rm -f "$NOTE"
    exit 0
fi
now=
if [ -d /run/systemd/system ]; then
    now=--now
    systemctl daemon-reload
fi
# Missing on dpkg only, if it finishes an upgrade after a restart.
[ -z "${1:-}" ] || note_again trellisd.service trellisd-update.timer trellisd-update.path trellisd-update-boot.timer
state=$(service_state)
keep_unit trellisd.service enable
# The daily update run and the Install trigger exit before any network call
# unless an administrator asked or turned automatic installs on, so a first
# install enables both. Settings > Updates and `trellisd update --mode` choose.
keep_unit trellisd-update.timer enable ${now:+--now}
# The service starts this one. enable only adds links; reenable makes them match
# the [Install] section of the unit installed now.
keep_unit trellisd-update.path reenable
# Finishes an update that was cut off. It runs at once when it is started, so
# that comes last.
keep_unit trellisd-update-boot.timer enable
if [ -z "$now" ]; then
    rm -f "$NOTE"
    exit 0
fi
if [ "$state" != start ]; then
    [ "$state" = masked ] || /usr/bin/trellisd setup reset
    say_state "$state"
    restart_timer trellisd-update-boot.timer
    rm -f "$NOTE"
    exit 0
fi
systemctl stop trellisd.service
# The service writes its code as it starts, under its own account; reset
# removes any old one first so the link below is the one the service accepts.
/usr/bin/trellisd setup reset
systemctl start trellisd.service
restart_timer trellisd-update-boot.timer
rm -f "$NOTE"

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
