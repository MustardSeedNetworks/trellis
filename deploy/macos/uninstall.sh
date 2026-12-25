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

# still_trusted PRODUCT NAME RECORD UNTRUSTED: succeeds if a certificate on root's
# record is still in the System keychain, after naming each of them and the command
# that removes them. install-ca keeps on its record what it could not remove.
# UNTRUSTED is false if install-ca failed. The uninstall scripts of Seed, Stem, NIAC
# and Trellis share this function word for word.
still_trusted() {
    local product=$1 name=$2 record=$3 untrusted=$4
    local recorded="" stored hash left=""
    if [[ -f "$record" ]]; then
        recorded=$(awk '/BEGIN CERTIFICATE/ { c = "openssl x509 -noout -fingerprint -sha256" }
            c { print | c }
            /END CERTIFICATE/ { close(c); c = "" }' "$record" | sed 's/.*=//; s/://g')
        [[ -n "$recorded" ]] || untrusted=false
    fi
    stored=$(security find-certificate -a -Z /Library/Keychains/System.keychain) || untrusted=false
    for hash in $recorded; do
        if [[ "$stored" == *"$hash"* ]]; then
            left="$left $hash"
        fi
    done
    if [[ -n "$left" ]]; then
        echo "$product is removed, but these certificates of it, named \"$name\", are still in this Mac's System keychain, and may still be trusted:"
        for hash in $left; do
            echo "  SHA-256 $hash"
        done
        echo "To remove them, run this in Terminal on this Mac, not over ssh, and enter an administrator's password in each window macOS opens:"
        # Trust that is gone already is no reason to stop; any other failure is, and
        # keeps the record.
        cat <<'EOF'
  sudo sh -c '
    keychain=/Library/Keychains/System.keychain
    dir=$(mktemp -d) || exit 1
    trap "rm -rf \"$dir\"" EXIT
    awk -v dir="$dir" "/BEGIN CERTIFICATE/ { n++ } n { print > (dir \"/\" n) }" "$1" || exit 1
    for cert in "$dir"/*; do
      said=$(security remove-trusted-cert -d "$cert" 2>&1) || case $said in
        *"could not be found in the keychain"*) ;;
        *) echo "$said" >&2; exit 1 ;;
      esac
      hash=$(openssl x509 -in "$cert" -noout -fingerprint -sha256 | sed "s/.*=//; s/://g")
      stored=$(security find-certificate -a -Z "$keychain") && [ -n "$hash" ] || exit 1
      case $stored in
        *"$hash"*) security delete-certificate -Z "$hash" "$keychain" || exit 1 ;;
      esac
    done
EOF
        printf "    rm \"\$1\"' sh %q\n" "$record"
    elif [[ "$untrusted" == false ]]; then
        echo "$product is removed, but this Mac may still trust its certificate \"$name\"."
        echo "To remove it, open Keychain Access on this Mac, choose System, and delete every \"$name\" there."
    else
        return 1
    fi
}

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
    if still_trusted Trellis trellisd "$record" true >&2; then
        left=true
    fi
done
if [ "$left" = true ]; then
    exit 1
fi
rm -rf "/Library/Application Support/Trellis"
