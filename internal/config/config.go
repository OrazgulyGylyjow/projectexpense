package config

import (
	"context"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT string

	DB_HOST     string
	DB_PORT     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string

	ACCESS_KEY   string
	ACCESS_TIME  time.Duration
	REFRESH_KEY  string
	REFRESH_TIME time.Duration
}

var Cfg Config

func InitConfig(ctx *context.Context) (*Config, error) {
	err := godotenv.Load(".env")

	if err != nil {
		return nil, err
	}

	at, _ := time.ParseDuration(os.Getenv("ACCESS_TIME"))
	rt, _ := time.ParseDuration(os.Getenv(("REFRESH_TIME")))

	cfg := Config{
		PORT:        os.Getenv("PORT"),
		DB_HOST:     os.Getenv("DB_HOST"),
		DB_PORT:     os.Getenv("DB_PORT"),
		DB_USER:     os.Getenv("DB_USER"),
		DB_PASSWORD: os.Getenv("DB_PASSWORD"),
		DB_NAME:     os.Getenv("DB_NAME"),

		ACCESS_KEY:   os.Getenv("ACCESS_KEY"),
		ACCESS_TIME:  at,
		REFRESH_KEY:  os.Getenv("REFRESH_KEY"),
		REFRESH_TIME: rt,
	}

	Cfg = cfg

	return &cfg, nil
}
