# Deps units

Mode: safe-path            <!-- a push to main deploys, so a person merges every deps PR -->
Validation: see .agents/run.md   <!-- images also get a trivy re-scan of both built images -->
Holds: wiki/problem-dependency-holds.md

## Risk tiers
- Tier 2: TanStack Router, Vite (frontend: they change what renders)
- Tier 0: `@scalar/cli` (root `package.json`, dev and CI only)

## Exceptions
- skip `docker-compose.yml`: only builds `Dockerfile` and `database/Dockerfile`, no `image:` lines
- `.github/workflows/ci.yml` `postgis/postgis`: tracks the PostGIS that `database/Dockerfile` installs (3.7 when written); bump them together
- `database/Dockerfile` `postgres:17` → 18: data-directory migration (#46, #51); survey, no PR
- bun's `validate.sh`: stops at its Bun-pin lookup in this repo; use the steps in `.agents/run.md`
