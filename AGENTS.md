# geocoding-api

## Agent skills

### Issue tracker

GitHub Issues on `keonik/geocoding-api`, via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The five default triage roles, each label named after its role. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` and `docs/adr/` at the repo root (neither exists yet; `/domain-modeling` creates them when needed). See `docs/agents/domain.md`.

### Dependency runs

`.workflow/automations/deps/units.md`: mode, risk tiers and exceptions for the `dependencies` skill.

Run and validate steps: `.agents/run.md`

Agent memory (decisions, recurring problems, doc drift): `wiki/index.md`. Read it before working here.

### Comments

Before planning or editing, run `bun run adrs <paths>` and read what it lists; when you change a rule an ADR in `docs/adr/` records, update that ADR in the same PR.

No new comments. A reason goes in a name, a test name, an ADR or a `wiki/decision-*.md` page. `scripts/comments.sh check` fails on a new comment; when it reports a stale baseline, run `scripts/comments.sh baseline`. A renamed file carries its baseline entry by hand. Settings: `docs/agents/delete-comment.md`.
