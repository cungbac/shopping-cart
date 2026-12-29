package main

import (
	"log"
	"os"
	"path/filepath"

	"example.com/shopping-cart/internal/app"
	"example.com/shopping-cart/internal/config"
	"example.com/shopping-cart/internal/utils"
	"example.com/shopping-cart/pkg/logger"
	"github.com/joho/godotenv"
)

func main() {
	rootDir := mustGetWorkingDir()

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
		logger.Log.Warn().Msg("No .env file found")
	} else {
		logger.Log.Info().Msg(".env loaded successfully")
	}

	// Initialize configuration
	cfg := config.NewConfig()

	application := app.NewApplication(cfg)

	if err := application.Run(); err != nil {
		panic(err)
	}
}

func mustGetWorkingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal("Unable to get working dir:", err)
	}
	return dir
}

func loadEnv(path string) {

}
