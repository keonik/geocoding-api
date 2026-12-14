---
type: problem
summary: Migrations, tests and queries that damaged or dropped data while reporting success, by PR, and the lessons.
status: active
date: 2026-12-14
---

# Recurring problem: wrong data with no error

Most serious bugs in this repo's history returned success while damaging, dropping or duplicating data. The PR bodies below tell each story with evidence; read them rather than this summary before touching the same area.

| Merged | PR | What went wrong |
| --- | --- | --- |
| 2026-09-10 | #2 (`keonik/geocoding-api@74f3f0e`) | every registered free user got 100,000 calls a month, not 3,000; pagination without a tiebreaker skipped and repeated rows; `/nearby` returned nothing for in-radius ZIPs |
| 2026-09-14 | #9 (`keonik/geocoding-api@1a22d99`) | migration 23 failed on every boot, leaving production on schema 22, and its backfill would have relabelled out-of-state rows as Ohio. The fix had been pushed to #7's branch after #7 merged, so it never reached `main` |
| 2026-09-14 | #10, #13 | 985k rows with a blank region, and three bad coordinates, blocked migration 23 |
| 2026-09-18 | #19, #20, #21 (`keonik/geocoding-api@541c3d3`) | probe tests read and wrote the real schema: one deleted every county boundary, one rotated a real customer's API key, one wrote fake migration history. All of them passed |
| 2026-09-18 | #23 (`keonik/geocoding-api@31792dd`) | city search pagination skipped and duplicated cities |
| 2026-09-22 | #29 (`keonik/geocoding-api@2c16354`) | one NULL text column in a matched address turned the whole response into a 500, on every read path |

What the fixes have in common (as of 2026-12-14):

- Check results against real data, not only status codes. Several of these were found by testing with production-shaped rows (an apartment building, an address without a ZIP).
- Tests must never touch a real schema. Since #21 the DB-backed tests run against a throwaway Postgres (`.agents/run.md`).
- Every `ORDER BY` behind `LIMIT/OFFSET` needs a unique tiebreaker.
- After merging, confirm the branch's last commit actually reached `main`.

Related: [push deploys](decision-push-deploys.md), [knowledge map](knowledge-map.md).
