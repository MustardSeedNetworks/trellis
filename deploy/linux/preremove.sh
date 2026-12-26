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
# Trellis all the same. It exits 3 when an update or a rollback is unfinished and 4
# when it cannot tell. With any other status it does not work, and could not
# finish an update either, so the removal goes ahead.
if [ -x /usr/bin/trellisd ]; then
    # The checks stop here so that no update starts between the answer and the
    # removal. Until that goes ahead, every way out of here starts them again.
    stopped=
    start_again() {
        for unit in $stopped; do
            systemctl start "$unit" ||
                echo "warning: could not start $unit again; run: sudo systemctl start $unit" >&2
        done
    }
    trap start_again EXIT
    trap 'exit 1' HUP INT TERM
    for unit in trellisd-update.timer trellisd-update.path trellisd-update-boot.timer; do
        if systemctl is-active --quiet "$unit" 2>/dev/null; then
            stopped="$stopped $unit"
            systemctl stop "$unit" || true
        fi
    done
    unfinished=0
    HOME=/var/lib/trellis /usr/bin/trellisd update --unfinished || unfinished=$?
    case $unfinished in
    0) ;;
    3 | 4)
        echo "Trellis was not removed." >&2
        if [ "$unfinished" -eq 4 ]; then
            echo "If what it says above does not help, this removes Trellis without asking: sudo chmod a-x /usr/bin/trellisd, then remove it again. To keep Trellis after all, run: sudo chmod a+x /usr/bin/trellisd" >&2
        fi
        # dnf takes iperf3 along as an unused dependency even so.
        if [ "$1" = 0 ]; then
            echo "dnf may still remove iperf3, which Trellis needs. If it does, run: sudo dnf install iperf3" >&2
        fi
        exit 1
        ;;
    *)
        echo "warning: Trellis could not be asked about an unfinished update (status $unfinished), so it could not finish one either. Removing it all the same." >&2
        ;;
    esac
    trap - EXIT HUP INT TERM
fi

# Take the certificate out of the system trust store while the binary that knows
# how is still here. A certificate that was never trusted is not an error.
if [ -x /usr/bin/trellisd ]; then
    /usr/bin/trellisd install-ca --uninstall ||
        echo "warning: Trellis's certificate may still be trusted (reason above); delete trellis-root.* from /usr/local/share/ca-certificates (or /etc/pki/ca-trust/source/anchors), then run update-ca-certificates (or update-ca-trust)" >&2
fi
if command -v systemctl >/dev/null 2>&1; then
    systemctl disable --now trellisd-update.timer trellisd-update.path trellisd-update-boot.timer >/dev/null 2>&1 || true
    systemctl disable --now trellisd.service >/dev/null 2>&1 || true
fi
exit 0
