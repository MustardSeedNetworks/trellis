#!/bin/sh
# Creates the account trellisd.service runs as (ADR-0015).
set -e
if ! getent group trellis >/dev/null; then
    groupadd --system trellis
fi
if ! getent passwd trellis >/dev/null; then
    useradd --system --gid trellis --home-dir /var/lib/trellis --no-create-home \
        --shell /usr/sbin/nologin --comment "Trellis Wi-Fi survey daemon" trellis
fi
exit 0
