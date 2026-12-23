#!/bin/sh
# A plain removal keeps the surveys in /var/lib/trellis. dpkg's purge deletes
# them and the trellis account (ADR-0015). rpm has no purge, so an rpm
# removal always keeps them.
if [ "$1" = purge ]; then
    rm -rf /var/lib/trellis
    # What the updater keeps beside the data, copies of it included: only its exact
    # names, only root's own and no links, and nothing on another file system.
    LC_ALL=C find /var/lib -regextype posix-extended -mindepth 1 -maxdepth 1 -user 0 \
        \( -type d -regex '.*/\.trellisd-(rollback|moving|updating|update-([A-Z2-7]{26}|[0-9]{1,10})|taken-[0-9a-f]{16}-old)' \
        -o -type f -regex '.*/\.trellisd-taken-[0-9a-f]{16}' \) \
        -exec rm -rf --one-file-system --preserve-root=all {} + ||
        echo "warning: could not delete everything the updater kept in /var/lib (shown above)" >&2
    if getent passwd trellis >/dev/null; then userdel trellis; fi
    if getent group trellis >/dev/null; then groupdel trellis; fi
elif [ "$1" = remove ] || [ "$1" = 0 ]; then
    echo "Trellis removed. Surveys in /var/lib/trellis are kept unless the package is purged."
fi
if [ -d /run/systemd/system ]; then
    systemctl daemon-reload || true
fi
exit 0
