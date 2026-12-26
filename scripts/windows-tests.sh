#!/usr/bin/env bash
# Judges a run of every package's tests on a Windows runner, with pipefail set:
#   go test -count=1 -json ./... | ./scripts/windows-tests.sh
# It names every test that passed, because one that never started would look the
# same as one that did. A test that cannot work there skips itself with a
# reason; the run lists those by name and fails when the list differs from
# windows-skips.txt, so a new skip is a decision somebody made. It also fails
# when a test left something in the installed service's folder or in the
# account's own. Needs a machine without Trellis: both folders exist where it
# is used.
set -euo pipefail
export LC_ALL=C
cd "$(dirname "$0")/.."

events=$(mktemp)
cat >"$events"
status=0

jq -rs '
  (map(select(.Action == "fail") | [.Package, .Test]) | unique) as $failed
  | .[]
  | select(.Action == "build-output" or
      (.Action == "output" and ([.Package, .Test] | IN($failed[]))))
  | .Output | rtrimstr("\n")' "$events"

module=$(go list -m)
echo "::group::Passed"
jq -r --arg module "$module/" '
  select(.Action == "pass" and .Test != null and (.Test | contains("/") | not))
  | "PASS \(.Package | ltrimstr($module)) \(.Test)"' "$events" | tr -d '\r' | sort
echo "::endgroup::"

skips=$(jq -rs --arg module "$module/" '
  map(select(.Test != null))
  | group_by([.Package, .Test])[]
  | select(any(.Action == "skip"))
  | "\(.[0].Package | ltrimstr($module)) \(.[0].Test)\t\(
      map(select(.Action == "output") | .Output | select(test("^ +\\S+_test\\.go:\\d+: ")))
      | join(" ") | gsub("\\s+"; " "))"' "$events" | tr -d '\r' | sort)

{
  echo "### Skipped on Windows: $(printf '%s' "$skips" | grep -c .)"
  echo '```'
  printf '%s\n' "$skips"
  echo '```'
} | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"

listed=$(tr -d '\r' <scripts/windows-skips.txt | sort)
names=$(cut -f1 <<<"$skips" | sort)
while read -r test; do
  echo "$test is skipped but not in scripts/windows-skips.txt: make it run, or add it to the list."
  status=1
done < <(comm -23 <(echo "$names") <(echo "$listed"))
while read -r test; do
  echo "$test is in scripts/windows-skips.txt but was not skipped: remove it from the list."
  status=1
done < <(comm -13 <(echo "$names") <(echo "$listed"))

for folder in "${ProgramData:?}/Trellis" "$LOCALAPPDATA/Trellis"; do
  if [ -e "$folder" ]; then
    echo "A test left $folder behind; it belongs to an installed Trellis:"
    find "$folder"
    status=1
  fi
done
exit "$status"
