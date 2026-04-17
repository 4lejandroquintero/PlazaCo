package config

import (
	"fmt"
	"os"
)

type Config struct {
	Addr        string
	DatabaseURL string
}

func Load() (Config, error) {
	addr := os.Getenv("USERS_ADDR")
	if addr == "" {
		addr = ":8082"
	}
	dbURL := os.Getenv("USERS_DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("USERS_DATABASE_URL is required")
	}
	return Config{Addr: addr, DatabaseURL: dbURL}, nil
}
