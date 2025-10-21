package main

import (
	"context"
	"log"
	"projectexpensive4/internal/config"
	postgres "projectexpensive4/internal/db"
	"projectexpensive4/internal/logger"
	"projectexpensive4/internal/route"
	"projectexpensive4/pkg/auth"

	fiber "github.com/gofiber/fiber/v2"
)

func main() {
	ctx := context.Background()
	cfg, err := config.InitConfig(&ctx)

	if err != nil {
		log.Fatal("Error loading .env filer", err)
	}

	auth.Init(cfg.ACCESS_KEY, cfg.ACCESS_TIME, cfg.REFRESH_KEY, cfg.REFRESH_TIME)

	dbPool, err := postgres.Init(&ctx, cfg)

	if err != nil {
		log.Fatal("Error initializing database", err)
	}

	logger.Init("logs/app.log")
	app := fiber.New()
	route.Init(&ctx, app, dbPool)
	err = app.Listen(cfg.PORT)

	if err != nil {
		log.Fatal("Error strating server", err)
	}
}
