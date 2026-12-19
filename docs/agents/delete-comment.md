# Comment ratchet

Ratchet: `scripts/comments.sh check` (ast-grep and jq; CI runs it with `scripts/comments.test.sh`)
Baseline: `comment-baseline.json`
Regenerate: `scripts/comments.sh baseline`
List: `scripts/comments.sh list`
PR size: under 300 comments
Debt label: none; file excuses as plain issues
