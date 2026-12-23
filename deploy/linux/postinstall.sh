#!/bin/sh
# Migrates an operator's surveys from the old user unit's store, then enables
# and starts trellisd.service (ADR-0015), which prints the first-run link.
# Nothing here needs a terminal step afterwards.
#
# dpkg passes a word ("configure"); rpm passes a number and runs the old
# package's %preun after this script on an upgrade, so on rpm the service is
# started by posttrans instead, once that has run.
set -e

# dpkg calls this when preremove.sh refused the removal. Nothing was stopped,
# and starting the service again would run it on a half-finished update.
if [ "${1:-}" = abort-remove ]; then
    exit 0
fi

/usr/bin/trellisd migrate-data ||
    echo "Trellis could not migrate surveys from a home directory; see the message above." >&2

echo "Trellis is installed as the trellisd service, which starts with the computer."
case "$1" in
[0-9]*) ;;
*) /usr/share/trellis/start-service.sh ;;
esac
exit 0
