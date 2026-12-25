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
KEYCHAIN="/Library/Keychains/System.keychain"
if [ -d "$RECORDS" ] && [ -x "$APP/Contents/MacOS/trellisd" ]; then
    for dir in "$RECORDS"/*/; do
        [ -d "$dir" ] || continue
        account="$(basename "$dir")"
        echo "macOS may now ask for an administrator's password, in a window on this Mac's screen, to remove the certificate trusted for $account. If nobody answers within 5 minutes, the rest of Trellis is still removed, and the last lines here say how to remove the certificate."
        "$APP/Contents/MacOS/trellisd" install-ca --uninstall --for-user "$account" || true
    done
fi

rm -rf "$APP"
# The link the installer made, and not a file someone else put there.
if [ "$(readlink /usr/local/bin/trellisd)" = "$APP/Contents/MacOS/trellisd" ]; then
    rm -f /usr/local/bin/trellisd
fi
pkgutil --forget "$PKG_ID" >/dev/null 2>&1 || true
pkgutil --forget "$TRUST_PKG_ID" >/dev/null 2>&1 || true

echo "Trellis removed. Surveys in ~/Library/Application Support/Trellis were left in place."

# A record that is still here names a certificate that could not be removed.
left=false
for record in "$RECORDS"/*/trusted-root.crt; do
    [ -f "$record" ] || continue
    hash="$(openssl x509 -in "$record" -noout -fingerprint -sha256 | sed 's/.*=//; s/://g')" || true
    if [ -z "$hash" ]; then
        echo "This Mac may still trust a certificate \"trellisd\": $record cannot be read. Open Keychain Access on this Mac, choose System, and delete every \"trellisd\" there." >&2
        left=true
    elif security find-certificate -a -Z "$KEYCHAIN" | grep -F "$hash" >/dev/null; then
        echo "Trellis's certificate \"trellisd\" (SHA-256 $hash) is still in this Mac's System keychain, and may still be trusted." >&2
        echo "To remove it, run this in Terminal on this Mac, not over ssh, and enter an administrator's password in the window macOS opens:" >&2
        # Trust that is gone already is no reason to stop; any other failure is.
        cat >&2 <<EOF
  sudo sh -c 'e=\$(security remove-trusted-cert -d "$record" 2>&1) || case \$e in *"could not be found in the keychain"*) ;; *) echo "\$e"; exit 1 ;; esac; security delete-certificate -Z $hash $KEYCHAIN && rm "$record"'
EOF
        left=true
    fi
done
if [ "$left" = true ]; then
    exit 1
fi
rm -rf "/Library/Application Support/Trellis"
