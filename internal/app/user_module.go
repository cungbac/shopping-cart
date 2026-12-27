package app

import (
	v1handler "example.com/shopping-cart/internal/handler/v1"
	"example.com/shopping-cart/internal/repository"
	"example.com/shopping-cart/internal/routes"
	v1routes "example.com/shopping-cart/internal/routes/v1"
	v1service "example.com/shopping-cart/internal/service/v1"
	"example.com/shopping-cart/pkg/cache"
)

type UserModule struct {
	route routes.Route
}

func NewUserModule(ctx *ModuleContext, cache cache.RedisCacheService) *UserModule {
	userRepo := repository.NewSqlUserRepository(ctx.DB)
	userService := v1service.NewUserService(userRepo, cache)
	userHandler := v1handler.NewUserHandler(userService)
	userRoutes := v1routes.NewUserRoutes(userHandler)

	return &UserModule{
		route: userRoutes,
	}
}

func (um *UserModule) Routes() routes.Route {
	return um.route
}
