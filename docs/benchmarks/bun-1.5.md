# Bun 1.5.0 vs 1.4.5 (frontend toolchain)

Bun 1.5.0 changes nothing measurable for this repo's frontend install, test, type check or build, and no code change was needed. Bun is only a build and test tool here: the shipped artifact is a Go binary plus static files, so there is no Bun server, cold start or request path to measure.

Commit `933b5e3`, macOS arm64, Bun 1.4.5 (`npm i bun@1.4.5`) and 1.5.0, 7 interleaved runs each, medians in seconds (min to max). 5-minute load average was 3.8 to 4.1 throughout, so absolute numbers are noisy but both sides saw the same load.

| Metric (`frontend/`) | 1.4.5 | 1.5.0 | Verdict |
| --- | --- | --- | --- |
| `bun install --frozen-lockfile` (warm cache) | 0.48 (0.45 to 0.55) | 0.47 (0.45 to 0.47) | same within noise |
| `bun run test` (14 tests) | 0.39 (0.38 to 0.43) | 0.37 (0.34 to 0.37) | same within noise |
| `bun x tsc -b` | 0.77 (0.74 to 0.79) | 0.78 (0.75 to 0.80) | same |
| `bun x vite build` | 1.84 (1.78 to 1.89) | 1.83 (1.82 to 1.84) | same |
| `static-new/` size | 1104 KB | 1104 KB | identical |

Raw runs ran `rm -rf node_modules` first, then each step in turn, alternating the two binaries.

## Tried and not kept

Swapping `@happy-dom/global-registrator` for bunfig `[test] environment = "happy-dom"` (plus `happy-dom` as the dev dependency) passed all tests on both versions but made the suite slower: 0.45 s (0.43 to 0.48) vs 0.37 to 0.42 s with the registrator, on 1.5.0 and 1.4.5 alike. It saves only a three-line setup file, so it was not kept.

## AOT

`bun compile --aot` does not apply: no Bun program is shipped. The Dockerfile only runs `bun install` and `bun run build` in a build stage, and the runtime image is Alpine with the Go binary.

## Pins

Nothing here pins Bun: the Dockerfile uses `oven/bun` (floating) and CI uses `oven-sh/setup-bun` without `bun-version`, so both pick up 1.5 already. `bun.lock` is unchanged. `bun x --bun vite build` and `bun run dev` (dev server answers 200) also work on 1.5.0.
