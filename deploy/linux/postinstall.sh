#!/bin/sh
# Migrates an operator's surveys from the old user unit's store, then enables
# and starts trellisd.service (ADR-0015). Nothing here needs a terminal step
# afterwards.
#
# dpkg passes a word ("configure"); rpm passes a number and runs the old
# package's %preun after this script on an upgrade, so on rpm the service is
# started by posttrans instead, once that has run.
set -e

/usr/bin/trellisd migrate-data ||
    echo "Trellis could not migrate surveys from a home directory; see the message above." >&2

case "$1" in
[0-9]*) ;;
*) /usr/share/trellis/start-service.sh ;;
esac

cat <<'MSG'
Trellis is installed as the trellisd service, which starts with the computer.
Open https://127.0.0.1:8446 on this computer; the setup page says where the
one-time setup code is.
MSG
exit 0
