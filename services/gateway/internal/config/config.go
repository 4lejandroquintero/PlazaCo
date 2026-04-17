package config

import (
	"os"
)

type Config struct {
	Addr       string
	CatalogURL string
	UsersURL   string
	OrdersURL  string
}

func Load() Config {
	addr := os.Getenv("GATEWAY_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	c := os.Getenv("CATALOG_BASE_URL")
	if c == "" {
		c = "http://127.0.0.1:8081"
	}
	u := os.Getenv("USERS_BASE_URL")
	if u == "" {
		u = "http://127.0.0.1:8082"
	}
	o := os.Getenv("ORDERS_BASE_URL")
	if o == "" {
		o = "http://127.0.0.1:8083"
	}
	return Config{
		Addr:       addr,
		CatalogURL: c,
		UsersURL:   u,
		OrdersURL:  o,
	}
}
