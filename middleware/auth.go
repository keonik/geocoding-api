package middleware

import (
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"geocoding-api/handlers"
	"geocoding-api/models"
	"geocoding-api/services"

	"github.com/labstack/echo/v5"
)

func BillableUnits(c *echo.Context) int {
	if n, ok := c.Get(services.BillableUnitsKey).(int); ok && n > 1 {
		return n
	}
	return 1
}

const rateLimitStatusKey = "rate_limit_status"

func scopeLabel(scope string) string {
	if scope == services.ScopeDaily {
		return "Daily"
	}
	return "Monthly"
}

func APIKeyAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			path := c.Request().URL.Path
			skipPaths := []string{
				"/docs",
				"/api-docs",
				"/openapi",
				"/swagger",
				"/spec",
				"/api/v1/auth/register",
				"/api/v1/auth/login",
				"/api/v1/auth/plans",
				"/api/v1/health",
			}

			for _, skipPath := range skipPaths {
				if strings.HasPrefix(path, skipPath) {
					return next(c)
				}
			}

			var apiKey string

			if xApiKey := c.Request().Header.Get("X-API-Key"); xApiKey != "" {
				apiKey = xApiKey
			} else if authHeader := c.Request().Header.Get("Authorization"); authHeader != "" {
				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) != 2 || parts[0] != "Bearer" {
					return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
						Success: false,
						Error:   "Invalid authorization format. Use 'Authorization: Bearer your-api-key' or 'X-API-Key: your-api-key'",
					})
				}
				apiKey = parts[1]
			} else {
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "API key required. Include 'Authorization: Bearer your-api-key' or 'X-API-Key: your-api-key' header",
				})
			}

			startTime := time.Now()

			user, keyRecord, err := services.Auth.ValidateAPIKey(apiKey)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Invalid API key",
				})
			}

			if perSecond := burstLimitFor(user.PlanType); perSecond > 0 {
				if ok, wait := services.KeyBursts.AllowN(keyRecord.ID, perSecond, 1, time.Now()); !ok {
					return denyBurst(c, perSecond, user.PlanType, wait)
				}
				c.Set(services.BurstLimitKey, perSecond)
			}

			status, err := services.Auth.CheckRateLimitStatus(user.ID)
			if err != nil {
				return c.JSON(http.StatusInternalServerError, handlers.GeocodeResponse{
					Success: false,
					Error:   "Failed to check rate limit",
				})
			}
			c.Set(rateLimitStatusKey, status)

			if !status.Within {
				overLimitEndpoint := endpointFor(c)
				method := c.Request().Method
				statusCode := http.StatusTooManyRequests
				responseTime := int(time.Since(startTime).Milliseconds())
				ipAddress := c.RealIP()
				userAgent := c.Request().UserAgent()

				go func() {
					err := services.Auth.RecordUsage(
						user.ID, keyRecord.ID, overLimitEndpoint, method,
						statusCode, responseTime, ipAddress, userAgent, false, 1,
					)
					if err != nil {
						log.Printf("Failed to record over-limit usage: %v", err)
					}
				}()

				scopeUsage, scopeLimit, reset := status.Limit()
				scope := status.Exceeded

				RecordRateLimitRejection(scope)

				retryAfter := int(time.Until(reset).Seconds())
				if retryAfter < 1 {
					retryAfter = 1
				}
				c.Response().Header().Set("Retry-After", strconv.Itoa(retryAfter))
				c.Response().Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
				c.Response().Header().Set("X-RateLimit-Scope", scope)

				return c.JSON(http.StatusTooManyRequests, handlers.GeocodeResponse{
					Success: false,
					Error:   scopeLabel(scope) + " API limit exceeded",
					Data: map[string]interface{}{
						"current_usage": scopeUsage,
						"monthly_limit": scopeLimit,
						"limit":         scopeLimit,
						"limit_scope":   scope,
						"monthly_usage": status.MonthlyUsage,
						"monthly_cap":   status.MonthlyLimit,
						"daily_usage":   status.DailyUsage,
						"daily_cap":     status.DailyLimit,
						"resets_at":     reset.UTC().Format(time.RFC3339),
						"retry_after":   retryAfter,
						"plan_type":     user.PlanType,
						"upgrade_info":  "Consider upgrading your plan for higher limits",
					},
				})
			}

			keyStatus, err := services.Auth.CheckKeyLimit(keyRecord.ID)
			if err != nil {
				log.Printf("Failed to check key limit for key %d: %v", keyRecord.ID, err)
			} else if keyStatus.HasCap() {
				c.Set(services.KeyLimitStatusKey, keyStatus)
			}
			if keyStatus != nil && keyStatus.Exceeded != "" {
				scopeUsage, scopeLimit, reset := keyStatus.Limit()
				RecordRateLimitRejection(keyStatus.Exceeded)

				retryAfter := int(time.Until(reset).Seconds())
				if retryAfter < 1 {
					retryAfter = 1
				}
				c.Response().Header().Set("Retry-After", strconv.Itoa(retryAfter))
				c.Response().Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
				c.Response().Header().Set("X-RateLimit-Scope", keyStatus.Exceeded)

				endpointName, method, ip, ua := endpointFor(c), c.Request().Method, c.RealIP(), c.Request().UserAgent()
				elapsed := int(time.Since(startTime).Milliseconds())
				go func() {
					if err := services.Auth.RecordUsage(user.ID, keyRecord.ID, endpointName, method,
						http.StatusTooManyRequests, elapsed, ip, ua, false, 1); err != nil {
						log.Printf("Failed to record key-limit rejection: %v", err)
					}
				}()

				return c.JSON(http.StatusTooManyRequests, handlers.GeocodeResponse{
					Success: false,
					Error:   "This API key has reached its own limit",
					Data: map[string]interface{}{
						"limit_scope": keyStatus.Exceeded,
						"usage":       scopeUsage,
						"limit":       scopeLimit,
						"resets_at":   reset.UTC().Format(time.RFC3339),
						"retry_after": retryAfter,
						"key_name":    keyRecord.Name,
						"message":     "Raise or remove this key's cap, or use a different key; your plan itself still has allowance",
					},
				})
			}

			endpoint, routed := ScopeForRequest(c)
			if routed && !services.Auth.HasPermission(keyRecord, endpoint) {
				return c.JSON(http.StatusForbidden, handlers.GeocodeResponse{
					Success: false,
					Error:   "API key does not have permission for this endpoint",
					Data: map[string]interface{}{
						"endpoint":              endpoint,
						"required_permission":   endpoint,
						"available_permissions": keyRecord.Permissions,
					},
				})
			}

			billable := true
			if token := c.QueryParam("session"); token != "" {
				if !services.SessionEligible(c.Path()) {
					return c.JSON(http.StatusBadRequest, handlers.GeocodeResponse{
						Success: false,
						Error:   "Session tokens apply to /addresses/search only",
						Data: map[string]interface{}{
							"endpoint": path,
							"message":  "Drop the session parameter, or send this call to /addresses/search",
						},
					})
				}
				if !services.ValidSessionToken(token) {
					return c.JSON(http.StatusBadRequest, handlers.GeocodeResponse{
						Success: false,
						Error:   "Malformed session token",
						Data: map[string]interface{}{
							"message": "8 to 64 characters of letters, digits, and _.:- -- a UUID is ideal",
						},
					})
				}
				state := services.Sessions.Count(keyRecord.ID, token, time.Now())
				billable = state.Billed
				RecordSessionCall(state.Billed)
				echoResponse(c).Before(func() { setSessionHeaders(c, state) })
			}

			c.Set("user", user)
			c.Set("api_key", keyRecord)
			c.Set("start_time", startTime)

			err = next(c)

			responseTime := int(time.Since(startTime).Milliseconds())
			method := c.Request().Method
			_, statusCode := echo.ResolveResponseStatus(c.Response(), nil)
			ipAddress := c.RealIP()
			userAgent := c.Request().UserAgent()

			units := BillableUnits(c)

			go func() {
				err := services.Auth.RecordUsage(
					user.ID, keyRecord.ID, endpoint, method,
					statusCode, responseTime, ipAddress, userAgent, billable, units,
				)
				if err != nil {
					log.Printf("Failed to record usage: %v", err)
				}
			}()

			return err
		}
	}
}

func RequireUserAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Authorization header required",
				})
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Invalid authorization format. Use 'Bearer <token>'",
				})
			}

			tokenString := parts[1]

			claims, err := services.Auth.ValidateJWT(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Invalid or expired token",
				})
			}

			c.Set("user_id", claims.UserID)
			c.Set("user_email", claims.Email)
			c.Set("is_admin", claims.IsAdmin)
			c.Set("jwt_claims", claims)

			return next(c)
		}
	}
}

func UsageHeader() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			echoResponse(c).Before(func() {
				h := c.Response().Header()

				if perSecond, ok := c.Get(services.BurstLimitKey).(int); ok && perSecond > 0 {
					h.Set("X-RateLimit-Limit-Second", strconv.Itoa(perSecond))
				}

				status, ok := c.Get(rateLimitStatusKey).(*services.RateLimitStatus)
				if !ok {
					return
				}

				h.Set("X-API-Usage-Current", strconv.Itoa(status.MonthlyUsage))
				h.Set("X-API-Usage-Limit", strconv.Itoa(status.MonthlyLimit))
				h.Set("X-API-Usage-Daily", strconv.Itoa(status.DailyUsage))
				h.Set("X-API-Usage-Daily-Limit", strconv.Itoa(status.DailyLimit))
				if status.PlanType != "" {
					h.Set("X-API-Plan", status.PlanType)
				}
				if !status.Unlimited() {
					h.Set("X-RateLimit-Reset", strconv.FormatInt(status.DailyReset.Unix(), 10))
				}
			})

			return next(c)
		}
	}
}

