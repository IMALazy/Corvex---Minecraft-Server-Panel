package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func NewRouter(deps Dependencies) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	registerAuthRoutes(router, deps)
	router.NoRoute(notFound)
	return router
}

func NewRouterLegacy(deps Dependencies) *gin.Engine { return NewRouter(deps) }

func loggerOrDefault(logger zerolog.Logger) zerolog.Logger { return logger }
