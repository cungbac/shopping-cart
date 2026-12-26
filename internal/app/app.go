package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/shopping-cart/internal/config"
	"example.com/shopping-cart/internal/db"
	"example.com/shopping-cart/internal/db/sqlc"
	"example.com/shopping-cart/internal/routes"
	"example.com/shopping-cart/internal/validation"
	"example.com/shopping-cart/pkg/auth"
	"example.com/shopping-cart/pkg/cache"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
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
	DB    sqlc.Querier
	Redis *redis.Client
}

func NewApplication(cfg *config.Config) *Application {
	if err := validation.InitValidator(); err != nil {
		log.Fatalf("Validator init failed: %v", err)
	}

	loadEnv()

	// gin.SetMode(gin.DebugMode)
	// r := gin.New()

	r := gin.Default()

	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to Init database: %v", err)
	}

	redisClient := config.NewRedisClient()
	redisService := cache.NewRedisCacheService(redisClient)
	tokenService := auth.NewJWTService(redisService)

	ctx := &ModuleContext{
		DB:    db.DB,
		Redis: redisClient,
	}

	modules := []Module{
		NewUserModule(ctx),
		NewAuthModule(ctx, tokenService),
	}

	routes.RegisterRoutes(r, tokenService, getModuleRoutes(modules)...)

	return &Application{
		config:  cfg,
		router:  r,
		modules: modules,
	}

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
		log.Printf("Server is running at %s\n", a.config.ServerAddress)
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("Shutdown signal received ...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")

	return nil
}

func getModuleRoutes(modules []Module) []routes.Route {
	routeList := make([]routes.Route, len(modules))

	for i, module := range modules {
		routeList[i] = module.Routes()
	}

	return routeList
}

func loadEnv() {
	err := godotenv.Load("../../.env")
	if err != nil {
		panic(err)
	}
}
