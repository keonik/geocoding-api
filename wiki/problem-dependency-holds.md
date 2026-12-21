---
type: problem
summary: "Dependency fixes waiting on upstream, and the workarounds to remove when they land."
status: active
date: 2026-12-21
---

# Recurring problem: dependency holds

Checked on every security run by the `dependencies` skill. Add a row in the same PR that adds a workaround or accepts an unfixed finding. When a hold clears, the PR that removes the workaround moves its row to Cleared with the date and PR.

Rows checked 2026-12-21 against `keonik/geocoding-api@c1d34ed`; the result of each Check on that day is in brackets.

## Open

| Hold | Since | Why | Check | When it clears |
| --- | --- | --- | --- | --- |
| tar 7.x under `@quobix/vacuum` (GHSA-3wwj-8j6r-q339, GHSA-7c32-79xj-j3jp and 21 more, all fixed in tar 8) | 2026-12-13, PR #58 | vacuum 0.43.0 requires `tar ^7.5.22`, and 7.5.24 is the last 7.x, so no parent bump gets a fixed tar. `@scalar/cli` 2.29.0 pins vacuum 0.43.0 exactly. Workaround: override to tar 8.1.8, scoped to vacuum (docs tooling only). | `bun pm view @quobix/vacuum dependencies.tar` [`^7.5.22`] | A vacuum that allows tar 8 is in the `@scalar/cli` we use: delete the `overrides` block, `package.json` lines 13 to 17, and re-run `bun install`. |
| glob 7.2.3, GHSA-c6wh-w8c3-cv3g (moderate), via `@scalar/cli` > `@stoplight/spectral-ruleset-bundler` > `@rollup/plugin-commonjs` 22 | 2026-12-13, PR #58 (accepted, not fixed) | Fixed only in glob 14.0.6. commonjs 22 requires `glob ^7.1.6`, the bundler (latest 1.8.0) requires commonjs `~22.0.2`, and `@scalar/cli` pins the bundler at 1.7.0. Docs and CI tooling only; we pass no `ignore` patterns. No override. | `bun pm view @stoplight/spectral-ruleset-bundler dependencies` [`"@rollup/plugin-commonjs": "~22.0.2"`] | Nothing to remove; rescan (`bun audit`) after bumping `@scalar/cli`. |
| semver 7.6.3, GHSA-rfgr-cjwv-66j6 (moderate, fixed in 7.8.6), via `@scalar/cli` > semver | 2026-12-21, this PR (accepted, not fixed) | `@scalar/cli` 2.29.0, the latest, pins semver 7.6.3 exactly, so no parent bump gets a fix and an override is not a safe-path change. Docs and CI tooling only; the root install is not shipped. No override. | `bun pm view @scalar/cli dependencies.semver` [`7.6.3`] | Nothing to remove; rescan (`bun audit`) after bumping `@scalar/cli`. |
| gosu in `postgres:17` built with go1.24.6 (CVE-2025-68121 critical and 25 Go stdlib HIGHs) | 2026-12-13, PR #58 | Every `postgres:17` tag ships the same gosu 1.20 build. Workaround: rebuild gosu 1.20 (tag commit `29b939a`) with `golang:1.27-alpine` and copy it over the base one. Trivy also flags the rebuilt gosu's `golang.org/x/sys` v0.1.0 (CVE-2026-39824, Windows-only code); gosu master still requires v0.1.0. | `docker run --rm --pull always --entrypoint gosu postgres:17 --version` [`1.20 (go1.24.6 on linux/arm64; gc)`] | The base gosu is built with a patched Go: delete the `gosu` build stage and its `COPY`, `database/Dockerfile` lines 1 to 9. |
| Debian packages in `postgres:17` behind security fixes (glibc CVE-2026-136270, openssl CVE-2026-107494 and CVE-2026-124709, zstd CVE-2026-124851) | 2026-12-13, PR #58 | The base image (built 2026-11-24) lags Debian security updates. Workaround: `apt-get upgrade -y` in the image build. | `trivy image -q --scanners vuln --pkg-types os --ignore-unfixed postgres:17` [75 fixable, 12 HIGH, including all four CVEs] | It reports 0 fixable: remove `apt-get upgrade -y &&` from `database/Dockerfile` line 12. |
| 96 Debian HIGH/CRITICAL findings in the DB image with no fixed package (libxml2 CVE-2026-6653 critical, libexpat1, util-linux, libmariadb3, libsqlite3-0, gdal, libcurl, postgis CVE-2026-73515, pgvector CVE-2026-103484 and others) | 2026-12-13, PR #58 (accepted, not fixed) | Debian or PGDG has not shipped a fix. | `docker build -q -t geocoding-db database/ && trivy image -q --scanners vuln --pkg-types os --severity HIGH,CRITICAL geocoding-db` [96, 0 fixable] | Nothing to remove; rescan. The `apt-get upgrade` line picks up fixes on the next build. |

## Cleared

| Hold | Cleared | By |
| --- | --- | --- |

Related: [push deploys](decision-push-deploys.md) (a person merges every dependency PR), [knowledge map](knowledge-map.md).
