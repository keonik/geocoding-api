# Where knowledge lives

Checked 2026-12-14 at `keonik/geocoding-api@a06e152`.

| Question | Read |
| --- | --- |
| Agent setup: issue tracker, triage labels, domain docs | `AGENTS.md`, `docs/agents/` |
| How to build, test and validate (every CI step, locally) | `.agents/run.md` |
| Dependency update policy, risk tiers, pinned exceptions | `.workflow/automations/deps/units.md` |
| Workarounds waiting on an upstream fix, unfixed findings we accepted | [dependency holds](problem-dependency-holds.md) |
| Endpoints and request shapes | `api-docs.yaml` (the OpenAPI contract), served at `/docs` |
| Features, env vars, data loading | `README.md` (partly stale, see [doc drift](problem-doc-drift.md)) |
| Data sources and attribution | `README.md`, Data Sources and Attribution |
| Ohio address data, GDAL, city lookup | `docs/OHIO_DATA_DOWNLOAD.md`, `docs/GDAL_SETUP.md`, `docs/CITY_LOOKUP.md` |
| Long migrations at boot | `docs/ASYNC_MIGRATIONS.md` (`RUN_MIGRATIONS_ASYNC`) |
| Deployment | `DEPLOYMENT.md`, `DEPLOYMENT-CHECKLIST.md` (both Coolify), and [push deploys](decision-push-deploys.md) |
| Why a change was made | merged PR bodies; most PRs from #1 to #34 (2026-08-31 to 2026-11-16) carry before-and-after evidence |

There is no `CONTEXT.md` or `docs/adr/` as of 2026-12-14; `AGENTS.md` says `/domain-modeling` creates them when needed.

## By subsystem

| Subsystem | Where it is (`keonik/geocoding-api@a06e152`) | History |
| --- | --- | --- |
| Schema and migrations | `database/migrations.go` (versions 1 to 27, run at boot); SQL for 16 and 17 in `migrations/` | [wrong data](problem-silent-wrong-data.md) |
| Address search | `services/`, `handlers/` | PR #1 (tsvector prefix search), #4 (match confidence), #33 (bound parameters) |
| Auth, keys, quotas, rate limits | `middleware/`, `services/` | PRs #2, #3, #22, #28, #30, #32 |
| Geography enrichment (Census, timezones) | `services/`, `database/` | PRs #24, #25, #26, #27 |
| Batch and reverse geocoding | `handlers/` | PRs #14, #15, #34 |
| Frontend (React + Vite dashboard) | `frontend/` | `frontend/README.md` |
| API compatibility check | `apicompare/`, `scripts/api-compare.sh` | `.agents/run.md`, "API vs main" |

## The OpenAPI file is a contract

`api-docs.yaml` is not only documentation. As of 2026-12-14 a downstream repository generates its client from it, so a malformed spec breaks another build. CI lints it with Redocly for that reason (`.github/workflows/ci.yml`, job `spec`, `keonik/geocoding-api@a06e152`). Change it as carefully as code.

Related: [push deploys](decision-push-deploys.md).
