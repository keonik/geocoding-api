# Wiki index

Agent memory for this repo: short, interlinked pages that future sessions read before working here. Seeded 2026-12-14 at `keonik/geocoding-api@a06e152`.

## Start here

- [Where knowledge lives](knowledge-map.md): which doc, script or PR answers which question.

## Decisions

- [A push to main deploys](decision-push-deploys.md): no gate between `main` and production, and what that means for PRs and dependency updates.

## Recurring problems

- [Wrong data with no error](problem-silent-wrong-data.md): migrations, tests and queries that damaged or dropped data while reporting success.
- [Doc drift](problem-doc-drift.md): where the docs disagree with the code, found 2026-12-14.
- [Dependency holds](problem-dependency-holds.md): dependency fixes waiting on upstream, and the workarounds to remove when they land.

## Conventions

Pages follow the `wiki` skill (keonik/skills). Cite code as `keonik/geocoding-api@<sha>`.
