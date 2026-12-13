# geocoding-api

## Agent skills

### Issue tracker

GitHub Issues on `keonik/geocoding-api`, via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage roles, each label named after its role. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` and `docs/adr/` at the repo root (neither exists yet; `/domain-modeling` creates them when needed). See `docs/agents/domain.md`.

### Dependency runs

`.workflow/automations/deps/units.md`: units, validation and PR conventions for `deps-run` and `deps-audit`.

## Run and validate

CI (`.github/workflows/ci.yml`) runs every step below; run them locally the same way. Steps that compare
with main need a main checkout: `git worktree add --detach <base> origin/main`.

Needs: Go per `go.mod`, the latest Bun, Node ≥ 24 (`@scalar/cli`), Docker with buildx (`database/Dockerfile`
uses a heredoc `COPY`), and a throwaway Postgres for the DB steps:

```sh
docker run -d --name pg -e POSTGRES_USER=geo -e POSTGRES_PASSWORD=geo -e POSTGRES_DB=geocoding_db \
  -p 127.0.0.1:55432:5432 "postgis/postgis:$(grep -o 'postgis/postgis:[^ ]*' .github/workflows/ci.yml | cut -d: -f2)"
docker exec pg pg_isready -U geo -d geocoding_db      # repeat until ready
```

- **Go checks:** `test -z "$(gofmt -l .)" && go build ./... && go vet ./... && go test ./... -timeout 5m`
  (DB-backed tests skip without Postgres). Then `go mod verify && go mod tidy && git diff --exit-code go.mod go.sum`.
- **govulncheck:** at the Go the builder image ships:
  `GOTOOLCHAIN=$(docker run --rm golang:1.27-alpine go env GOVERSION) go run golang.org/x/vuln/cmd/govulncheck@latest ./...`.
- **API vs main:** builds and runs both binaries, each migrating and loading its own empty database, and
  compares their responses (`apicompare/`). `docker exec pg createdb -U geo geocoding_base`, then
  `DB_HOST=127.0.0.1 DB_PORT=55432 DB_USER=geo DB_PASSWORD=geo BASE_DB_NAME=geocoding_base NEW_DB_NAME=geocoding_db bash scripts/api-compare.sh <base> .`
- **Frontend checks** (in `frontend/`): `bun install --frozen-lockfile && bunx tsc -b && bunx eslint . && bun run test && bunx vite build`.
  eslint warnings are allowed.
- **Browser tests vs main** (in `frontend/`): screenshots against main's build in Chromium and WebKit, plus
  the Vite dev-server HMR test. `(cd <base>/frontend && bun install --frozen-lockfile && bun run build)`,
  `bun run build && bun run e2e:install`, then `bash e2e/compare-with-base.sh <base>/frontend <fresh dir>`.
  Every test passes and no new snapshot is written; a deliberate pixel change goes in `e2e/visual-changes.txt`.
- **Docs checks** (repo root): `bun install --frozen-lockfile && bun run validate`, then
  `npx --yes @redocly/cli@1.25.11 lint api-docs.yaml`. Then for `docs` and `docs:dev`: start it, wait until
  `curl -fsS http://127.0.0.1:3001/` shows `Scalar API Reference`, stop it, and check the port is free again.
- **Images:** build both, then run the API image on the built DB image and smoke it (`/health`, app shell,
  JS bundle, `/admin` fallback, API rejects a missing key):

  ```sh
  docker buildx build --load --platform linux/amd64 -t geo-api .
  docker buildx build --load --platform linux/amd64 -t geo-db database
  docker run -d --name geo-db -e POSTGRES_USER=geo -e POSTGRES_PASSWORD=geo -e POSTGRES_DB=geocoding_db \
    -p 127.0.0.1:55433:5432 geo-db                     # pg_isready as above
  DB_HOST=host.docker.internal DB_PORT=55433 DB_USER=geo DB_PASSWORD=geo DB_NAME=geocoding_db \
    bash scripts/container-smoke.sh geo-api
  docker exec geo-db psql -U geo -d geocoding_db -tAc "select extname from pg_extension"  # postgis, vector, pg_trgm
  ```

  On Linux use `SMOKE_DOCKER_ARGS=--network host SMOKE_URL=http://127.0.0.1:8080 DB_HOST=127.0.0.1`, as CI does.
