---
status: accepted
summary: The frontend is linted with `bun lint` and type checked with `bun check`, both from `package.json` scripts that pass `--no-script`; eslint is not a dependency.
governs:
  - frontend/package.json
  - frontend/eslint.config.js
  - .github/workflows/ci.yml
---

# Frontend lint and type check run on Bun

`bun lint` reads `frontend/eslint.config.js` unchanged and runs the same 72 rules (71 natively, `react-refresh` in JavaScript); `bun check` reports what `tsc` 7 reported. A script named `lint` or `check` makes the bare command run that script, so the scripts call `bun lint --no-script` and `bun check --no-script`.

## Rules

- **Keep the ESLint config file.** `bun lint` loads it, so `@eslint/js`, `typescript-eslint`, the two plugins and `globals` stay as dev dependencies. `eslint` itself and `@typescript/native` do not.
- **No formatter.** The repo never had one; `bun fmt` would reformat 56 files, so it is not wired in.
- **Kept:** `vite build` and Playwright e2e.
