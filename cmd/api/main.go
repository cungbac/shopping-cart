package main

import (
	"example.com/shopping-cart/internal/app"
	"example.com/shopping-cart/internal/config"
)

func main() {
	cfg := config.NewConfig()

	application := app.NewApplication(cfg)

	if err := application.Run(); err != nil {
		panic(err)
	}
}