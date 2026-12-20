package middleware

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"geocoding-api/handlers"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
)

const (
	defaultAuthRatePerMinute = 12
	defaultAuthBurst         = 5
	authVisitorTTL           = 10 * time.Minute
)

func AuthRateLimiter() echo.MiddlewareFunc {
	perMinute := envInt("AUTH_RATE_PER_MINUTE", defaultAuthRatePerMinute)
	if perMinute <= 0 {
		return func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c *echo.Context) error { return next(c) }
		}
	}

	burst := envInt("AUTH_RATE_BURST", defaultAuthBurst)
	if burst <= 0 {
		burst = defaultAuthBurst
	}

	store := echomiddleware.NewRateLimiterMemoryStoreWithConfig(
		echomiddleware.RateLimiterMemoryStoreConfig{
			Rate:      float64(perMinute) / 60.0,
			Burst:     burst,
			ExpiresIn: authVisitorTTL,
		},
	)

	retryAfterSeconds := int((time.Minute / time.Duration(perMinute)).Seconds()) + 1
	retryAfterHeader := strconv.Itoa(retryAfterSeconds)

	return echomiddleware.RateLimiterWithConfig(echomiddleware.RateLimiterConfig{
		Store: store,
		IdentifierExtractor: func(c *echo.Context) (string, error) {
			return c.RealIP(), nil
		},
		DenyHandler: func(c *echo.Context, identifier string, err error) error {
			c.Response().Header().Set("Retry-After", retryAfterHeader)
			return c.JSON(http.StatusTooManyRequests, handlers.GeocodeResponse{
				Success: false,
				Error:   "Too many authentication attempts. Please wait and try again.",
				Data: map[string]interface{}{
					"retry_after_seconds": retryAfterSeconds,
					"limit_per_minute":    perMinute,
				},
			})
		},
		ErrorHandler: func(c *echo.Context, err error) error {
			return c.JSON(http.StatusForbidden, handlers.GeocodeResponse{
				Success: false,
				Error:   "Could not identify client for rate limiting",
			})
		},
	})
}

func ConfigureIPExtractor(e *echo.Echo) {
	if os.Getenv("TRUST_CLOUDFLARE_IP") == "false" {
		log.Println("TRUST_CLOUDFLARE_IP=false: using echo's legacy X-Forwarded-For handling, which a caller can forge")
		e.IPExtractor = echo.LegacyIPExtractor()
		return
	}

	e.IPExtractor = func(req *http.Request) string {
		if ip := req.Header.Get("CF-Connecting-IP"); ip != "" {
			return ip
		}
		return echo.ExtractIPDirect()(req)
	}
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}
