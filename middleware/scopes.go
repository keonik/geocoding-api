package middleware

import (
	"strings"

	"github.com/labstack/echo/v5"
)

var routeScopes = map[string]string{
	"/api/v1/coverage": "coverage",

	"/api/v1/geocode/:zipcode": "geocode",
	"/api/v1/geocode/batch":    "geocode",
	"/api/v1/reverse":          "reverse",
	"/api/v1/reverse/batch":    "reverse",
	"/api/v1/enrich":           "enrich",
	"/api/v1/search":           "search",

	"/api/v1/distance/:from/:to":        "distance",
	"/api/v1/nearby/:zipcode":           "nearby",
	"/api/v1/proximity/:center/:target": "proximity",

	"/api/v1/addresses":        "addresses",
	"/api/v1/addresses/:id":    "addresses",
	"/api/v1/addresses/search": "search",
	"/api/v1/address/validate": "addresses",

	"/api/v1/counties":                "counties",
	"/api/v1/counties/:name":          "counties",
	"/api/v1/counties/:name/boundary": "counties",
	"/api/v1/counties/bounds/search":  "search",

	"/api/v1/cities":      "cities",
	"/api/v1/cities/:id":  "cities",
	"/api/v1/cities/zips": "cities",

	"/api/v1/states":                      "states",
	"/api/v1/states/lookup":               "states",
	"/api/v1/states/:identifier":          "states",
	"/api/v1/states/:identifier/boundary": "states",
}

const tileRoute = "/api/v1/tiles/:layer/:z/:x/:y"

var tileLayerScopes = map[string]string{
	"counties": "counties",
	"states":   "states",
}

const unroutedSuffix = "*"

func ScopeForRequest(c *echo.Context) (scope string, routed bool) {
	route := c.Path()
	if route == "" || strings.HasSuffix(route, unroutedSuffix) {
		return "unknown", false
	}
	if scope, ok := ScopeForRoute(route, c.Param("layer")); ok {
		return scope, true
	}
	return "unknown", true
}

func ScopeForRoute(route, tileLayer string) (string, bool) {
	if route == tileRoute {
		scope, ok := tileLayerScopes[tileLayer]
		return scope, ok
	}
	scope, ok := routeScopes[route]
	return scope, ok
}

func endpointFor(c *echo.Context) string {
	scope, _ := ScopeForRequest(c)
	return scope
}

func ScopedRoutes() []string {
	routes := make([]string, 0, len(routeScopes)+1)
	for route := range routeScopes {
		routes = append(routes, route)
	}
	return append(routes, tileRoute)
}
