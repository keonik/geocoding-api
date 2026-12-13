# Deps units: geocoding-api

- **Base branch:** `main`. A push to main deploys to production, so a person merges every deps PR.
- **Mode:** `safe-path`.

Validate steps are the named steps in AGENTS.md "Run and validate".

| Unit | Path | Skill | Tiers | Validate steps |
|---|---|---|---|---|
| api | `go.mod` | deps-go | 1 (echo, pq, jwt, x/crypto) | Go checks, govulncheck, API vs main, Images |
| frontend | `frontend/` | deps-bun | 2 (Radix, lucide-react, recharts, sonner, TanStack Router, Tailwind, Vite); 0 (types, eslint, TypeScript, Playwright) | Frontend checks, Browser tests vs main, Images |
| docs | root `package.json` | deps-bun | 0 (`@scalar/cli`, dev and CI only) | Docs checks |
| images | `Dockerfile`, `database/Dockerfile`, `ci.yml` `postgis/postgis` | deps-images | — | Images, trivy re-scan of both built images |

## Repo rules

- `frontend/` and the root are separate bun projects, each with its own `bun.lock`: run bun commands
  (outdated, audit, why, update, dedupe, frozen install) in the unit's directory. Use the validate steps,
  not deps-bun's `validate.sh`, which stops at its Bun-pin lookup in this repo.
- govulncheck runs at the builder image's Go (see the step); CI runs it at `go.mod`'s `go` line, so a stdlib
  fix means raising that line too.
- `frontend` failed `bun dedupe --check` on main when this file was written: dedupe it in its own first commit.
- `postgis/postgis` in CI tracks the PostGIS that `database/Dockerfile` installs (3.7 when written).
- `postgres:17` → 18 is a standing hold: a data-directory migration (#46, #51).

## PR conventions

- Title: `chore(deps): security fixes <YYYY-MM-DD>` or `chore(deps): dependency updates <YYYY-MM-DD>`.
- Body: the `/pr` template; deps-run's Changes and Escalated tables go in Summary, Validation in Evidence.
- Refs: `Closes #N` when the run has an issue.
- Planning issues: `gh issue create --label dependencies --label needs-triage`.
