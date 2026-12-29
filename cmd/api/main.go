package main

import (
	"path/filepath"

	"example.com/shopping-cart/internal/app"
	"example.com/shopping-cart/internal/config"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/logger"
	"github.com/joho/godotenv"
)

func main() {
	rootDir := utils.MustGetWorkingDir()

	err := godotenv.Load(filepath.Join(rootDir, ".env"))

	logFile := filepath.Join(rootDir, "internal/logs/app.log")
	logger.InitLogger(logger.LoggerConfig{
		Level:      "info",
		Filename:   logFile,
		MaxSize:    1,
		MaxBackups: 5,
		MaxAge:     5,
		Compress:   true,
		IsDev:      utils.GetEnv("APP_ENV", "development"),
	})

	if err != nil {
		logger.Log.Warn().Msg("No .env file found - API process")
	} else {
		logger.Log.Info().Msg(".env loaded successfully - API process")
	}

	// Initialize configuration
	cfg := config.NewConfig()

	application, err := app.NewApplication(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("Failed to initialize application")
	}

	if err := application.Run(); err != nil {
		logger.Log.Fatal().Err(err).Msg("Application run failed")
	}
}
