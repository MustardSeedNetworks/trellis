#!/bin/sh
# Offers the one optional step after install, and changes nothing itself
# (ADR-0007): the certificate is trusted from the browser, on the computer
# that browses, so nothing here needs root or the operator's data directory.
cat <<'MSG'
Trellis is installed. Start it once (trellisd, or systemctl --user start
trellisd) and open https://127.0.0.1:8446. If the browser warns the connection
is not private, open Settings > Daemon > Trust this certificate (or the link
under the sign-in form) and install the download.
MSG
exit 0
