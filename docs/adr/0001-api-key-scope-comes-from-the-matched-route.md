---
status: accepted
summary: An API key's required scope is looked up from the route echo matched, never read from the URL; an unlisted route is refused, an unrouted request keeps its 404.
governs:
  - middleware/scopes.go
  - middleware/auth.go
---

# API key scope comes from the matched route

The scope an endpoint demands used to be a ladder of `strings.Contains` over the request path. It answered correctly by coincidence of check order, and a county named Searcy (`/counties/searcy`) demanded the `search` scope. The scope is now looked up in `routeScopes`, keyed by the route pattern echo registered, so no parameter value can change it.

## Rules

- **Table, not substring.** `ScopeForRequest` and `endpointFor` read `c.Path()` (the pattern), never the URL. The same name is recorded as `usage_records.endpoint`.
- **Unlisted route is refused.** A route missing from `routeScopes`, or a tile layer missing from `tileLayerScopes`, has no scope and is refused, so a new endpoint is closed until it says what it needs. The routing-table tests in package main fail if a protected route is missing, or a table entry is stale (`ScopedRoutes` exists for that check).
- **Tile scope follows the layer.** `tileRoute` is the one route whose scope is not fixed by its pattern; a county tile needs the county scope.
- **Two inherited oddities stay.** `/addresses/search` demands `search` (not `addresses`) and `/counties/bounds/search` demands `search` (not `counties`), because the old `/search` check sat first. Issued keys carry the scope they have been using; moving the requirement silently would lock working integrations out or open closed ones. Change it deliberately, as a migration of keys, not as a cleanup.
- **Unrouted requests are not authorised.** A request that matched no endpoint has an empty `c.Path()`, or one ending in `*` (echo's catch-all, registered when a group carries middleware). `ScopeForRequest` reports `routed=false` and `APIKeyAuth` lets echo's 404 through. Answering 403 told callers their key lacked permission for a route that does not exist and hid the real 404. No real route ends in `*`.

## Consequences

Counties named like another endpoint now demand `counties`, and their `usage_records.endpoint` moved with it.
