#!/bin/bash
# compare-with-base.sh <base frontend dir> <out dir>: record screenshots from the base build, then compare this build with them.
set -euo pipefail
base=$(cd "$1" && pwd)
out=$(mkdir -p "$2" && cd "$2" && pwd)
here=$(cd "$(dirname "$0")/.." && pwd)
export SNAPSHOT_DIR="$out/screenshots"

# Lines this branch adds to visual-changes.txt (a name may repeat across PRs).
names() { [ -f "$1" ] && grep -v '^#' "$1" | grep . | sort || true; }
accepted=$(comm -13 <(names "$base/e2e/visual-changes.txt") <(names "$here/e2e/visual-changes.txt") | sort -u)

cd "$here"
E2E_TARGET=main APP_DIR="$base" bun run e2e --update-snapshots

mkdir -p "$out/visual-changes"
: >"$out/visual-changes/paths"
for name in $accepted; do
  shot=$(find "$SNAPSHOT_DIR" -name "$name" | head -1)
  [ -n "$shot" ] || { echo "visual-changes.txt lists $name, but main's build has no such screenshot"; exit 1; }
  mv "$shot" "$out/visual-changes/main-$name"
  echo "$shot" >>"$out/visual-changes/paths"
done

bun run e2e --update-snapshots=missing

for name in $accepted; do
  cp "$(grep "/$name\$" "$out/visual-changes/paths")" "$out/visual-changes/branch-$name"
done
