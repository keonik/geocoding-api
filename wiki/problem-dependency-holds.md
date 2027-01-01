---
type: problem
summary: "Dependency fixes waiting on upstream, and the workarounds to remove when they land."
status: active
date: 2026-12-28
---

# Recurring problem: dependency holds

Checked on every security run by the `dependencies` skill. Add a row in the same PR that adds a workaround or accepts an unfixed finding. When a hold clears, the PR that removes the workaround moves its row to Cleared with the date and PR.

Rows checked 2026-12-28 against `keonik/geocoding-api@f9cddce` plus PR #71; the result of each Check on that day is in brackets.

## Open

| Hold | Since | Why | Check | When it clears |
| --- | --- | --- | --- | --- |
| tar 7.x under `@quobix/vacuum` (GHSA-3wwj-8j6r-q339, GHSA-7c32-79xj-j3jp and 21 more, all fixed in tar 8) | 2026-12-13, PR #58 | vacuum 0.43.0 requires `tar ^7.5.22`, and 7.5.24 is the last 7.x. vacuum 0.44.0 allows tar 8, but no `@scalar/cli` pins it yet. `@scalar/cli` 2.29.0 pins vacuum 0.43.0 exactly. Workaround: override to tar `^8.0.2` (locked at 8.2.4), scoped to vacuum (docs tooling only). On 2027-01-01 `@scalar/cli` 2.32.2 still pins vacuum 0.43.0. | `bun pm view @scalar/cli dependencies` [`"@quobix/vacuum": "0.43.0"`; 0.44.0, which allows tar 8, is not pinned yet] | A vacuum that allows tar 8 is in the `@scalar/cli` we use: delete the `overrides` block, `package.json` lines 14 to 18, and re-run `bun install`. |
| semver 7.6.3, GHSA-rfgr-cjwv-66j6 (moderate, fixed in 7.8.6), via `@scalar/cli` > semver | 2026-12-21, PR #70 (accepted, not fixed) | `@scalar/cli`, up to 2.32.2 (the latest on 2027-01-01), pins semver 7.6.3 exactly, so no parent bump gets a fix and an override is not a safe-path change. Docs and CI tooling only; the root install is not shipped. No override. | `bun pm view @scalar/cli dependencies.semver` [`7.6.3`] | Nothing to remove; rescan (`bun audit`) after bumping `@scalar/cli`. |
| gosu in `postgres:17` built with go1.24.6 (CVE-2025-68121 critical and 25 Go stdlib HIGHs) | 2026-12-13, PR #58 | Every `postgres:17` tag ships the same gosu 1.20 build. Workaround: rebuild gosu 1.20 (tag commit `29b939a`) with `golang:1.27-alpine` and copy it over the base one. Trivy also flags the rebuilt gosu's `golang.org/x/sys` v0.1.0 (CVE-2026-39824, Windows-only code); gosu master still requires v0.1.0. | `docker run --rm --pull always --entrypoint gosu postgres:17 --version` [`1.20 (go1.24.6 on linux/arm64; gc)`, unchanged] | The base gosu is built with a patched Go: delete the `gosu` build stage and its `COPY`, `database/Dockerfile` lines 1 to 7 and 9. |
| Debian HIGH/CRITICAL findings in the DB image with no fixed package (libxml2 CVE-2026-6653 critical, libexpat1, util-linux, libmariadb3, libsqlite3-0, gdal, libcurl, postgis CVE-2026-73515, pgvector CVE-2026-103484 and others) | 2026-12-13, PR #58 (accepted, not fixed) | Debian or PGDG has not shipped a fix. | `docker build --pull -q -t geocoding-db database/ && trivy image -q --scanners vuln --pkg-types os --severity HIGH,CRITICAL geocoding-db` [127, 0 fixable] | Nothing to remove; rescan. A build on a freshly pulled base (`--pull`) picks up fixes. |
| busybox 1.38.0-r9 in `alpine:latest`, the API image base (CVE-2026-124747 high, in `wget` FTP resume; CVE-2026-38753, CVE-2026-38755, CVE-2025-60876) | 2026-12-28, PR #71 (accepted, not fixed) | Alpine has fixed packages (up to r13) but the base image is not rebuilt. An `apk upgrade` step is a code change, outside safe-path. The image installs GNU `wget`, so its health check does not run busybox's. | `trivy image -q --image-src remote --platform linux/amd64 --scanners vuln --ignore-unfixed alpine:latest` [12 findings, 4 CVEs, all busybox packages] | Nothing to remove; rescan. |
| lucide-react held at `~1.96.0` (1.97.0 redraws the `Users` icon) | 2027-01-01, upgrade run from `keonik/geocoding-api@403341b` | The redraw changes the admin users tab and the icon screenshot; a person decides whether to accept it. | `bun pm view lucide-react version` [`1.98.0`] | The redraw is accepted: set `^` and the new version in `frontend/package.json`, and add the changed screenshot names to `frontend/e2e/visual-changes.txt`. |

## Cleared

| Hold | Cleared | By |
| --- | --- | --- |
| glob 7.2.3, GHSA-c6wh-w8c3-cv3g | 2026-12-28: the advisory now covers only 14.0.0 to 14.0.5, so 7.2.3 is not affected | PR #71 (nothing to remove) |
| Debian packages in `postgres:17` behind security fixes (glibc, openssl, zstd) | 2026-12-28: the base reports 0 fixable | PR #71 (removed `apt-get upgrade -y` from `database/Dockerfile`) |

Related: [push deploys](decision-push-deploys.md) (a person merges every dependency PR), [knowledge map](knowledge-map.md).
