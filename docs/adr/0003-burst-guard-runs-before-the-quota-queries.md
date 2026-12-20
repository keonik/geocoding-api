---
status: accepted
summary: APIKeyAuth sheds floods with an in-memory burst guard before any quota query, records no usage row for the refusal, and rejects over-limit callers with a consistent 429 shape.
governs:
  - middleware/auth.go
  - middleware/metrics.go
---

# Burst guard runs before the quota queries

## Rules

- **Burst guard first.** It is in memory with no round trip, so a flood is shed before it costs a database read. That is its purpose; do not move it after the quota queries.
- **A burst rejection is not written to `usage_records`.** A row per refusal would turn a flood into the database load being shed, and the caller was not served. `RecordRateLimitRejection` counts it, labelled by the scope that ran out, so an alert can tell "API down" from "customer hit their plan limit".
- **One token at the guard, the rest in the handler.** The request's weight is unknown there. A batch charges its remaining items in the handler, as it re-checks quota against its real size. Values the usage goroutine needs, including `BillableUnits`, are read before it starts: the context must not be touched once the request has returned.
- **A burst 429 carries no `X-API-Usage` block**: those numbers come from the quota query this path skips. Retry-After and the scope header are present.
- **Retry-After rounds up, minimum one second.** 1.2 s reported as 1 invites a retry that is refused again; 0 invites an immediate retry.
- **429 bodies share field names.** `retry_after` is a number and `limit` the limit in every 429, so a client parsing generically needs one case. The plan-limit 429 keeps `current_usage` and `monthly_limit`, now describing the cap that tripped; the message names the cap that tripped (daily or monthly), and a key cap is named as the key's own, so the owner checks the key rather than upgrading a plan with room left.
- **Key cap is checked after the plan and fails open.** A key cap can only be tighter than the owner's plan. A read error is logged, not enforced: failing closed would take the API down over a feature most keys do not use, and the plan limit still applies. Over-limit and key-limit rejections are recorded non-billable.
- **`BURST_PER_SECOND`** overrides every plan; 0 disables the guard (load testing only). It is read once at startup because `os.Getenv` takes a process-wide lock on a path every request walks.
