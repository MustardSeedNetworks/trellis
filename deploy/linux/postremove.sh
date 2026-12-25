#!/bin/sh
# dpkg takes back an upgrade that failed after preinstall.sh. The next one notes afresh
# how the operator has the units.
if [ "$1" = abort-upgrade ]; then
    rm -f /run/trellisd.before-install
fi

# A plain removal keeps the surveys in /var/lib/trellis. dpkg's purge deletes
# them and the trellis account (ADR-0015). rpm has no purge, so an rpm
# removal always keeps them.
if [ "$1" = purge ]; then
    rm -rf /var/lib/trellis
    # What the updater keeps beside the data, copies of it included: only its exact
    # names, only root's own and no links, and nothing that is, or has in it, another
    # file system or a bind mount. Where the mounts cannot be read, nothing is deleted.
    updater_files() {
        LC_ALL=C find /var/lib -regextype posix-extended -mindepth 1 -maxdepth 1 -user 0 \
            \( -type d -regex '.*/\.trellisd-(rollback|moving|updating|update-([A-Z2-7]{26}|[0-9]{1,10}|replaced-data(\.new)?)|taken-[0-9a-f]{16}-old)' \
            -o -type f -regex '.*/\.(trellisd-taken-[0-9a-f]{16}|\.trellisd-taken-[0-9a-f]{16}\.tmp-[A-Z2-7]{26})' \) "$@"
    }
    updater_files -exec grep -q / /proc/self/mountinfo \; \
        ! -exec grep -q ' {}[/ ]' /proc/self/mountinfo \; \
        -exec rm -rf --one-file-system --preserve-root=all {} + || true
    left=$(updater_files -print) || true
    if [ -n "$left" ]; then
        echo "warning: could not delete all the updater kept; look at these and delete them yourself:" >&2
        echo "$left" >&2
    fi
    if getent passwd trellis >/dev/null; then userdel trellis; fi
    if getent group trellis >/dev/null; then groupdel trellis; fi
elif [ "$1" = remove ] || [ "$1" = 0 ]; then
    echo "Trellis removed. Surveys in /var/lib/trellis are kept unless the package is purged."
fi
if [ -d /run/systemd/system ]; then
    systemctl daemon-reload || true
fi
exit 0
