package config

import (
	"flag"
	"os"
)

type AppConfig struct {
	RunAddress         string
	DatabaseConnString string
	AccrualSystemAddr  string
	JWTSecret          string
}

type CookieConfig struct {
	Name string
}

func ParseConfig() AppConfig {
	var cfg AppConfig

	flag.StringVar(&cfg.RunAddress, "a", os.Getenv("RUN_ADDRESS"), "listen address")
	flag.StringVar(&cfg.DatabaseConnString, "d", os.Getenv("DATABASE_DSN"), "postgres DSN")
	flag.StringVar(&cfg.AccrualSystemAddr, "r", os.Getenv("ACCRUAL_SYSTEM_ADDRESS"), "accrual service URL")
	flag.Parse()

	if cfg.DatabaseConnString == "" {
		cfg.DatabaseConnString = "postgres://gopher:gopherpass@localhost:5432/gophermart?sslmode=disable"
	}

	if cfg.RunAddress == "" {
		cfg.RunAddress = ":8080"
	}
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "JWT_SECRET"
	}

	return cfg
}
