#!/usr/bin/env bash
set -euo pipefail

mode=${1:-check}
cd "$(git rev-parse --show-toplevel)"
baseline=comment-baseline.json

for tool in ast-grep jq; do
  command -v "$tool" >/dev/null || { echo "comments.sh needs $tool on PATH" >&2; exit 2; }
done

directive='^(#!|#\s*(noqa|type:|fmt:|pyright:|pylint:|pragma:|shellcheck |ruleid:|ok:)|//\s*(nolint|go:|\+build|swiftlint:|SAFETY:|@ts-|ruleid:|ok:|prettier-ignore|(oxlint|eslint|biome)-)|// Code generated|/// <reference|/\*\s*(oxlint|eslint|biome)-|/\*\s*[#@]__PURE__)'

rule() {
  printf -- '---\nid: %s\nlanguage: %s\nseverity: info\nrule:\n  all:\n    - any: [%s]\n    - not: { regex: '"'%s'"' }\n' \
    "comment-$1" "$1" "$2" "$directive"
}

rules=$(
  rule go '{kind: comment}'
  rule python '{kind: comment}'
  rule rust '{kind: line_comment}, {kind: block_comment}'
  rule swift '{kind: comment}, {kind: multiline_comment}'
  rule bash '{kind: comment}'
  rule javascript '{kind: comment}'
  rule typescript '{kind: comment}'
  rule tsx '{kind: comment}'
)

matches() { ast-grep scan --inline-rules="$rules" --globs '!**/*.gen.ts' --json=stream .; }
counts() { matches | jq -s 'map(.file) | group_by(.) | map({(.[0]): length}) | add // {}'; }

tmp=$(mktemp)
trap 'rm -f "$tmp" "$tmp.now"' EXIT

case $mode in
  list)
    matches | jq -r '"\(.file):\(.range.start.line + 1): \(.text | split("\n")[0])"'
    ;;
  seed)
    [ ! -f "$baseline" ] || { echo "$baseline exists; seed only once, then lower it with \`comments.sh baseline\`" >&2; exit 2; }
    counts | jq -S . >"$tmp"
    mv "$tmp" "$baseline"
    echo "comment baseline: seeded $(jq 'add // 0' "$baseline") in $(jq length "$baseline") files"
    ;;
  baseline)
    [ -f "$baseline" ] || { echo "no $baseline yet; run \`comments.sh seed\` first" >&2; exit 2; }
    counts >"$tmp.now"
    old=$(jq 'add // 0' "$baseline")
    jq -S --slurpfile now "$tmp.now" \
      'with_entries(.value = ([.value, ($now[0][.key] // 0)] | min) | select(.value > 0))' \
      "$baseline" >"$tmp"
    mv "$tmp" "$baseline"
    echo "comment baseline: $old -> $(jq 'add // 0' "$baseline") in $(jq length "$baseline") files"
    ;;
  check)
    counts >"$tmp.now"
    { cat "$baseline" 2>/dev/null || echo '{}'; } | jq -r --slurpfile now "$tmp.now" '. as $base | $now[0] as $now |
      ($now | to_entries[] | select(.value > ($base[.key] // 0))
        | "No new comments: \(.key) has \(.value), baseline allows \($base[.key] // 0). Put the reason in a name, a test, an ADR or a wiki decision page."),
      ($base | to_entries[] | select(($now[.key] // 0) < .value)
        | "Stale comment baseline: \(.key) has \($now[.key] // 0), baseline says \(.value). Run `scripts/comments.sh baseline`.")' \
      >"$tmp"
    if [ -s "$tmp" ]; then cat "$tmp" >&2; exit 1; fi
    ;;
  *)
    echo "usage: comments.sh [check|list|baseline|seed]" >&2; exit 2
    ;;
esac
