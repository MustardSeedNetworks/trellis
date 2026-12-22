#!/bin/bash
#
# Build the macOS .pkg installer for Trellis.
#
# The package installs /Applications/Trellis.app. It loads no launchd job and
# opens no port, mirroring the Linux packages (ADR-0007): trellisd serves one
# operator, so it runs as them, started by them.
#
# It is a distribution package with one optional choice, pre-selected under
# Customize: "Trust Trellis's certificate", which lets the operator's browser
# open Trellis without a security warning. That choice is a payload-free
# component whose postinstall runs `trellisd install-ca --for-user` for the
# console user: root generates the pair, trusts it, and installs it in the
# user's data directory, so the daemon serves exactly what was trusted. It is a bundle rather than a bare binary because
# macOS gives Wi-Fi network names only to a signed, entitled application
# launched through LaunchServices (see build-app.sh); a LaunchDaemon would run
# outside the user's login session and could never hold that grant.
#
# Usage:
#   ./build-pkg.sh BINARY VERSION [OUTPUT_DIR]
#
# BINARY is the arm64 trellisd from the goreleaser darwin archive, so the
# installer carries the same executable the archive does.
#
# Environment:
#   TRELLIS_SIGN_IDENTITY       codesign identity for the .app ("-" = ad hoc)
#   TRELLIS_PREBUILT_APP        an already signed (and, in release, notarized and
#                               stapled) Trellis.app to package instead of
#                               building one; the stapled ticket must be in the
#                               bundle before it is packaged
#   TRELLIS_INSTALLER_IDENTITY  "Developer ID Installer" identity for the .pkg;
#                               unset leaves the package unsigned (dry runs)
#
set -euo pipefail

# cp and pkgbuild otherwise carry extended attributes into the payload as
# AppleDouble ._ files, which the install then drops next to the bundle.
export COPYFILE_DISABLE=1

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

BINARY="${1:?usage: build-pkg.sh BINARY VERSION [OUTPUT_DIR]}"
VERSION="${2:?usage: build-pkg.sh BINARY VERSION [OUTPUT_DIR]}"
VERSION="${VERSION#v}"
OUTPUT_DIR="${3:-$REPO_ROOT/dist}"

PKG_ID="net.mustardseed.trellis.pkg"
TRUST_PKG_ID="net.mustardseed.trellis.trust.pkg"
PKG="$OUTPUT_DIR/trellisd-${VERSION}-darwin-arm64.pkg"

if [ "$(lipo -archs "$BINARY")" != "arm64" ]; then
    echo "$BINARY is not an arm64 binary; Trellis ships for Apple silicon only." >&2
    exit 1
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

APP="${TRELLIS_PREBUILT_APP:-}"
if [ -z "$APP" ]; then
    TRELLIS_PREBUILT_BINARY="$BINARY" "$SCRIPT_DIR/build-app.sh" "$VERSION" "$WORK/app" >/dev/null
    APP="$WORK/app/Trellis.app"
fi

mkdir -p "$WORK/root/Applications" "$WORK/scripts" "$WORK/trust-scripts" "$WORK/components" "$OUTPUT_DIR"
ditto --norsrc --noextattr "$APP" "$WORK/root/Applications/Trellis.app"

# Without this Installer treats the bundle as relocatable and, finding another
# copy of net.mustardseed.trellis on disk (a dist/ build, a Downloads copy),
# "upgrades" that one and leaves /Applications untouched. The version check is
# off too, so installing an older release over a newer one actually installs.
pkgbuild --analyze --root "$WORK/root" "$WORK/component.plist" >/dev/null
# Whether --analyze writes BundleIsRelocatable depends on the macOS release, so
# remove any entry before adding ours.
/usr/libexec/PlistBuddy -c "Delete :0:BundleIsRelocatable" "$WORK/component.plist" 2>/dev/null || true
/usr/libexec/PlistBuddy \
    -c "Add :0:BundleIsRelocatable bool false" \
    -c "Set :0:BundleIsVersionChecked false" \
    "$WORK/component.plist"

# An upgrade replaces the bundle under a running daemon, which would keep the
# loopback port and serve the old build until the operator noticed.
cat > "$WORK/scripts/preinstall" <<'SCRIPT'
#!/bin/bash
killall -TERM trellisd 2>/dev/null || true
exit 0
SCRIPT
chmod 755 "$WORK/scripts/preinstall"

