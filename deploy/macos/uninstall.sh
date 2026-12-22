#!/bin/bash
#
# Remove the Trellis.app that the .pkg installed.
#
# Surveys live in the operator's own data directory, so this never touches
# them (ADR-0007: no package operation deletes a survey). Delete
# "~/Library/Application Support/Trellis" by hand to remove them too. If you
# added Trellis to Login Items, remove it in System Settings > General.
#
# Usage:
#   sudo ./uninstall.sh
#   sudo /Applications/Trellis.app/Contents/Resources/uninstall.sh
#
set -euo pipefail

APP="/Applications/Trellis.app"
PKG_ID="net.mustardseed.trellis.pkg"
TRUST_PKG_ID="net.mustardseed.trellis.trust.pkg"

if [ "$(id -u)" -ne 0 ]; then
    echo "uninstall.sh must run as root:  sudo $0" >&2
    exit 1
fi

# trellisd has no Dock icon or window to quit it by (LSUIElement), and a
# running copy would keep serving from the deleted bundle.
killall -TERM trellisd 2>/dev/null || true

# Remove the trust the installer's "Trust Trellis's certificate" choice added,
# while the binary that can do it is still here. Root recorded each certificate
# it trusted, one directory per account; trellisd removes trust by those bytes
# (checked to be Trellis's own), never by a copy in a user's data directory.
RECORDS="/Library/Application Support/Trellis/trust"
if [ -d "$RECORDS" ] && [ -x "$APP/Contents/MacOS/trellisd" ]; then
    for dir in "$RECORDS"/*/; do
        [ -d "$dir" ] || continue
        account="$(basename "$dir")"
        "$APP/Contents/MacOS/trellisd" install-ca --uninstall --for-user "$account" ||
            echo "The certificate trusted for $account was not removed from the System keychain; remove the trellisd entry in Keychain Access." >&2
    done
fi
rm -rf "/Library/Application Support/Trellis"

rm -rf "$APP"
# The link the installer made, and not a file someone else put there.
if [ "$(readlink /usr/local/bin/trellisd)" = "$APP/Contents/MacOS/trellisd" ]; then
    rm -f /usr/local/bin/trellisd
fi
pkgutil --forget "$PKG_ID" >/dev/null 2>&1 || true
pkgutil --forget "$TRUST_PKG_ID" >/dev/null 2>&1 || true

echo "Trellis removed. Surveys in ~/Library/Application Support/Trellis were left in place."
