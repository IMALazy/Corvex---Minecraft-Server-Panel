package auth

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type contextKey string

const (
	claimsKey contextKey = "claims"
	ipKey     contextKey = "client_ip"
)

// AuthMiddleware validates JWT from HttpOnly cookie
func AuthMiddleware(logger zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("session")
		if err != nil {
			logger.Debug().Err(err).Msg("No session cookie")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "code": "NO_SESSION"})
			return
		}

		claims, err := ValidateToken(cookie)
		if err != nil {
			logger.Debug().Err(err).Msg("Invalid token")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "code": "INVALID_TOKEN"})
			return
		}

		// Check if session is revoked in DB (optional, for immediate revocation)
		// This would require DB access - skip for now, rely on token expiry

		c.Set(string(claimsKey), claims)
		c.Set(string(ipKey), c.ClientIP())
		c.Next()
	}
}

// OptionalAuthMiddleware allows anonymous access but parses token if present
func OptionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("session")
		if err == nil {
			if claims, err := ValidateToken(cookie); err == nil {
				c.Set(string(claimsKey), claims)
			}
		}
		c.Set(string(ipKey), c.ClientIP())
		c.Next()
	}
}

// GetClaims retrieves claims from context
func GetClaims(c *gin.Context) (*Claims, bool) {
	v, exists := c.Get(string(claimsKey))
	if !exists {
		return nil, false
	}
	claims, ok := v.(*Claims)
	return claims, ok
}

// GetClientIP retrieves client IP from context
func GetClientIP(c *gin.Context) string {
	v, _ := c.Get(string(ipKey))
	if ip, ok := v.(string); ok {
		return ip
	}
	return c.ClientIP()
}

// RateLimiter for login attempts (5 per 15 min per IP)
type RateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*attemptInfo
}

type attemptInfo struct {
	count     int
	firstTry  time.Time
	locked    bool
	lockUntil time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{attempts: make(map[string]*attemptInfo)}
}

func (rl *RateLimiter) AllowFailure(ip string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.cleanup(now)
	info, exists := rl.attempts[ip]
	return !exists || !info.locked || !now.Before(info.lockUntil)
}

func (rl *RateLimiter) RecordFailure(ip string, now time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.cleanup(now)
	info := rl.attempts[ip]
	if info == nil || now.Sub(info.firstTry) >= 15*time.Minute || (info.locked && !now.Before(info.lockUntil)) {
		info = &attemptInfo{firstTry: now}
		rl.attempts[ip] = info
	}
	info.count++
	if info.count >= 5 {
		info.locked = true
		info.lockUntil = now.Add(15 * time.Minute)
	}
}

func (rl *RateLimiter) Reset(ip string) {
	rl.mu.Lock()
	delete(rl.attempts, ip)
	rl.mu.Unlock()
}

// Check remains for compatibility with callers that use a preflight check.
func (rl *RateLimiter) Check(ip string) bool { return rl.AllowFailure(ip, time.Now()) }

func (rl *RateLimiter) cleanup(now time.Time) {
	for ip, info := range rl.attempts {
		if (!info.locked && now.Sub(info.firstTry) >= 15*time.Minute) || (info.locked && !now.Before(info.lockUntil)) {
			delete(rl.attempts, ip)
		}
	}
}

// LoginRateLimit middleware
func LoginRateLimit(rl *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if !rl.Check(ip) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "too many login attempts, try again in 15 minutes",
				"code":  "RATE_LIMITED",
			})
			return
		}
		c.Next()
	}
}

// CSRF protection for state-changing requests
func CSRFMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" || c.Request.Method == "HEAD" || c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		// Check for CSRF token in header
		token := c.GetHeader("X-CSRF-Token")
		if token == "" {
			// Try form field
			token = c.PostForm("_csrf")
		}

		// Get expected token from cookie
		expected, err := c.Cookie("csrf_token")
		if err != nil || token != expected {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "invalid CSRF token",
				"code":  "CSRF_INVALID",
			})
			return
		}

		c.Next()
	}
}

// GenerateCSRFToken creates a new CSRF token
func GenerateCSRFToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// SetCSRFTokenCookie sets the CSRF token cookie
func SetCSRFTokenCookie(c *gin.Context, token string) {
	c.SetCookie("csrf_token", token, int(12*time.Hour.Seconds()), "/", "", true, true)
}
