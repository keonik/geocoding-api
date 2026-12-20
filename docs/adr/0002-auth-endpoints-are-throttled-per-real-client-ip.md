---
status: accepted
summary: Unauthenticated auth endpoints are rate limited per client IP, and the IP comes from CF-Connecting-IP or the socket peer, never a caller-written X-Forwarded-For.
governs:
  - middleware/ratelimit.go
  - main.go
---

# Auth endpoints are throttled per real client IP

`/auth/login` and `/auth/register` sit outside `APIKeyAuth`, so the key quota never applied to them. `AuthRateLimiter` throttles them per client IP, and the defaults are deliberately tight: each login runs a bcrypt comparison, so an attacker needs no volume to burn CPU, the endpoint is the credential-stuffing surface, and a person touches it a handful of times a minute at most. `AUTH_RATE_PER_MINUTE` and `AUTH_RATE_BURST` tune it; `AUTH_RATE_PER_MINUTE=0` disables it by returning a pass-through (a limiter built with a zero rate would reject everything). Disabling is for load testing, never production.

## Rules

- **The limiter is only as good as `RealIP`.** `X-Forwarded-For` is an ordinary request header; a limiter keyed on it limits nothing, and each forged value also adds an entry to the visitor map, which grows without bound. `ConfigureIPExtractor` is applied unconditionally in `main.go`; removing it makes the limiter decorative.
- **Extractor order.** Prefer `CF-Connecting-IP`, else the socket peer; never XFF. Behind Cloudflare (this deployment) Cloudflare strips inbound copies of that header and sets its own, so it is trustworthy. Using the socket peer alone would put every user behind one Cloudflare bucket and throttle everyone together at the login limit. Where the origin is reachable around Cloudflare an attacker can forge `CF-Connecting-IP`, but could equally forge XFF before, so nothing is lost.
- **`TRUST_CLOUDFLARE_IP=false`** restores the legacy XFF handling for a deployment that truly needs it, and reopens the bypass.
- **Same answer feeds analytics.** `RecordUsage` stores `c.RealIP()` as `ip_address` on every metered call, so a wrong extractor corrupts usage analytics too.
- **Retry-After** is the wait for one token to refill, the soonest a denied caller can succeed.
- **Idle visitors** are forgotten after longer than the refill window, so a limiter is not discarded while it still holds a deficit.
