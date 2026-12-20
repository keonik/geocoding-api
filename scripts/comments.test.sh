#!/usr/bin/env bash
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/comments.sh
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
cd "$repo" && git init -q

printf 'package a\n\n// one\nfunc A() {} // two\n//nolint:errcheck\nvar s = "// string"\n' >a.go
printf '#!/usr/bin/env python\n# one\nx = 1  # noqa: E501\n# pylint: disable=invalid-name\ns = "# string"\n' >a.py
printf '/// one\nfn a() {} /* two */\nconst S: &str = "// string";\n' >a.rs
printf '// one\nlet s = "// string" /* two */\n' >a.swift
printf '#!/usr/bin/env bash\n# one\n# shellcheck disable=SC2086\necho "# string"\n' >a.sh
printf '// one\n// @ts-expect-error\nconst s = "// string"; /* two */\n' >a.ts

fail() { echo "FAIL: $*" >&2; exit 1; }

"$script" check >/dev/null 2>&1 || true
[ ! -e comment-baseline.json ] || fail "check wrote a baseline"

"$script" seed >/dev/null
expected='{"a.go":2,"a.py":1,"a.rs":2,"a.sh":1,"a.swift":2,"a.ts":2}'
[ "$(jq -c . comment-baseline.json)" = "$expected" ] || fail "seed counted $(jq -c . comment-baseline.json), want $expected"
"$script" check || fail "check fails right after seeding"
if "$script" seed 2>/dev/null; then fail "a second seed ran"; fi

printf '# three\n' >>a.py
grep -q 'No new comments: a.py has 2, baseline allows 1' <<<"$("$script" check 2>&1 || true)" || fail "a new comment passed check"

printf 'package a\n\nfunc A() {}\n' >a.go
grep -q 'Stale comment baseline: a.go has 0, baseline says 2' <<<"$("$script" check 2>&1 || true)" || fail "a deleted comment was not reported stale"

printf '#!/usr/bin/env python\nx = 1\n' >a.py
"$script" baseline >/dev/null
[ "$(jq -c 'has("a.go"), has("a.py")' comment-baseline.json | tr '\n' ' ')" = "false false " ] || fail "baseline kept emptied files"
"$script" check || fail "check fails after regenerating the baseline"

printf '// new\nlet x = 1\n' >b.swift
"$script" baseline >/dev/null
jq -e 'has("b.swift") | not' comment-baseline.json >/dev/null || fail "baseline added a new file"

echo "comments.sh: ok"
