#!/bin/sh
#
# Run a set-up trellisd-e2e from RUN_DIR on 127.0.0.1:PORT, for the phone-width
# gate in ci.yml. Stays in the foreground (it execs the daemon), so a caller
# backgrounds it and owns its lifetime.
#
#   scripts/e2e-daemon.sh RUN_DIR PORT
#
# Every daemon asks for a session (ADR-0012), so the first start claims the
# store with `trellisd setup --password-stdin` and a password generated here,
# written to RUN_DIR/password (0600) for ui/e2e/phone-width-sign-in.ts to read.
# The Playwright suite does the same from playwright.config.ts.
set -eu

if [ "$#" -ne 2 ]; then
  printf 'usage: %s RUN_DIR PORT\n' "$0" >&2
  exit 2
fi
run_dir=$1
port=$2
repo_dir=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
daemon="$repo_dir/bin/trellisd-e2e"

umask 077
mkdir -p "$run_dir"
if [ ! -f "$run_dir/password" ]; then
  password=$(head -c 18 /dev/urandom | base64 | tr '+/' '-_')
  printf '%s\n' "$password" >"$run_dir/password"
  printf '%s\n' "$password" |
    TRELLIS_DATA_DIR="$run_dir/data" "$daemon" setup --username phone-width --updates off --password-stdin
fi

TRELLIS_ADDR="127.0.0.1:$port" TRELLIS_DATA_DIR="$run_dir/data" exec "$daemon"
