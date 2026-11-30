#!/bin/sh
# Offers the one optional step after install, and changes nothing itself
# (ADR-0007): trusting the certificate needs the operator's own data
# directory, which only they can name, and root to touch the trust store.
cat <<'MSG'
Trellis is installed. To let your browser open Trellis without a security
warning, start it once (trellisd, or systemctl --user start trellisd), then
run this as yourself; it prints the sudo command that trusts the certificate:
  trellisd install-ca
MSG
exit 0
