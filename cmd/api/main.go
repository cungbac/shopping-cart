package main

import (
	"log"
	"os"
	"path/filepath"

	"example.com/shopping-cart/internal/app"
	"example.com/shopping-cart/internal/config"
	"example.com/shopping-cart/internal/utils"
	"github.com/joho/godotenv"
)

func main() {
	loadEnv()
	log.Println(utils.GetEnv("API_KEY", "Not found"))
	cfg := config.NewConfig()

	application := app.NewApplication(cfg)

	if err := application.Run(); err != nil {
		panic(err)
	}
}

func loadEnv() {
	cwd, err := os.Getwd()
	log.Println("cwd:", cwd)
	if err != nil {
		log.Fatal("Unable to get working dir:", err)
	}

	envPath := filepath.Join(cwd, ".env")

	err = godotenv.Load(envPath)
	if err != nil {
		log.Println("No .env file found")
	} else {
		log.Println(".env loaded successfully")
	}
}
