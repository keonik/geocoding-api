---
type: problem
summary: Where the docs disagreed with the code on 2026-12-14.
status: active
date: 2026-12-14
---

# Recurring problem: doc drift

Found 2026-12-14 at `keonik/geocoding-api@a06e152`. Fix one when you touch it, then strike it here with a dated note.

| Doc | Says | The code says |
| --- | --- | --- |
| `README.md`, Prerequisites (twice) | Go 1.21 or later | `go.mod`: `go 1.27.5` |
| `frontend/README.md`, `FRONTEND_MIGRATION.md` | React 18 | `frontend/package.json`: `react ^19.3.1` |
| `README.md`, Database Migrations | migrations live in `database/migrations.go` | true, but 16 and 17 load SQL from `migrations/`; `migrations/000001`, `000002` and `000015` are not referenced by any Go code |
| `ADDRESS_SEARCH_FIX.md`, `BUG_REPORT_ADDRESS_SEARCH.md` | the fix is word-based `ILIKE` with hand-numbered parameters | PR #1 replaced `ILIKE` with a tsvector prefix search (2026-08-31) and PR #33 bound the parameters (2026-09-28). Both files are history, not a description of the code |

Related: [knowledge map](knowledge-map.md).