func isAdminEmail(email string) bool {
	adminEmails := os.Getenv("ADMIN_EMAILS")
	if adminEmails == "" {
		return false
	}

	emails := strings.Split(adminEmails, ",")
	for _, adminEmail := range emails {
		if strings.TrimSpace(adminEmail) == email {
			return true
		}
	}
	return false
}

func RequireAdminAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			log.Printf("[AdminAuth] Request: %s %s", c.Request().Method, c.Request().URL.Path)

			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				log.Println("[AdminAuth] No Authorization header")
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Authorization header required",
				})
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				log.Println("[AdminAuth] Invalid authorization format")
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Invalid authorization format. Use 'Bearer <token>'",
				})
			}

			tokenString := parts[1]

			claims, err := services.Auth.ValidateJWT(tokenString)
			if err != nil {
				log.Printf("[AdminAuth] Invalid token: %v", err)
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "Invalid or expired token",
				})
			}

			log.Printf("[AdminAuth] Token valid for user ID: %d", claims.UserID)

			user, err := services.Auth.GetUserByID(claims.UserID)
			if err != nil {
				log.Printf("[AdminAuth] User not found: %v", err)
				return c.JSON(http.StatusUnauthorized, handlers.GeocodeResponse{
					Success: false,
					Error:   "User not found",
				})
			}

			if !user.IsAdmin && !isAdminEmail(user.Email) {
				log.Printf("[AdminAuth] User %s is not admin", user.Email)
				return c.JSON(http.StatusForbidden, handlers.GeocodeResponse{
					Success: false,
					Error:   "Admin privileges required",
				})
			}

			log.Printf("[AdminAuth] Admin access granted for user: %s (ID: %d)", user.Email, user.ID)

			c.Set("user_id", user.ID)
			c.Set("user_email", user.Email)
			c.Set("is_admin", true)
			c.Set("user", user)

			return next(c)
		}
	}
}

func denyBurst(c *echo.Context, perSecond int, planType string, wait time.Duration) error {
	retryAfter := int(math.Ceil(wait.Seconds()))
	if retryAfter < 1 {
		retryAfter = 1
	}
	RecordRateLimitRejection(services.ScopeBurst)
	c.Response().Header().Set("Retry-After", strconv.Itoa(retryAfter))
	c.Response().Header().Set("X-RateLimit-Scope", services.ScopeBurst)
	c.Response().Header().Set("X-RateLimit-Limit-Second", strconv.Itoa(perSecond))
	return c.JSON(http.StatusTooManyRequests, handlers.GeocodeResponse{
		Success: false,
		Error:   "Too many requests per second for this API key",
		Data: map[string]interface{}{
			"limit":       perSecond,
			"limit_scope": services.ScopeBurst,
			"retry_after": retryAfter,
			"plan_type":   planType,
		},
	})
}

var burstOverride = envInt("BURST_PER_SECOND", -1)

func burstLimitFor(planType string) int {
	if burstOverride >= 0 {
		return burstOverride
	}
	return models.PlanFor(planType).BurstPerSecond
}

func setSessionHeaders(c *echo.Context, state services.SessionState) {
	h := c.Response().Header()
	h.Set("X-Session-Billed", strconv.FormatBool(state.Billed))
	h.Set("X-Session-Calls-Remaining", strconv.Itoa(state.Remaining))
	h.Set("X-Session-Expires-In", strconv.Itoa(int(state.ExpiresIn.Seconds())))
}

func echoResponse(c *echo.Context) *echo.Response {
	r, _ := echo.UnwrapResponse(c.Response())
	return r
}
