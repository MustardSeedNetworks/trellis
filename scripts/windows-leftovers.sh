#!/usr/bin/env bash
# Fails when the tests left something in the installed service's folder or in the
# account's own. Needs a Windows machine without Trellis: both folders exist
# where it is used.
set -euo pipefail

status=0
for folder in "${ProgramData:?}/Trellis" "${LOCALAPPDATA:?}/Trellis"; do
  if [ -e "$folder" ]; then
    echo "A test left $folder behind; it belongs to an installed Trellis:"
    find "$folder"
    status=1
  fi
done
exit "$status"
