# Deps units: geocoding-api

Read by the `deps-run` skill (security and upgrade jobs) and `deps-audit`. Rules come from `deps-policy`;
commands for each ecosystem come from the skill a unit names. Every command below has been run on this repo.

- **Base branch:** `main`. Pushing to main deploys to production (Coolify, no gate), so never push to it and
  never merge a deps PR. A person merges.
- **Mode:** `safe-path`.
- **Forge:** GitHub, `gh`. Repo `keonik/geocoding-api`.

## Units

| Unit | Path | Skill | What ships from it |
|---|---|---|---|
| api | `go.mod` | deps-go | the Go binary in `Dockerfile`'s final stage |
| frontend | `frontend/` (own `bun.lock`) | deps-bun | static assets built into the image (`static-new/`) |
| docs | `/` root `package.json` + `bun.lock` | deps-bun | nothing; `@scalar/cli` only serves/validates `api-docs.yaml` (dev and CI) |
| images | `Dockerfile`, `database/Dockerfile`, `docker-compose.yml`, `.github/workflows/ci.yml` (`services.postgres.image`) | deps-images | `alpine:latest` final stage; `postgres:17` DB image; `oven/bun` and `golang:1.27-alpine` build stages; `postgis/postgis` is CI only |

`frontend/` and the root are two separate bun projects, not a workspace: run every bun command (install,
outdated, audit, why, update, dedupe) inside the unit's own directory. Use the commands below, not
`deps-bun`'s `validate.sh`: it exits early here because no Dockerfile pins `oven/bun:x.y.z`, and it assumes one root lockfile.

Out of scope: none. Every tracked lockfile and Dockerfile is listed above. `docker-compose.yml` only builds
the two Dockerfiles and adds no third-party image.

## Runtimes

