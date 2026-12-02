#!/bin/bash
# compare-with-base.sh <base frontend dir> <out dir>
# Runs the e2e suite against the base build to record screenshots, then
# against this build to compare. Screenshots this branch adds to
# visual-changes.txt are re-recorded from this build instead, and both
# versions land in <out dir>/visual-changes for review.
set -euo pipefail
base=$(cd "$1" && pwd)
out=$(mkdir -p "$2" && cd "$2" && pwd)
here=$(cd "$(dirname "$0")/.." && pwd)
export SNAPSHOT_DIR="$out/screenshots"
shots="$SNAPSHOT_DIR/app.spec.ts"

names() { [ -f "$1" ] && grep -v '^#' "$1" | grep . | sort -u || true; }
accepted=$(comm -13 <(names "$base/e2e/visual-changes.txt") <(names "$here/e2e/visual-changes.txt"))

cd "$here"
APP_DIR="$base" bun run e2e --update-snapshots

for name in $accepted; do
  mkdir -p "$out/visual-changes"
  mv "$shots/$name" "$out/visual-changes/main-$name"
done

bun run e2e --update-snapshots=missing

for name in $accepted; do
  cp "$shots/$name" "$out/visual-changes/branch-$name"
done
