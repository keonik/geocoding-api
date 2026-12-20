---
status: accepted
summary: Rate-limit and session headers are registered in an echo Before hook, and UsageHeader reuses the status APIKeyAuth computed instead of querying again.
governs:
  - middleware/auth.go
---

# Rate-limit headers are set before the handler writes

Echo flushes the header block on the handler's first write, which for every handler here is `c.JSON`. A `Header().Set()` after `next()` mutates a map that has already been flushed: `httptest.ResponseRecorder.Header()` returns the live map and shows it, real clients never see it. These headers once never reached the wire while the tests stayed green. A `Before` hook runs at `WriteHeader` time, while the block can still change.

## Rules

- **Register before `next()`.** `UsageHeader`, `setSessionHeaders` and `denyBurst` all set headers before the body is written. Tests of header behaviour must go over a real connection, as `TestUsageHeadersReachAnHTTPClient` does.
- **`UsageHeader` reads the `RateLimitStatus` that `APIKeyAuth` left on the context.** It used to call `CheckRateLimit` a second time for three integers, repeating the plan lookup and both usage aggregates on every request. If the status is absent the headers are omitted; do not re-query as a fallback. Only a route without `APIKeyAuth` ahead of it lacks one, and none exists.
- **The per-second rate goes on every served response**, so callers learn their pace without being refused.
- **A session token is decided before the handler runs**, so the headers can say what happened and `RecordUsage` bills on the same answer.
