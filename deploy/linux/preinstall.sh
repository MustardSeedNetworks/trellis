#!/bin/sh
# Creates the account trellisd.service runs as (ADR-0015).
set -e
if ! getent group trellis >/dev/null; then
    groupadd --system trellis
fi
if ! getent passwd trellis >/dev/null; then
    useradd --system --gid trellis --home-dir /var/lib/trellis --no-create-home \
        --shell /usr/sbin/nologin --comment "Trellis Wi-Fi survey daemon" trellis
fi

# Notes how the operator has the units, for service-units.sh once the new files are
# there. A note that is left is from an installation that was cut off, and still counts.
# dpkg passes a word, rpm the number of versions that there will be.
NOTE=/run/trellisd.before-install
case "${1:-}" in
    1 | install) : >"$NOTE" ;;
    *)
        if [ ! -e "$NOTE" ]; then
            for unit in trellisd.service trellisd-update.timer trellisd-update.path trellisd-update-boot.timer; do
                [ -e "/usr/lib/systemd/system/$unit" ] || continue
                enabled=$(systemctl is-enabled "$unit" 2>/dev/null) || true
                active=$(systemctl is-active "$unit" 2>/dev/null) || true
                echo "$unit ${enabled:-unknown} ${active:-unknown}"
            done >"$NOTE"
        fi
        ;;
esac

exit 0
