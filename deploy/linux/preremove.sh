#!/bin/sh
# Stops and disables trellisd.service on a real removal, not an upgrade: dpkg
# says "remove" or "purge", rpm says 0.
case "$1" in
0 | remove | purge) ;;
*) exit 0 ;;
esac

# Only the installed program can finish an update that was cut off, and without
# that the data may be no use to a later install. So this comes first, while
# everything still runs. The program says how to finish it, and how to remove
# Trellis all the same. It exits 3 only for that: one that cannot answer could not
# finish the update either, so the removal goes ahead.
if [ -x /usr/bin/trellisd ]; then
    # No update may start between the answer and the removal.
    waiting=
    for unit in trellisd-update.timer trellisd-update.path trellisd-update-boot.timer; do
        if systemctl is-active --quiet "$unit" 2>/dev/null; then
            waiting="$waiting $unit"
            systemctl stop "$unit" || true
        fi
    done
    unfinished=0
    /usr/bin/trellisd update --unfinished || unfinished=$?
    if [ "$unfinished" -eq 3 ]; then
        for unit in $waiting; do
            systemctl start "$unit" || true
        done
        echo "Trellis was not removed." >&2
        # dnf takes iperf3 along as an unused dependency even so.
        if [ "$1" = 0 ]; then
            echo "dnf may still remove iperf3, which Trellis needs. If it does, run: sudo dnf install iperf3" >&2
        fi
        exit 1
    fi
fi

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