# Put `trellisd` on the PATH, as the Linux and Windows packages do: the docs and
# the command line's own messages name it bare. Run through the link it is a
# command-line start, not a launch of the app (cmd/trellisd/browser.go). A file
# someone else put there stays.
cat > "$WORK/scripts/postinstall" <<'SCRIPT'
#!/bin/bash
binary=/Applications/Trellis.app/Contents/MacOS/trellisd
link=/usr/local/bin/trellisd
mkdir -p /usr/local/bin
if [ ! -e "$link" ] && [ ! -L "$link" ]; then
    ln -s "$binary" "$link"
elif [ "$(readlink "$link")" != "$binary" ]; then
    echo "Trellis: $link is not this package's; run $binary instead."
fi
exit 0
SCRIPT
chmod 755 "$WORK/scripts/postinstall"

# The trust choice. It never fails the install: the app is what was asked for,
# and Trust this certificate in the web UI remains for later. With no one at the console (an
# MDM push, a remote install) there is no data directory to hand the pair to.
cat > "$WORK/trust-scripts/postinstall" <<'SCRIPT'
#!/bin/bash
user="$(/usr/bin/stat -f %Su /dev/console 2>/dev/null || true)"
case "$user" in
    "" | root | loginwindow | _mbsetupuser)
        echo "Trellis: no one is signed in at the console, so the certificate was not trusted."
        echo "Trellis: after the first start, use Settings > Daemon > Trust this certificate in the web UI."
        exit 0
        ;;
esac
if ! /Applications/Trellis.app/Contents/MacOS/trellisd install-ca --for-user "$user"; then
    echo "Trellis: the certificate was not trusted; use Settings > Daemon > Trust this certificate in the web UI."
fi
exit 0
SCRIPT
chmod 755 "$WORK/trust-scripts/postinstall"

pkgbuild \
    --root "$WORK/root" \
    --component-plist "$WORK/component.plist" \
    --identifier "$PKG_ID" \
    --version "$VERSION" \
    --scripts "$WORK/scripts" \
    --install-location "/" \
    "$WORK/components/trellis-app.pkg" >/dev/null

pkgbuild \
    --nopayload \
    --identifier "$TRUST_PKG_ID" \
    --version "$VERSION" \
    --scripts "$WORK/trust-scripts" \
    "$WORK/components/trellis-trust.pkg" >/dev/null

# The app choice is fixed on; the trust choice is the operator's, selected by
# default, with its reason as the description Installer shows under Customize.
cat > "$WORK/distribution.xml" <<XML
<?xml version="1.0" encoding="utf-8"?>
<installer-gui-script minSpecVersion="2">
    <title>Trellis</title>
    <options customize="allow" require-scripts="false" hostArchitectures="arm64"/>
    <domains enable_localSystem="true"/>
    <choices-outline>
        <line choice="app"/>
        <line choice="trust"/>
    </choices-outline>
    <choice id="app" title="Trellis" description="The Trellis app, in /Applications." enabled="false" selected="true">
        <pkg-ref id="$PKG_ID"/>
    </choice>
    <choice id="trust" title="Trust Trellis's certificate" description="Lets your browser open Trellis without a security warning." start_selected="true">
        <pkg-ref id="$TRUST_PKG_ID"/>
    </choice>
    <pkg-ref id="$PKG_ID" version="$VERSION">trellis-app.pkg</pkg-ref>
    <pkg-ref id="$TRUST_PKG_ID" version="$VERSION">trellis-trust.pkg</pkg-ref>
</installer-gui-script>
XML

sign=()
if [ -n "${TRELLIS_INSTALLER_IDENTITY:-}" ]; then
    sign=(--sign "$TRELLIS_INSTALLER_IDENTITY" --timestamp)
fi

productbuild \
    --distribution "$WORK/distribution.xml" \
    --package-path "$WORK/components" \
    ${sign[@]+"${sign[@]}"} \
    "$PKG"

if pkgutil --payload-files "$PKG" | grep '/\._'; then
    echo "Payload contains AppleDouble ._ files (listed above)" >&2
    exit 1
fi

echo "Built $PKG"
