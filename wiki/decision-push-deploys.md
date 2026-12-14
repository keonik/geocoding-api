---
type: decision
summary: Every push to main deploys to production with no CI gate, so merge only what you'd deploy and have a person merge dependency PRs.
status: active
date: 2026-12-14
---

# Decision: a push to main deploys

As of 2026-12-14 (`keonik/geocoding-api@a06e152`), every push to `main` goes to production. Coolify reacts to the push directly; CI runs alongside and does not gate it. The header comment of `.github/workflows/ci.yml` says CI exists to turn a broken deploy into a red mark within minutes.

What follows from it:

- **Merge only what you'd deploy.** Run the steps in `.agents/run.md` before merging, including the API comparison against `main` (`apicompare/`).
- **Migrations run at boot.** A failing migration keeps production on the old schema and reports it on every boot. Migration 23 failed this way from 2026-09-12 until PRs #9, #10 and #13 (2026-09-14); see [wrong data](problem-silent-wrong-data.md).
- **Dependency updates need a person.** `.workflow/automations/deps/units.md` sets the mode to `safe-path` for this reason: a person merges every dependency PR.

## Dependency updates

- 2026-11-15: PR #36 added a daily scheduled CI scan for new advisories and Dependabot version updates.
- 2026-12-02: PR #49 removed the Dependabot config. Updates now come from a tested daily sweep that opens `chore(deps)` PRs (e.g. #51, #53, #55). This supersedes the Dependabot half of #36; the daily scan stays.
- 2026-11 (PR #46, closed unmerged): `postgres` 17 to 18 in `database/Dockerfile` needs a data-directory migration, so it is surveyed, not bumped. The units file records this exception.
- 2026-11-16: Echo v4 to v5 for advisories GO-2026-6875 and GO-2026-6872 (PR #44, `keonik/geocoding-api@162f1da`), with a build fix in PR #48 (`keonik/geocoding-api@74f11b9`).

Related: [knowledge map](knowledge-map.md).
