# Frontend lint and type check: eslint and tsc vs `bun lint` and `bun check`

`bun lint` and `bun check` run the same checks as `eslint` and `tsc -b` on this frontend and take about a tenth of the time (0.6 s to 0.07 s, 0.30 s to 0.08 s); tests were already on `bun test`. The saving is a fraction of a second per run, so it matters only for the CI minutes and the edit loop.

Commit `2b8318a` (before) and the branch (after), macOS arm64 (M4 Max), Bun 1.5.0, `frontend/`, 7 runs each, wall-clock seconds, median (min to max). Each run started only with the 5-minute load average under 4. Before: old and new tools alternated on the unchanged tree. After: the `package.json` scripts (`bun run lint|check|test`).

| Step | Old tool | Before | New tool | After | Reported before | Reported after |
| --- | --- | --- | --- | --- | --- | --- |
| Lint | `bunx eslint .` | 0.61 (0.56 to 0.90) | `bun lint --no-script` | 0.07 (0.06 to 0.11) | 72 rules, 50 files, 0 errors, 5 warnings | 72 rules (71 native, 1 in JS), 50 files, 0 errors, 5 warnings (same five) |
| Type check | `bunx tsc -b` (7.0.2) | 0.30 (0.27 to 0.49) | `bun check --no-script` | 0.08 (0.07 to 0.09) | 0 errors, 39 project files | 0 errors, 39 files |
| Test | `bun test ./tests` | 0.32 (0.25 to 0.82) | `bun test ./tests` | 0.29 (0.28 to 0.51) | 14 pass, 0 fail, 0 skipped | 14 pass, 0 fail, 0 skipped |
| Format | none | n/a | none | n/a | no formatter in the repo | `bun fmt --check` would flag 56 files, so it is not wired in |

Nothing is checked less: the rule count, file count and findings match. Raw runs are in the PR description's commands; `tsc -b` was already 7.0.2 (native), so the type-check gain is process and startup cost, and the old figure may include an incremental cache. Timing excludes `bun install`. Not measured: a cold CI runner.
