#!/bin/sh
# A plain removal keeps the surveys in /var/lib/trellis. dpkg's purge deletes
# them and the trellis account (ADR-0015). rpm has no purge, so an rpm
# removal always keeps them.
if [ "$1" = purge ]; then
    rm -rf /var/lib/trellis
    # What the updater keeps beside the data, copies of it included.
    rm -rf /var/lib/.trellisd-rollback /var/lib/.trellisd-update-* /var/lib/.trellisd-taken-* /var/lib/.trellisd-moving /var/lib/.trellisd-updating
    if getent passwd trellis >/dev/null; then userdel trellis; fi
    if getent group trellis >/dev/null; then groupdel trellis; fi
elif [ "$1" = remove ] || [ "$1" = 0 ]; then
    echo "Trellis removed. Surveys in /var/lib/trellis are kept unless the package is purged."
fi
if [ -d /run/systemd/system ]; then
    systemctl daemon-reload || true
fi
exit 0
