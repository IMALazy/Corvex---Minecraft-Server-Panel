package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/corvex/panel/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type Dependencies struct {
	DB           *sql.DB
	Auth         *auth.Service
	Sessions     auth.SessionStore
	Logger       zerolog.Logger
	SecureCookie bool
}

func registerAuthRoutes(router *gin.Engine, deps Dependencies) {
	api := router.Group("/api")
	api.GET("/setup/status", func(c *gin.Context) {
		initialized, err := deps.Auth.IsInitialized(c.Request.Context())
		if err != nil {
			writeError(c, http.StatusInternalServerError, "INTERNAL", "could not read setup state")
			return
		}
		c.JSON(http.StatusOK, gin.H{"initialized": initialized})
	})
	api.GET("/auth/csrf", csrfTokenHandler(deps))
	api.POST("/setup", setupHandler(deps))
	api.POST("/auth/login", loginHandler(deps))

	authed := api.Group("/auth")
	authed.Use(sessionMiddleware(deps), csrfMiddleware())
	authed.POST("/logout", logoutHandler(deps))
	authed.GET("/me", meHandler(deps))
}

func setupHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			writeError(c, http.StatusBadRequest, "INVALID_JSON", "request body must contain a password")
			return
		}
		if err := deps.Auth.Setup(c.Request.Context(), input.Password, c.ClientIP()); err != nil {
			switch {
			case errors.Is(err, auth.ErrAlreadyInitialized):
				writeError(c, http.StatusConflict, "ALREADY_INITIALIZED", "panel setup is already complete")
			case errors.Is(err, auth.ErrPasswordTooShort):
				writeError(c, http.StatusBadRequest, "PASSWORD_TOO_SHORT", "password must contain at least 12 characters")
			default:
				writeError(c, http.StatusInternalServerError, "SETUP_FAILED", "could not initialize panel")
			}
			return
		}
		c.JSON(http.StatusCreated, gin.H{"initialized": true})
	}
}

func loginHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input struct {
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			writeError(c, http.StatusBadRequest, "INVALID_JSON", "request body must contain a password")
			return
		}
		token, err := deps.Auth.Login(c.Request.Context(), input.Password, c.ClientIP(), c.Request.UserAgent())
		if err != nil {
			switch {
			case errors.Is(err, auth.ErrRateLimited):
				writeError(c, http.StatusTooManyRequests, "RATE_LIMITED", "too many failed login attempts; try again in 15 minutes")
			case errors.Is(err, auth.ErrInvalidCredentials):
				writeError(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid username or password")
			default:
				writeError(c, http.StatusInternalServerError, "LOGIN_FAILED", "could not start session")
			}
			return
		}
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("session", token, int((12 * time.Hour).Seconds()), "/", "", deps.SecureCookie || c.Request.TLS != nil, true)
		c.JSON(http.StatusOK, gin.H{"authenticated": true})
	}
}

func csrfTokenHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := auth.GenerateCSRFToken()
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("csrf_token", token, int((12 * time.Hour).Seconds()), "/", "", deps.SecureCookie || c.Request.TLS != nil, false)
		c.JSON(http.StatusOK, gin.H{"token": token})
	}
}

func sessionMiddleware(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("session")
		if err != nil {
			writeError(c, http.StatusUnauthorized, "NO_SESSION", "sign in required")
			c.Abort()
			return
		}
		claims, err := auth.ValidateToken(token)
		if err != nil {
			writeError(c, http.StatusUnauthorized, "INVALID_SESSION", "sign in required")
			c.Abort()
			return
		}
		active, err := deps.Sessions.IsActive(c.Request.Context(), auth.HashToken(token))
		if err != nil {
			writeError(c, http.StatusInternalServerError, "SESSION_CHECK_FAILED", "could not validate session")
			c.Abort()
			return
		}
		if !active {
			writeError(c, http.StatusUnauthorized, "SESSION_REVOKED", "sign in required")
			c.Abort()
			return
		}
		if claims.Role != "owner" {
			writeError(c, http.StatusForbidden, "FORBIDDEN", "owner permission required")
			c.Abort()
			return
		}
		c.Set("token_hash", auth.HashToken(token))
		c.Set("claims", claims)
		c.Next()
	}
}

func csrfMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		cookie, err := c.Cookie("csrf_token")
		header := c.GetHeader("X-CSRF-Token")
		if err != nil || header == "" || !strings.EqualFold(cookie, header) {
			writeError(c, http.StatusForbidden, "CSRF_INVALID", "missing or invalid CSRF token")
			c.Abort()
			return
		}
		c.Next()
	}
}

func logoutHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenHash, _ := c.Get("token_hash")
		if err := deps.Auth.Logout(c.Request.Context(), tokenHash.(string)); err != nil {
			writeError(c, http.StatusInternalServerError, "LOGOUT_FAILED", "could not revoke session")
			return
		}
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("session", "", -1, "/", "", deps.SecureCookie || c.Request.TLS != nil, true)
		c.JSON(http.StatusOK, gin.H{"authenticated": false})
	}
}

func meHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenHash, _ := c.Get("token_hash")
		user, err := deps.Auth.Me(c.Request.Context(), tokenHash.(string))
		if err != nil {
			writeError(c, http.StatusUnauthorized, "INVALID_SESSION", "sign in required")
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}
