package app

import (
	v1handler "example.com/shopping-cart/internal/handler/v1"
	"example.com/shopping-cart/internal/repository"
	"example.com/shopping-cart/internal/routes"
	v1routes "example.com/shopping-cart/internal/routes/v1"
	v1service "example.com/shopping-cart/internal/service/v1"
	"example.com/shopping-cart/pkg/auth"
	"example.com/shopping-cart/pkg/cache"
	"example.com/shopping-cart/pkg/mail"
)

type AuthModule struct {
	route routes.Route
}

func NewAuthModule(ctx *ModuleContext, tokenService auth.TokenService, redisService cache.RedisCacheService, mailService mail.EmailProviderService) *AuthModule {
	userRepo := repository.NewSqlUserRepository(ctx.DB)
	authService := v1service.NewAuthService(userRepo, tokenService, redisService, mailService)
	authHandler := v1handler.NewAuthHandler(authService)
	authRoutes := v1routes.NewAuthRoutes(authHandler)

	return &AuthModule{
		route: authRoutes,
	}
}

func (am *AuthModule) Routes() routes.Route {
	return am.route
}
