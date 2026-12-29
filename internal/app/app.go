package app

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/shopping-cart/internal/config"
	"example.com/shopping-cart/internal/db"
	"example.com/shopping-cart/internal/db/sqlc"
	"example.com/shopping-cart/internal/routes"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/internal/validation"
	"example.com/shopping-cart/pkg/auth"
	"example.com/shopping-cart/pkg/cache"
	"example.com/shopping-cart/pkg/logger"
	"example.com/shopping-cart/pkg/mail"
	"github.com/gin-gonic/gin"
)

type Module interface {
	Routes() routes.Route
}

type Application struct {
	config  *config.Config
	router  *gin.Engine
	modules []Module
}

type ModuleContext struct {
	DB sqlc.Querier
}

func NewApplication(cfg *config.Config) (*Application, error) {
	if err := validation.InitValidator(); err != nil {
		logger.Log.Fatal().Err(err).Msg("Validator init failed")
		return nil, err
	}

	// gin.SetMode(gin.DebugMode)
	// r := gin.New()

	r := gin.Default()

	if err := db.InitDB(); err != nil {
		logger.Log.Fatal().Err(err).Msg("Failed to Init database")
		return nil, err
	}

	redisClient := config.NewRedisClient()
	redisService := cache.NewRedisCacheService(redisClient)
	tokenService := auth.NewJWTService(redisService)

	mailLogger := utils.NewLoggerWithPath("mail.log", "info")
	factory, err := mail.NewProviderFactory(mail.ProviderMailtrap)
	if err != nil {
		mailLogger.Error().Err(err).Msg("Failed to create mail provider factory")
		return nil, err
	}

	mailService, err := mail.NewMailService(cfg, mailLogger, factory)
	if err != nil {
		mailLogger.Error().Err(err).Msg("Failed to initialize mail service")
		return nil, err
	}

	ctx := &ModuleContext{
		DB: db.DB,
	}

	modules := []Module{
		NewUserModule(ctx, redisService),
		NewAuthModule(ctx, tokenService, redisService, mailService),
	}

	routes.RegisterRoutes(r, tokenService, redisService, getModuleRoutes(modules)...)

	return &Application{
		config:  cfg,
		router:  r,
		modules: modules,
	}, nil

}

func (a *Application) Run() error {
	// Grateful shutdown
	srv := &http.Server{
		Addr:    a.config.ServerAddress,
		Handler: a.router,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	// syscall.SIGINT  --> Ctrl + C
	// syscall.SIGTERM --> Kill service
	// syscall.SIGHUP  --> Reload service

	go func() {
		logger.Log.Info().Msgf("Server is running at %s\n", a.config.ServerAddress)
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			logger.Log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	<-quit
	logger.Log.Warn().Msg("Shutdown signal received ...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	logger.Log.Info().Msg("Server exited gracefully")

	return nil
}

func getModuleRoutes(modules []Module) []routes.Route {
	routeList := make([]routes.Route, len(modules))

	for i, module := range modules {
		routeList[i] = module.Routes()
	}

	return routeList
}
