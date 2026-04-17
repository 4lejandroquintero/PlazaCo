package config

import (
	"fmt"
	"os"
)

type Config struct {
	Addr         string
	DatabaseURL  string
}

func Load() (Config, error) {
	addr := os.Getenv("CATALOG_ADDR")
	if addr == "" {
		addr = ":8081"
	}
	dbURL := os.Getenv("CATALOG_DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("CATALOG_DATABASE_URL is required")
	}
	return Config{Addr: addr, DatabaseURL: dbURL}, nil
}