- **Bun:** not pinned (no `packageManager`, `oven/bun` is a floating tag, CI's `setup-bun` takes the latest).
  Use the latest stable Bun. No `minimumReleaseAge`, so nothing is held back.
- **Go:** `go 1.27.4` in `go.mod`; the builder image `golang:1.27-alpine` ships the Go to run govulncheck at:
  `v=$(docker run --rm golang:1.27-alpine go env GOVERSION)`, then `GOTOOLCHAIN=$v go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
- **Node ≥ 24** on `PATH` for the docs unit (`@scalar/cli` refuses older Node; CI uses 24).
- **Docker with buildx (BuildKit).** `database/Dockerfile` uses a heredoc `COPY`, which the legacy builder rejects.
- **trivy** for image scans. If it isn't installed, run it from its image with the docker socket mounted:
  `docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -v <cache>:/root/.cache aquasec/trivy:<version> image ...`.

## Validate

Run every check for each unit the branch touches, on the branch and on `origin/main` under the same
conditions. A test fails the run only when main does not fail it too.

### api (Go)

```sh
test -z "$(gofmt -l .)" && go build ./... && go vet ./...
go test ./... -timeout 5m          # DB-backed tests skip without Postgres, as in CI
go mod verify && git diff --exit-code go.sum   # after go mod tidy
```

Then run the app against main, which builds and starts both binaries. Each one migrates and loads its own
empty database, and both must answer the same requests (`apicompare/compare_test.go`). Start a Postgres
with PostGIS like CI's `api` job does, using the image tag from `ci.yml`:

```sh
docker run -d --name deps-pg -e POSTGRES_USER=geo -e POSTGRES_PASSWORD=geo -e POSTGRES_DB=geocoding_db \
  -p 127.0.0.1:55432:5432 postgis/postgis:<tag from ci.yml>
docker exec deps-pg pg_isready -U geo -d geocoding_db      # repeat until ready
docker exec deps-pg createdb -U geo geocoding_base
git worktree add --detach <scratch>/base origin/main
DB_HOST=127.0.0.1 DB_PORT=55432 DB_USER=geo DB_PASSWORD=geo BASE_DB_NAME=geocoding_base NEW_DB_NAME=geocoding_db \
  bash scripts/api-compare.sh <scratch>/base .
```

Pass: `TestBuildsAnswerTheSame` passes. Use a fresh container for each run, and remove it afterwards.

### frontend (bun)

```sh
cd frontend
bun install --frozen-lockfile && bun dedupe --check
bunx tsc -b && bunx eslint . && bun run test && bunx vite build
```

`bun dedupe --check` already fails on main (20 duplicates on 2026-12-13): put the dedupe in its own first
commit, as deps-bun says. eslint has 5 warnings on main and 0 errors.

Tier 2 (Radix, lucide-react, recharts, sonner, TanStack Router, Tailwind, Vite), run on every frontend
change. This compares screenshots with main's build in Chromium and WebKit, and it also starts the Vite dev
server and checks HMR (`e2e/hmr.spec.ts`):

```sh
(cd <scratch>/base/frontend && bun install --frozen-lockfile && bun run build)
bun run build && bun run e2e:install
bash e2e/compare-with-base.sh <scratch>/base/frontend <fresh out dir>
```

Pass: both passes report all tests passed (91 on 2026-12-13) and no new snapshot is written. A deliberate
pixel change needs its screenshot name added to `e2e/visual-changes.txt`. lucide-react redraws icons in
minor releases; `e2e/icons.spec.ts` screenshots every icon the app imports.

### docs (bun, root)

```sh
bun install --frozen-lockfile && bun dedupe --check && bun run validate
```

Then serve it. For each of `docs` and `docs:dev`: `bun run <script> &`, wait until
`curl -fsS http://127.0.0.1:3001/` contains `Scalar API Reference`, kill it, and confirm the port is free
again (this is CI's `spec` job loop). If 3001 is taken, append `--port <free port>`.

### images

```sh
docker buildx build --load --platform linux/amd64 -t deps-api .
docker buildx build --load --platform linux/amd64 -t deps-db database
DB_HOST=host.docker.internal DB_PORT=55432 DB_USER=geo DB_PASSWORD=geo DB_NAME=geocoding_db \
  bash scripts/container-smoke.sh deps-api
```

Use the Postgres from the api section. The smoke runs the built image and checks `/health`, the app shell
at `/` and `/admin`, the JS bundle, and that the API rejects a request with no key. On Linux, run it with
`SMOKE_DOCKER_ARGS=--network host SMOKE_URL=http://127.0.0.1:8080 DB_HOST=127.0.0.1` instead, as CI does.
Re-scan each built image with trivy afterwards. For `database/Dockerfile` the build is the whole check
an agent can run: a Postgres major or an extension upgrade on the real volume is a planning issue.

## PR conventions

- Branch `chore/deps-<job>-<YYYY-MM-DD>` from `origin/main`. Stage explicit paths only.
- Title: `chore(deps): security fixes <YYYY-MM-DD>` (security) or `chore(deps): dependency updates <YYYY-MM-DD>` (upgrades).
- Body: the `/pr` skill's template (Why, Summary, Evidence, Merge Danger). Put deps-run's **Changes** and
  **Escalated** tables in Summary and the **Validation** commands and results in Evidence. Write it to a
  file, pass `--body-file`, then check it with `gh pr view`.
- Refs: link the run's issue if there is one (`Closes #N`, as earlier sweeps did). With no issue, leave the
  line out.
- No AI attribution: no `Co-Authored-By` trailer and no generated-with footer.
- Escalations that need a planning issue: `gh issue create` with the `dependencies` and `needs-triage` labels.
- If an earlier `chore/deps-*` PR is still open, drop the rows it already moves (read its diff) and say so
  in the body.

## Standing holds

- `postgres:17` → 18 in `database/Dockerfile`: a major that needs a data-directory migration (#46 closed,
  #51). Don't re-escalate it each run.
