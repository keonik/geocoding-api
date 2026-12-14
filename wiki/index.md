# Wiki index

Agent memory for this repo: short, interlinked pages that future sessions read before working here. Seeded 2026-12-14 at `keonik/geocoding-api@a06e152`.

## Start here

- [Where knowledge lives](knowledge-map.md): which doc, script or PR answers which question.

## Decisions

- [A push to main deploys](decision-push-deploys.md): no gate between `main` and production, and what that means for PRs and dependency updates.

## Recurring problems

- [Wrong data with no error](problem-silent-wrong-data.md): migrations, tests and queries that damaged or dropped data while reporting success.
- [Doc drift](problem-doc-drift.md): where the docs disagree with the code, found 2026-12-14.

## Conventions

- One page per thing: a decision, a recurring problem or a subsystem. Link related pages.
- Cite sources (issues, PRs, docs); don't copy them. If a fact lives in `AGENTS.md`, `.agents/run.md` or `docs/`, link to it.
- Date every claim and cite `keonik/geocoding-api@<sha>` for claims about code. Never write a bare "currently".
- When something changes, add a new dated claim and mark the old one _superseded_. Leave the old text as written.
- Public repo: nothing personal or host-specific (hostnames, IPs, machines, private repos).
