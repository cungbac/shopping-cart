package routes

import (
	"net/http"

	"example.com/shopping-cart/internal/middleware"
	v1routes "example.com/shopping-cart/internal/routes/v1"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/auth"
	"example.com/shopping-cart/pkg/cache"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

type Route interface {
	Register(r *gin.RouterGroup)
}

func RegisterRoutes(r *gin.Engine, authService auth.TokenService, cacheService cache.RedisCacheService, routes ...Route) {
	httpLogger := utils.NewLoggerWithPath("../../logs/http.log", "info")
	recoveryLogger := utils.NewLoggerWithPath("../../logs/recovery.log", "warning")
	rateLimiterLogger := utils.NewLoggerWithPath("../../logs/ratelimiter.log", "warning")

	r.Use(gzip.Gzip(gzip.DefaultCompression))
	r.Use(
		middleware.RateLimiterMiddleware(rateLimiterLogger),
		middleware.CORSMiddleware(),
		middleware.TraceMiddleware(),
		middleware.LoggerMiddleware(httpLogger),
		middleware.RecoveryMiddleware(recoveryLogger),
		middleware.ApiKeyMiddleware(),
	)

	v1api := r.Group("/api/v1")

	middleware.InitAuthMiddleware(authService, cacheService)
	protected := v1api.Group("")
	protected.Use(
		middleware.AuthMiddleware(),
	)

	for _, route := range routes {
		switch route.(type) {
		case *v1routes.AuthRoutes:
			route.Register(v1api)
		default:
			route.Register(protected)
		}
	}

	r.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "Not found",
			"path":  ctx.Request.URL.Path,
		})
	})
}
