package config

import (
	"fmt"
	"os"
)

type Config struct {
	Addr         string
	DatabaseURL  string
	CatalogURL   string
}

func Load() (Config, error) {
	addr := os.Getenv("ORDERS_ADDR")
	if addr == "" {
		addr = ":8083"
	}
	dbURL := os.Getenv("ORDERS_DATABASE_URL")
	if dbURL == "" {
		return Config{}, fmt.Errorf("ORDERS_DATABASE_URL is required")
	}
	catalog := os.Getenv("CATALOG_BASE_URL")
	if catalog == "" {
		catalog = "http://localhost:8081"
	}
	return Config{Addr: addr, DatabaseURL: dbURL, CatalogURL: catalog}, nil
}
